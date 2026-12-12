package device

import (
	"testing"

	"github.com/worldiety/speclink/spec"
	"go.wdy.de/nago/application/permission"

	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/printing"
	"github.com/torbenschinke/eventprint/requirements/fun/modus"
)

// TestFourDigitPinInKiosk: Eine vierstellige PIN wie die des Geräts lässt
// sich festlegen, und die Feier kennt ihre Länge. Das Tastenfeld der Feier
// prüfte sonst erst nach sechs Ziffern, und die vertraute PIN kam nie an.
func TestFourDigitPinInKiosk(t *testing.T) {
	f := newFixture(t)

	if err := NewSetPin(f.mutex, f.settings)(owner(), "1357"); err != nil {
		t.Fatalf("a 4 digit PIN must be accepted: %v", err)
	}

	s, _ := f.settings.Load()
	if got := s.Pin.Length(); got != 4 {
		t.Fatalf("PIN length = %d, want 4", got)
	}

	k, err := f.startKiosk()(owner(), StartKioskCmd{Title: "Party"})
	if err != nil {
		t.Fatal(err)
	}

	if got := k.PinLength(); got != 4 {
		t.Fatalf("kiosk PIN length = %d, want 4", got)
	}

	if err := NewUnlock(f.settings, f.lock)(guest(), "1357"); err != nil {
		t.Fatalf("the 4 digit PIN must unlock: %v", err)
	}

	spec.Verified(t, modus.RModusBetreuung)
}

// TestLegacyPinLength: Eine PIN aus der Zeit vor der Wahl hat sechs
// Stellen, ihr Hash sagt es aber nicht. Eine Feier ohne Angabe ebenso.
func TestLegacyPinLength(t *testing.T) {
	h, err := HashPin("135790")
	if err != nil {
		t.Fatal(err)
	}

	h.Digits = 0
	if h.Length() != 6 || (Kiosk{}).PinLength() != 6 {
		t.Fatal("legacy PIN and kiosk must have 6 digits")
	}

	if !h.Matches("135790") {
		t.Fatal("legacy hash must still match")
	}
}

// TestKioskMat: Der Rand des Passepartouts ist 5 mm, bis die Einstellungen
// etwas anderes wählen. Die Feier hält ihn beim Start fest, und Bilder vom
// Handy oder der Kamera drucken mit ihm.
func TestKioskMat(t *testing.T) {
	f := newFixture(t)

	s, _ := NewLoadSettings(f.settings)(owner())
	if s.KioskMat != printing.MatNarrow {
		t.Fatalf("default kiosk mat = %q, want 5mm", s.KioskMat)
	}

	if (Settings{KioskMat: "3mm"}).Normalized().KioskMat != printing.DefaultMat {
		t.Fatal("unknown mat must normalize to the default")
	}

	if _, err := NewSaveSettings(f.mutex, f.settings)(owner(), func(s *Settings) {
		s.KioskMat = printing.MatMedium
		s.KioskLayouts = []printing.TemplateID{printing.TemplatePassepartout}
		s.KioskDefault = printing.TemplatePassepartout
		s.PrintCamera = true
	}); err != nil {
		t.Fatal(err)
	}

	k, err := f.startKiosk()(owner(), StartKioskCmd{Title: "Party"})
	if err != nil {
		t.Fatal(err)
	}

	if k.Mat != printing.MatMedium {
		t.Fatalf("kiosk mat = %q, want 7.5mm", k.Mat)
	}

	spy := &intakeSpy{}
	if _, err := NewIntake(f.settings, f.kiosk, spy.importPhoto, spy.print)(permission.SU(), IntakeCmd{Source: photo.SourceCamera}); err != nil {
		t.Fatal(err)
	}

	if p := spy.printed(); len(p) != 1 || p[0].Mat != printing.MatMedium {
		t.Fatalf("camera print must use the kiosk mat, got %+v", p)
	}
}
