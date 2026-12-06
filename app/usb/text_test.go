package usb_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/app/usb"
	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// TestErrorsSpeakTheDeviceLanguage: Ein Fehler des Sticks bleibt im Protokoll
// deutsch und steht auf einem englischen Gerät auf Englisch. Der eigene Typ
// bleibt dabei für errors.As erkennbar, denn die Oberfläche unterscheidet an
// ihm, was zu tun ist.
func TestErrorsSpeakTheDeviceLanguage(t *testing.T) {
	en := i18n.Default.MustMatchBundle(language.English)

	err := fmt.Errorf("Export: %w", usb.NotEnoughSpaceError{Needed: 250_000_000, Free: 120_000_000})
	if got := err.Error(); got != "Export: auf dem USB-Stick ist nicht genug Platz: benötigt werden 250 MB, frei sind 120 MB" {
		t.Errorf("Error() = %q", got)
	}

	if got := localerr.Text(err, en); got != "Export: there is not enough space on the USB drive: 250 MB needed, 120 MB free" {
		t.Errorf("Text(en) = %q", got)
	}

	var space usb.NotEnoughSpaceError
	if !errors.As(err, &space) || space.Free != 120_000_000 {
		t.Errorf("errors.As findet den Typ nicht mehr: %v", err)
	}

	busy := usb.BusyError{Path: "/dev/sda1"}
	if got := localerr.Text(busy, en); got != "the USB drive is still in use; please wait a moment and eject it again, only then unplug it" {
		t.Errorf("Text(en) = %q", got)
	}
}

// TestDriveSpeaksTheDeviceLanguage: Ein Stick ohne Namen heißt auf einem
// englischen Gerät "USB Drive", und seine Größe trägt den Dezimalpunkt.
// Title und SizeText bleiben deutsch.
func TestDriveSpeaksTheDeviceLanguage(t *testing.T) {
	en := i18n.Default.MustMatchBundle(language.English)
	de := i18n.Default.MustMatchBundle(language.German)

	d := usb.Drive{Size: 15931539456}
	if d.Title() != "USB-Stick" || d.TitleIn(en) != "USB Drive" || d.TitleIn(de) != "USB-Stick" {
		t.Errorf("Titel: %q, %q", d.Title(), d.TitleIn(en))
	}

	if d.SizeText() != "15,9 GB" || d.SizeTextIn(en) != "15.9 GB" || d.SizeTextIn(de) != "15,9 GB" {
		t.Errorf("Größe: %q, %q", d.SizeText(), d.SizeTextIn(en))
	}

	if named := (usb.Drive{Label: "PARTY"}); named.TitleIn(en) != "PARTY" {
		t.Errorf("Bezeichnung: %q", named.TitleIn(en))
	}
}
