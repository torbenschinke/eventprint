package uidevice

import (
	"strings"
	"testing"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/app/printing"
)

// Jeder Eintrag des Katalogs hat seinen Namen auf Deutsch und Englisch, und
// das Deutsche ist wörtlich das des Katalogs. Ebenso die Hinweise, wo sie
// Texte sind und keine Farbwerte, und die Beschreibungen der Vorlagen.
func TestEveryCatalogEntryHasGermanAndEnglishTexts(t *testing.T) {
	de, ok := i18n.Default.Bundle(language.German)
	if !ok {
		t.Fatal("keine deutschen Texte")
	}

	en, ok := i18n.Default.Bundle(language.English)
	if !ok {
		t.Fatal("keine englischen Texte")
	}

	check := func(what string, texts map[any]i18n.StrHnd, id any, catalog string) {
		t.Helper()
		h, ok := texts[id]
		if !ok {
			t.Errorf("%s von %T %q: kein Text angemeldet", what, id, id)
			return
		}

		if got, ok := de.StringLiteral(h); !ok || got != catalog {
			t.Errorf("%s von %T %q: Deutsch ist %q, der Katalog sagt %q", what, id, id, got, catalog)
		}

		if got, ok := en.StringLiteral(h); !ok || got == "" {
			t.Errorf("%s von %T %q: kein Englisch", what, id, id)
		}
	}

	checkChoices(printing.Formats(), check)
	checkChoices(printing.Designs(), check)
	checkChoices(printing.Frames(), check)
	checkChoices(printing.Mats(), check)
	checkChoices(printing.Filters(), check)
	checkChoices(printing.CaptionFonts(), check)

	for _, tpl := range printing.Templates() {
		check("Name", catalogNames, tpl.ID, tpl.Name)
		check("Beschreibung", catalogDescriptions, tpl.ID, tpl.Description)
	}

	for _, s := range []printing.State{printing.StateQueued, printing.StatePrinting, printing.StateDone, printing.StateFailed} {
		check("Zustand", catalogNames, s, s.String())
	}
}

// checkChoices prüft Namen und Hinweise einer Auswahlliste des Katalogs.
func checkChoices[T ~string](choices []printing.Choice[T], check func(what string, texts map[any]i18n.StrHnd, id any, catalog string)) {
	for _, c := range choices {
		check("Name", catalogNames, c.ID, c.Name)
		if c.Hint != "" && !strings.HasPrefix(c.Hint, "#") {
			check("Hinweis", catalogHints, c.ID, c.Hint)
		}
	}
}

// Ein Eintrag ohne angemeldeten Text, etwa aus einem neueren Katalog, zeigt
// den Text des Katalogs, statt leer zu bleiben.
func TestAnUnknownCatalogEntryFallsBackToTheCatalog(t *testing.T) {
	c := printing.Choice[printing.Format]{ID: "poster", Name: "Poster", Hint: "20 × 30 cm"}
	if got := choiceName(c); got != c.Name {
		t.Errorf("Name ist %q, erwartet %q", got, c.Name)
	}

	if got := choiceHint(c); got != c.Hint {
		t.Errorf("Hinweis ist %q, erwartet %q", got, c.Hint)
	}

	if got := jobStateName("paused"); got != "paused" {
		t.Errorf("Zustand ist %q, erwartet %q", got, "paused")
	}

	// Die Rahmenfarben behalten ihren Farbwert als Hinweis.
	for _, f := range printing.Frames() {
		if got := choiceHint(f); got != f.Hint {
			t.Errorf("Hinweis von %q ist %q, erwartet %q", f.ID, got, f.Hint)
		}
	}
}
