package usb

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/worldiety/i18n"
	"go.wdy.de/nago/application/permission"

	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// Read lädt ein Bild vom Stick, etwa um es zu drucken.
type Read func(subject permission.Auditable, ctx context.Context, path string) ([]byte, error)

// maxReadSize begrenzt ein einzelnes Bild. Ein 50-Megapixel-JPEG hat rund
// 25 MB; was darüber liegt, ist kein Foto zum Drucken, würde aber den
// Speicher des Pi beim Dekodieren sprengen.
const maxReadSize = 60 << 20

// NewRead bindet das Laden an das eingehängte Dateisystem.
//
// Der Pfad kommt von außen. Ohne Prüfung wäre Read ein Weg, beliebige
// Dateien der Fotobox zu lesen, bis hin zu /etc/shadow oder den
// Gerätedateien. Gelesen wird deshalb nur, was nach Auflösen aller
// symbolischen Verknüpfungen unter dem Einhängepunkt eines gerade
// angebotenen Sticks liegt.
func NewRead(runner Runner) Read {
	h := host{runner: runner}

	return func(subject permission.Auditable, ctx context.Context, path string) ([]byte, error) {
		if err := subject.Audit(PermRead); err != nil {
			return nil, err
		}

		if !filepath.IsAbs(path) || !isImageName(path) {
			return nil, localerr.New(msgReadNotImage, i18n.String("name", filepath.Base(path)))
		}

		// Symbolische Verknüpfungen auflösen, bevor geprüft wird: Ein Stick
		// mit ext4 kann eine Verknüpfung "foto.jpg -> /etc/shadow" tragen.
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return nil, localerr.Wrap(err, msgReadUnreadable, i18n.String("name", filepath.Base(path)))
		}

		drives, err := h.drives(ctx)
		if err != nil {
			return nil, err
		}

		if !insideMountPoint(resolved, drives) {
			return nil, localerr.New(msgReadOutside)
		}

		f, err := os.Open(resolved)
		if err != nil {
			return nil, localerr.Wrap(err, msgReadUnreadable, i18n.String("name", filepath.Base(path)))
		}
		defer f.Close()

		st, err := f.Stat()
		if err != nil {
			return nil, err
		}

		if !st.Mode().IsRegular() {
			return nil, localerr.New(msgNotImageFile, i18n.String("name", filepath.Base(path)))
		}

		if st.Size() > maxReadSize {
			return nil, localerr.New(msgReadTooLargeSize, i18n.String("name", filepath.Base(path)),
				i18n.String("size", FormatSize(st.Size())), i18n.String("max", FormatSize(maxReadSize)))
		}

		// Auch beim Lesen begrenzen: Die Größe kann sich zwischen Stat und
		// Lesen ändern.
		data, err := io.ReadAll(io.LimitReader(f, maxReadSize+1))
		if err != nil {
			return nil, localerr.Wrap(err, msgReadUnreadable, i18n.String("name", filepath.Base(path)))
		}

		if len(data) > maxReadSize {
			return nil, localerr.New(msgReadTooLarge, i18n.String("name", filepath.Base(path)))
		}

		return data, nil
	}
}

// insideMountPoint prüft, ob path unter dem Einhängepunkt eines Sticks
// liegt. Auch die Einhängepunkte werden aufgelöst, sonst scheiterte der
// Vergleich an einer Verknüpfung im Pfad des Einhängepunkts selbst.
func insideMountPoint(path string, drives []Drive) bool {
	for _, d := range drives {
		if d.MountPoint == "" {
			continue
		}

		mp, err := filepath.EvalSymlinks(d.MountPoint)
		if err != nil {
			continue
		}

		rel, err := filepath.Rel(mp, path)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
			continue
		}

		return true
	}

	return false
}
