package photo

import "github.com/torbenschinke/eventprint/pkg/localerr"

// Die Fehler der Fotos, die eine Person auf dem Bildschirm liest, gibt es auf
// Deutsch und Englisch. Error() bleibt der deutsche Satz für Protokoll und
// Tests; die Oberfläche zeigt sie mit localerr.Text in der Sprache des Geräts.
var (
	msgNoEventToPurge = localerr.Msg("photo.purge.no-event",
		"ohne Feier gibt es nichts abzuschließen",
		"there is nothing to wrap up without a party")

	msgNoEvent = localerr.Msg("photo.no-event",
		"es läuft keine Feier",
		"no party is running")

	msgImportEmpty = localerr.Msg("photo.import.empty",
		"die Bilddatei ist leer",
		"the image file is empty")

	msgImportTooLarge = localerr.Msg("photo.import.too-large",
		"die Bilddatei ist zu groß",
		"the image file is too large")

	msgImportUnreadable = localerr.Msg("photo.import.unreadable",
		"das Bild kann nicht gelesen werden – bitte als JPEG, PNG oder HEIC senden",
		"the picture cannot be read – please send it as JPEG, PNG or HEIC")
)
