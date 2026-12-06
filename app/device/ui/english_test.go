package uidevice_test

import (
	"testing"

	"github.com/worldiety/gift/gifttest"
	"github.com/worldiety/gift/ui"
	"golang.org/x/text/language"
)

// english stellt das Gerät der Box auf Englisch, wie es Einstellungen →
// Allgemein → Sprache tut, und danach für die übrigen Tests zurück.
func (b *box) english() {
	b.t.Helper()
	b.h.App().Post(func() { b.k.SetLanguage(language.English) })
	b.settle()
	b.t.Cleanup(func() { ui.SetLanguage(nil, language.German) })
}

// Auf Englisch spricht die Box Englisch, auch dort, wo das Programm selbst
// spricht: das Dock, die Widgets des Home-Bildschirms, die Mediathek und die
// Seiten des Programms in den Einstellungen. Ein Wechsel der Sprache gilt
// sofort, ohne Neustart.
func TestTheBoxSpeaksEnglish(t *testing.T) {
	b := newBox(t, "", "")
	b.waitFor(gifttest.ByText("EINGANG"))

	b.english()
	b.waitFor(gifttest.ByText("INBOX"))
	b.waitFor(gifttest.ByText("2 new"))
	b.waitFor(gifttest.ByText("Select and Print"))
	b.waitFor(gifttest.ByText("Photos"))
	b.waitFor(gifttest.ByText("Jobs"))

	b.tap("Photos")
	b.settle()
	b.waitFor(gifttest.ByText("Inbox"))

	b.h.App().Post(func() { b.k.Home() })
	b.settle()
	b.tap("Settings")
	b.settle()
	b.tap("Storage & USB")
	b.settle()
	b.waitFor(gifttest.ByText("Delete All Photos"))
	if b.h.Exists(gifttest.ByText("Alle Bilder löschen")) {
		t.Fatal("the storage page still speaks German")
	}
}
