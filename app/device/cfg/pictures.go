package cfgdevice

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"go.wdy.de/nago/application/permission"
)

// DeleteAllPictures löscht alle Bilder der Box, um sie zu verleihen: die
// abgeschlossenen Druckaufträge, alle Fotos samt Originalen, was die Kamera
// noch abgelegt hat, und die Vorschaubilder. Die Einstellungen bleiben –
// WLAN, Upload-Dienst, Drucker, Kiosk. Solange noch gedruckt wird, löscht es
// nichts und meldet [printing.ErrJobsPending]. Es liefert die Zahl der
// gelöschten Fotos.
func (d *Device) DeleteAllPictures(subject permission.Auditable) (int, error) {
	if _, err := d.Printing.ForgetFinished(subject); err != nil {
		return 0, err
	}

	n, err := d.Photos.PurgeAll(subject)
	if err != nil {
		return n, err
	}

	// Die Vorschaubilder sind Bilder wie die Fotos. Der Zwischenspeicher
	// von gift verträgt, dass seine Dateien verschwinden: Er liest sie bei
	// Bedarf und nimmt ein fehlendes als nicht gespeichert.
	var errs []error
	for _, dir := range []string{d.Options.CameraDir, filepath.Join(d.Options.CacheDir, "thumbnails")} {
		if dir != "" {
			errs = append(errs, emptyDir(dir))
		}
	}

	return n, errors.Join(errs...)
}

// emptyDir entfernt alles in dir und lässt dir stehen.
func emptyDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		return err
	}

	var errs []error
	for _, e := range entries {
		errs = append(errs, os.RemoveAll(filepath.Join(dir, e.Name())))
	}

	return errors.Join(errs...)
}
