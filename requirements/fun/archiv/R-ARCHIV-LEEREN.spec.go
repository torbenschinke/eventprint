package archiv

import "github.com/worldiety/speclink/spec"

var RArchivLeeren = spec.Requirement{
	ID:         "R-ARCHIV-LEEREN",
	Kind:       spec.Functional,
	Discipline: spec.Business,
	Status:     spec.Normative,
	Title:      "Box weitergeben",
	Text:       "Alle Fotos MÜSSEN sich mit ihren Originalen, Vorschaubildern und abgeschlossenen Druckaufträgen auf einmal löschen lassen, damit die Box verliehen werden kann; die Einstellungen – WLAN, Upload-Dienst, Drucker, Kiosk – DÜRFEN davon nicht betroffen sein. Solange noch gedruckt wird, DARF nichts gelöscht werden.",
	Sources: []spec.Source{
		{Doc: "requirements/_sources/archiv.md", Anchor: "box-weitergeben"},
	},
}
