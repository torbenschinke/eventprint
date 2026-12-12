package uidevice_test

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/font/inter"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/gifttest"
	"github.com/worldiety/gift/kiosk"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/speclink/spec"
	"go.wdy.de/nago/application/permission"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/app/device"
	cfgdevice "github.com/torbenschinke/eventprint/app/device/cfg"
	uidevice "github.com/torbenschinke/eventprint/app/device/ui"
	"github.com/torbenschinke/eventprint/app/nas"
	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/pkg/xgift"
	"github.com/torbenschinke/eventprint/requirements/fun/archiv"
	"github.com/torbenschinke/eventprint/requirements/fun/foto"
	"github.com/torbenschinke/eventprint/requirements/fun/modus"
	"github.com/torbenschinke/eventprint/requirements/fun/quellen"
)

// box ist ein Gerät mit Oberfläche, wie es auf dem Tisch steht: frische
// Daten, kein Drucker (Testbetrieb), keine Kamera.
type box struct {
	t    *testing.T
	h    *gifttest.Harness
	dev  *cfgdevice.Device
	k    *kiosk.Kiosk
	face *uidevice.App
}

// newBox startet ein Gerät. Die Fotos in seed entstehen vor dem ersten Bild,
// wie Fotos, die schon vor dem Einschalten auf der Karte lagen.
func newBox(t *testing.T, seed ...photo.EventID) *box {
	t.Helper()

	return newBoxWith(t, nil, seed...)
}

// withNAS setzt eine Freigabe an die Stelle des SMB-Clients.
func withNAS(c nas.Client) func(*cfgdevice.Options) {
	return func(o *cfgdevice.Options) { o.NASClient = c }
}

// newBoxWith startet ein Gerät mit geänderten Betriebsparametern.
func newBoxWith(t *testing.T, opt func(*cfgdevice.Options), seed ...photo.EventID) *box {
	t.Helper()

	return newBoxSized(t, geom.Sz(1280, 720), opt, seed...)
}

// newBoxSized startet ein Gerät an einem Bildschirm der Größe size.
func newBoxSized(t *testing.T, size geom.Size, opt func(*cfgdevice.Options), seed ...photo.EventID) *box {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	dir := t.TempDir()
	opts := cfgdevice.Options{
		DataDir:    dir + "/data",
		RuntimeDir: dir + "/run",
		CacheDir:   dir + "/cache",
	}
	if opt != nil {
		opt(&opts)
	}

	dev, err := cfgdevice.Start(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}

	b := &box{t: t, dev: dev}
	for _, e := range seed {
		b.photo(e)
	}

	face := uidevice.New(dev)
	k, err := kiosk.New(face.Kiosk(kiosk.Config{
		Name: "eventprint", Language: language.German,
		System: system.Simulated(0), DataDir: dir + "/kiosk",
		// Die Einrichtung beim ersten Start prüft gift; hier ist die Box
		// eingerichtet.
		Setup: kiosk.Setup{Off: true},
	}))
	if err != nil {
		t.Fatal(err)
	}

	h := gifttest.New(t, gifttest.Options{
		Root: k.View,
		Size: size,
		Font: ui.MustFont(ui.FontQuery{Family: inter.Family}),
	})
	k.Attach(h.App())
	face.Fit(size)
	xgift.Install(h.App())
	b.h, b.k, b.face = h, k, face

	return b
}

// pullDown zieht das Kontrollzentrum von der Statusleiste herunter.
func (b *box) pullDown() {
	b.h.FingerDown(1, geom.Pt(300, 12))
	for y := float32(30); y <= 420; y += 30 {
		b.h.FingerMove(1, geom.Pt(300, y))
		b.h.AdvanceTicks(1, gifttest.FrameInterval)
	}
	b.h.AdvanceTicks(8, gifttest.FrameInterval)
	b.h.FingerUp(1, geom.Pt(300, 420))
	b.settle()
}

// pin tippt die PIN in die Abfrage des Kiosks.
func (b *box) pin(code string) {
	b.t.Helper()
	b.waitFor(gifttest.ByKey("kiosk.pin"))
	for _, d := range code {
		b.waitFor(gifttest.ByKey("kiosk.pin." + string(d))).Click()
		b.h.Frame()
	}

	// Die PIN prüft eventprint nebenläufig; danach schließt sich das
	// Kontrollzentrum.
	time.Sleep(100 * time.Millisecond)
	b.settle()
}

// photo legt ein Foto an, als käme es aus der angegebenen Quelle.
func (b *box) photo(event photo.EventID) photo.Photo {
	b.t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 60, 40))
	for i := range img.Pix {
		img.Pix[i] = 0x80
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		b.t.Fatal(err)
	}

	p, err := b.dev.Photos.Import(permission.SU(), photo.ImportCmd{Name: "test.jpg", Source: photo.SourceRelay, Event: event, Unseen: event == "", Data: buf.Bytes()})
	if err != nil {
		b.t.Fatal(err)
	}

	return p
}

// waitFor pumpt Bilder, bis etwas auf dem Bildschirm steht. Die Oberfläche
// lädt ihre Daten nebenläufig; ein einzelnes Settle sähe den Stand vor der
// Antwort.
func (b *box) waitFor(s gifttest.Selector) gifttest.Node {
	b.t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		b.h.Frame()
		if b.h.Exists(s.And(gifttest.Visible())) {
			return b.h.First(s.And(gifttest.Visible()))
		}

		time.Sleep(10 * time.Millisecond)
	}

	b.t.Fatalf("%s erscheint nicht:\n%s", s, b.h.Dump())

	return gifttest.Node{}
}

func (b *box) tap(text string) {
	b.t.Helper()
	b.waitFor(gifttest.ByText(text).And(gifttest.Interactive()).Or(gifttest.Under(gifttest.Interactive()).And(gifttest.ByText(text)))).Click()
	b.h.Frame()
}

// settle wartet, bis eine Bewegung ausgeglitten ist: eine App, die aus dem
// Dock wächst, das Kontrollzentrum oder eine Seite der Einstellungen.
// Solange sie läuft, träfe ein Tipp eine andere Stelle als die, an der die
// Beschriftung am Ende steht.
func (b *box) settle() { b.h.AdvanceTicks(40, gifttest.FrameInterval) }

func (b *box) role() device.Role { return b.dev.Subject().Role() }

func TestHomeModeShowsInboxAfterStart(t *testing.T) {
	b := newBox(t, "", "")

	b.waitFor(gifttest.ByText("EINGANG"))
	b.waitFor(gifttest.ByText("2 neu"))

	if b.role() != device.RoleOwner {
		t.Fatalf("nach dem Start: Rolle %s, erwartet Besitzer", b.role())
	}

	spec.Verified(t, modus.RModusHeim, foto.RFotoEingang)
}

func TestKioskHidesTheLibraryFromGuests(t *testing.T) {
	b := newBox(t)
	private := b.photo("")

	b.tap("Kiosk starten")
	b.waitFor(gifttest.ByText("Kiosk starten?"))
	b.tap("Trotzdem starten")
	b.waitFor(gifttest.ByText("Tippe auf ein Foto, um es zu drucken"))

	if b.role() != device.RoleGuest {
		t.Fatalf("im Kiosk: Rolle %s, erwartet Gast", b.role())
	}

	if _, err := b.dev.Photos.FindAll(b.dev.Subject(), photo.Query{}); err == nil {
		t.Fatal("ein Gast darf die Mediathek nicht lesen")
	}

	if locs, _ := b.dev.Photos.Locate(b.dev.Subject(), private.ID); len(locs) != 0 {
		t.Fatal("ein Gast darf ein privates Foto auch über seine Kennung nicht finden")
	}

	b.h.AssertNone(gifttest.ByText("EINGANG"))
	if _, ok := b.k.GuidedApp(); !ok {
		t.Fatal("die Feier läuft nicht im geführten Zugriff")
	}

	// Im Kontrollzentrum gibt es weder Einstellungen noch Funknetz.
	b.pullDown()
	b.waitFor(gifttest.ByKey("kiosk.cc.guided.end"))
	for _, key := range []string{"kiosk.cc.settings", "kiosk.cc.wifi"} {
		b.h.AssertNone(gifttest.ByKey(key))
	}

	spec.Verified(t, modus.RModusKiosk, modus.RModusPrivat)
}

func TestKioskOperatorNeedsThePin(t *testing.T) {
	b := newBox(t)
	if err := b.dev.Device.SetPin(b.dev.Subject(), "135790"); err != nil {
		t.Fatal(err)
	}

	b.tap("Kiosk starten")
	b.tap("Trotzdem starten")
	b.waitFor(gifttest.ByText("Tippe auf ein Foto, um es zu drucken"))

	// Die Betreuung öffnet sich im Kontrollzentrum nach der PIN, ohne die
	// Feier zu beenden; eine falsche PIN öffnet nichts.
	b.pullDown()
	b.waitFor(gifttest.ByKey("kiosk.cc.control.1")).Click()
	b.h.Frame()
	b.pin("000000")
	b.waitFor(gifttest.ByText("falsche PIN"))
	b.pin("135790")
	b.waitFor(gifttest.ByText("Sperren"))
	if b.role() != device.RoleOperator {
		t.Fatalf("nach der PIN: Rolle %s, erwartet Betreuung", b.role())
	}

	b.tap("Sperren")
	if b.role() != device.RoleGuest {
		t.Fatalf("nach dem Sperren: Rolle %s, erwartet Gast", b.role())
	}

	// "Feier beenden" fragt wieder nach der PIN und führt zurück in den
	// Heimbetrieb.
	b.pullDown()
	b.waitFor(gifttest.ByKey("kiosk.cc.guided.end")).Click()
	b.h.Frame()
	b.pin("135790")
	b.waitFor(gifttest.ByText("EINGANG"))

	if b.role() != device.RoleOwner {
		t.Fatalf("nach dem Beenden: Rolle %s, erwartet Besitzer", b.role())
	}

	if _, ok := b.k.GuidedApp(); ok {
		t.Fatal("der geführte Zugriff läuft noch")
	}

	spec.Verified(t, modus.RModusBetreuung)
}

// TestSettingsAreChangedOnTheDevice: Die Einstellungen lassen sich am Gerät
// selbst ändern – hier der Titel der nächsten Feier über die Bildschirm-
// tastatur.
func TestSettingsAreChangedOnTheDevice(t *testing.T) {
	b := newBox(t)

	b.tap("Einstellungen")
	b.tap("Kiosk-Modus")

	field := b.waitFor(gifttest.ByType("ui.TextField"))
	field.Click()
	b.h.TypeText("Sommerfest")
	b.h.Key(gift.KeyEnter)
	b.h.Frame()

	s, err := b.dev.Device.LoadSettings(b.dev.Subject())
	if err != nil {
		t.Fatal(err)
	}

	if s.EventTitle != "Sommerfest" {
		t.Fatalf("Titel = %q, erwartet Sommerfest", s.EventTitle)
	}

	spec.Verified(t, modus.RModusEinstellungen)
}

// Die Box wird verliehen: Speicher & USB löscht nach einer Rückfrage alle
// Bilder, private wie die jeder Feier; die Einstellungen bleiben.
func TestAllPicturesAreDeletedBeforeTheBoxIsLent(t *testing.T) {
	b := newBox(t, "", "hochzeit")
	if _, err := b.dev.Device.SaveSettings(b.dev.Subject(), func(s *device.Settings) { s.EventTitle = "Sommerfest" }); err != nil {
		t.Fatal(err)
	}

	b.tap("Einstellungen")
	b.tap("Speicher & USB")
	b.waitFor(gifttest.ByKey("delete-all")).ScrollIntoView().Click()
	b.waitFor(gifttest.ByKey("delete-all.confirm")).Click()
	b.settle()

	all, err := b.dev.Photos.FindAll(b.dev.Subject(), photo.Query{})
	if err != nil || len(all) != 0 {
		t.Fatalf("nach dem Löschen noch %d Fotos (%v)", len(all), err)
	}

	s, err := b.dev.Device.LoadSettings(b.dev.Subject())
	if err != nil || s.EventTitle != "Sommerfest" {
		t.Fatalf("Einstellungen danach: Titel %q (%v)", s.EventTitle, err)
	}

	spec.Verified(t, archiv.RArchivLeeren)
}

// memNAS ist eine Freigabe im Speicher, die jede Anmeldung annimmt.
type memNAS struct{ fs fstest.MapFS }

func (m memNAS) Shares(context.Context, nas.Config) ([]string, error) {
	return []string{"IPC$", "photo"}, nil
}

func (m memNAS) Do(_ context.Context, _ nas.Config, fn func(fs.FS) error) error { return fn(m.fs) }

// TestNASIsSetUpAndBrowsedOnTheDevice: Das NAS wird am Gerät eingerichtet,
// seine Ordner lassen sich durchsuchen, und ein gewähltes Foto landet im
// Druck-Studio.
func TestNASIsSetUpAndBrowsedOnTheDevice(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 60, 40)), nil); err != nil {
		t.Fatal(err)
	}

	b := newBoxWith(t, withNAS(memNAS{fs: fstest.MapFS{
		"2024/Urlaub/IMG_0001.jpg":                               {Data: buf.Bytes()},
		"2024/Urlaub/@eaDir/IMG_0001.jpg/SYNOPHOTO_THUMB_XL.jpg": {Data: buf.Bytes()},
	}}))

	b.tap("Einstellungen")
	b.tap("Konten & Quellen")

	fields := b.h.FindAll(gifttest.ByType("ui.TextField"))
	if len(fields) < 3 {
		t.Fatalf("Adresse, Benutzer, Kennwort erwartet:\n%s", b.h.Dump())
	}

	for i, text := range []string{"smb://diskstation/", "anna", "geheim"} {
		fields[i].Click()
		b.h.TypeText(text)
		b.h.Frame()
	}

	b.tap("Anmelden und Freigaben suchen")
	b.tap("photo")

	s, err := b.dev.Device.LoadSettings(b.dev.Subject())
	if err != nil {
		t.Fatal(err)
	}

	if want := (nas.Config{Host: "diskstation", User: "anna", Password: "geheim", Share: "photo"}); s.NAS != want {
		t.Fatalf("NAS = %+v, erwartet %+v", s.NAS, want)
	}

	b.tap("OK")
	b.tap("Fotos durchsuchen")
	b.tap("▸ 2024")
	b.tap("▸ Urlaub")

	// Die Kachel erscheint, sobald die Vorschau geladen ist.
	gallery := b.waitFor(gifttest.ByType("ui.ImageGallery"))
	r := gallery.Bounds()
	time.Sleep(200 * time.Millisecond)
	b.h.Frame()
	// Das Raster läuft unter der schwebenden Kopfzeile durch (Titel, Pfad);
	// die erste Kachel beginnt darunter.
	b.h.ClickAt(geom.Pt(r.Min.X+80, r.Min.Y+220))
	b.h.Frame()

	b.tap("Übernehmen und drucken")
	b.waitFor(gifttest.ByText("Format"))

	all, err := b.dev.Photos.FindAll(permission.SU(), photo.Query{Scope: photo.ScopeAll})
	if err != nil {
		t.Fatal(err)
	}

	if len(all) != 1 || all[0].Source != photo.SourceNAS || all[0].Name != "IMG_0001.jpg" {
		t.Fatalf("übernommen: %+v", all)
	}

	spec.Verified(t, quellen.RQuellenNas)
}

// TestSmallPanelIsUsable: Auf dem kleinsten Panel mit 800 x 480 liegen alle
// Bedienflächen im Bild, und die Einstellungen sind Liste und Detail wie am
// iPhone.
func TestSmallPanelIsUsable(t *testing.T) {
	b := newBoxSized(t, geom.Sz(800, 480), nil, "", "")
	screen := geom.Rc(0, 0, 800, 480)

	inside := func(text string) {
		t.Helper()
		n := b.waitFor(gifttest.ByText(text))
		if r := n.Bounds(); !screen.Contains(r.Min) || !screen.Contains(geom.Pt(r.Max.X-1, r.Max.Y-1)) {
			t.Fatalf("%q liegt außerhalb des Bildschirms: %v\n%s", text, r, b.h.Dump())
		}
	}

	for _, text := range []string{"Auswählen und drucken", "Kiosk starten", "Einstellungen", "Aufträge"} {
		inside(text)
	}

	// Der Dialog zum Kiosk-Start hat mehr Inhalt als Höhe; die Knöpfe
	// bleiben trotzdem erreichbar.
	b.tap("Kiosk starten")
	inside("Abbrechen")
	b.tap("Abbrechen")

	b.tap("Einstellungen")
	b.settle()
	b.tap("Anzeige")
	b.settle()

	// Das Segment-Steuerelement ist ein Knoten; "Dunkel" ist sein rechtes
	// Drittel.
	seg := b.waitFor(gifttest.ByKey("kiosk.appearance")).Bounds()
	if !screen.Contains(seg.Min) || !screen.Contains(geom.Pt(seg.Max.X-1, seg.Max.Y-1)) {
		t.Fatalf("das Erscheinungsbild liegt außerhalb des Bildschirms: %v", seg)
	}

	b.h.ClickAt(geom.Pt(seg.Max.X-seg.Width()/6, (seg.Min.Y+seg.Max.Y)/2))
	b.h.Frame()

	if !b.k.Appearance(nil).Dark {
		t.Fatal("das Erscheinungsbild ist nicht dunkel")
	}

	spec.Verified(t, modus.RModusAnzeige)
}

// TestTheStudioPhotoReachesUnderTheBars: Das weichgezeichnete Foto des
// Druck-Studios reicht wie auf dem iPad bis unter Statusleiste und
// Home-Balken; unten bleibt kein heller Streifen.
func TestTheStudioPhotoReachesUnderTheBars(t *testing.T) {
	b := newBox(t)
	ids := []photo.ID{b.photo("").ID, b.photo("").ID}
	b.h.App().Post(func() { b.face.OpenStudio(ids...) })
	b.waitFor(gifttest.ByText("Format"))
	b.settle()

	stage := b.waitFor(gifttest.ByKey("studio.stage"))
	if r := stage.Bounds(); r != geom.Rc(0, 0, 1280, 720) {
		t.Fatalf("das Foto liegt auf %v, erwartet der ganze Bildschirm", r)
	}

	// Die Bedienung bleibt zwischen den Leisten.
	if r := b.waitFor(gifttest.ByText("Format")).Bounds(); r.Min.Y < 30 || r.Max.Y > 690 {
		t.Fatalf("die Gestaltung liegt auf %v, unter einer Leiste", r)
	}
}
