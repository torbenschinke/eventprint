package device

import (
	"context"
	"testing"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// TestCheckSpeaksTheDeviceLanguage: Ein Prüfergebnis bleibt in Title und
// Detail deutsch und steht auf einem englischen Gerät auf Englisch. Ein
// Detail, das ein anderer Bereich übersetzt, und eines, das in jeder Sprache
// gleich lautet, kommen ebenso durch.
func TestCheckSpeaksTheDeviceLanguage(t *testing.T) {
	de := i18n.Default.MustMatchBundle(language.German)
	en := i18n.Default.MustMatchBundle(language.English)

	f := newFixture(t)

	r, err := NewPreflight(f.settings, nil)(owner(), context.Background())
	if err != nil {
		t.Fatal(err)
	}

	pin := r.Checks[len(r.Checks)-1]
	if pin.Title != "Keine Betreuer-PIN" || pin.Detail != "Ohne sie lässt sich auf der Feier weder Papier wechseln noch die Feier beenden. Festlegen unter Kiosk-Modus › Zugang." {
		t.Fatalf("deutsch: %q / %q", pin.Title, pin.Detail)
	}

	if got := pin.TitleIn(en) + " / " + pin.DetailIn(en); got != "No Operator PIN / Without it, you can neither change paper nor end the party. Set it under Kiosk Mode › Access." {
		t.Errorf("englisch: %q", got)
	}

	if pin.TitleIn(de) != pin.Title || pin.DetailIn(de) != pin.Detail {
		t.Errorf("deutsch nachgeschlagen: %q / %q", pin.TitleIn(de), pin.DetailIn(de))
	}

	// Ein Detail, das anderswo übersetzt wird, etwa der Zustand des Druckers.
	c := NewCheck(LevelOK, checkPinSet, 0).WithDetailIn(func(b *i18n.Bundle) string {
		if base, _ := b.Tag().Base(); base.String() == "en" {
			return "paused"
		}

		return "angehalten"
	})
	if c.Title != "Betreuer-PIN festgelegt" || c.TitleIn(en) != "Operator PIN Set" {
		t.Errorf("Titel: %q, %q", c.Title, c.TitleIn(en))
	}

	if c.Detail != "angehalten" || c.DetailIn(en) != "paused" {
		t.Errorf("übersetztes Detail: %q, %q", c.Detail, c.DetailIn(en))
	}

	// Ein Name ist in jeder Sprache derselbe.
	c = c.WithDetail("CZ01")
	if c.Detail != "CZ01" || c.DetailIn(en) != "CZ01" {
		t.Errorf("Name als Detail: %q, %q", c.Detail, c.DetailIn(en))
	}

	// Ein Prüfergebnis ohne Texte zeigt sich, wie es ist.
	plain := Check{Title: "probe", Detail: "frei"}
	if plain.TitleIn(en) != "probe" || plain.DetailIn(en) != "frei" {
		t.Errorf("ohne Texte: %q, %q", plain.TitleIn(en), plain.DetailIn(en))
	}
}
