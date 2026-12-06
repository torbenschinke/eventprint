package uidevice

import "github.com/worldiety/i18n"

// Die Texte des Druck-Studios. Die Namen der Formate, Gestaltungen, Filter
// und Schriften kommen aus dem Katalog, siehe text_printing.go.
var (
	txtStudioEmpty       = str("studio.empty", "Keine Fotos ausgewählt.", "No photos selected.")
	txtStudioChoose      = str("studio.choose", "Fotos auswählen", "Choose Photos")
	txtStudioBack        = str("studio.back", "Zurück zu den Fotos", "Back to Photos")
	txtStudioAdd         = str("studio.add", "Fotos hinzufügen", "Add Photos")
	txtStudioClear       = str("studio.clear", "Leeren", "Clear")
	txtStudioPhoto       = vstr("studio.photo", "Foto {n}", "Photo {n}")
	txtStudioPreviewBusy = str("studio.preview.busy", "Vorschau wird berechnet …", "Rendering preview…")
	txtStudioGlossy      = str("studio.finish.glossy", "Glanz", "Glossy")
	txtStudioMatte       = str("studio.finish.matte", "Matt", "Matte")

	// txtStudioTitle ist „Drucken · 6 Fotos“; {photos} ist txtNPhotos.
	txtStudioTitle = vstr("studio.title", "Drucken · {photos}", "Print · {photos}")

	// txtStudioPreview steht unter dem Blatt: „Vorschau · Blatt 2 von 3“.
	txtStudioPreview = vstr("studio.preview.sheet", "Vorschau · Blatt {sheet} von {of}", "Preview · Sheet {sheet} of {of}")

	// txtStudioPrint ist der Knopf der Druckleiste, „6 Blatt drucken“.
	txtStudioPrint = qstr("studio.print",
		i18n.Quantities{One: "{n} Blatt drucken", Other: "{n} Blatt drucken"},
		i18n.Quantities{One: "Print {n} Sheet", Other: "Print {n} Sheets"})

	// txtStudioPaperLeft steht unter dem Knopf: was nach dem Druck im
	// Drucker bleibt.
	txtStudioPaperLeft = qstr("studio.paper.left",
		i18n.Quantities{One: "Danach noch etwa {n} Blatt im Drucker", Other: "Danach noch etwa {n} Blatt im Drucker"},
		i18n.Quantities{One: "About {n} sheet will be left in the printer", Other: "About {n} sheets will be left in the printer"})

	// Die Reiter der Gestaltung. Das Format heißt im Englischen Layout: Es
	// teilt das eine Blatt auf, statt ein anderes Papier zu wählen.
	txtStudioTabFormat = str("studio.tab.format", "Format", "Layout")
	txtStudioTabDesign = str("studio.tab.design", "Design", "Design")
	txtStudioTabImage  = str("studio.tab.image", "Bild", "Photo")
	txtStudioTabText   = str("studio.tab.text", "Text", "Text")

	// Format
	txtStudioPaper = str("studio.format.paper", "Alle Formate auf 10 × 15 cm Fotopapier", "All layouts print on 10 × 15 cm photo paper")

	// Design
	txtStudioFrameColor   = str("studio.design.frame", "Rahmenfarbe", "Frame Color")
	txtStudioMatWidth     = str("studio.design.mat", "Randbreite", "Border Width")
	txtStudioDateStamp    = str("studio.design.stamp", "Datumsstempel", "Date Stamp")
	txtStudioDateStampSub = str("studio.design.stamp.hint", "Datum orange in der Ecke, wie früher", "An orange date in the corner, like the old days")

	// Bild
	txtStudioLook        = str("studio.image.look", "Farbanmutung", "Look")
	txtStudioFaceCrop    = str("studio.image.faces", "Ausschnitt auf Gesichter", "Crop to Faces")
	txtStudioFaceCropSub = str("studio.image.faces.hint", "Erkennt Personen und rückt sie ins Bild", "Finds people and keeps them in the frame")

	// Text
	txtStudioCaption            = str("studio.text.caption", "Beschriftung", "Caption")
	txtStudioCaptionPlaceholder = str("studio.text.placeholder", "z. B. Sommerfest 2026", "e.g. Summer Party 2026")
	txtStudioFont               = str("studio.text.font", "Schrift", "Font")
	txtStudioCaptionPassport    = str("studio.text.hint.passport", "Passfotos bleiben ohne Beschriftung.", "Passport photos are printed without a caption.")
	txtStudioCaptionPolaroid    = str("studio.text.hint.polaroid", "Steht im breiten Steg des Polaroids.", "Appears in the wide bottom border of the Polaroid.")
	txtStudioCaptionGallery     = str("studio.text.hint.gallery", "Steht unter dem Bild wie ein Schild im Museum.", "Appears below the photo, like a label in a museum.")
	txtStudioCaptionMatte       = str("studio.text.hint.matte", "Steht im unteren Rand des Passepartouts.", "Appears in the bottom of the border.")
	txtStudioCaptionNone        = str("studio.text.hint.none",
		"Randlos und Film haben keinen Platz für Text – wähle Polaroid, Galerie oder Passepartout.",
		"Borderless and Film leave no room for text — choose Polaroid, Gallery or Border.")
)

// Die Fehlerzeilen von humane, für Fehler, die Menschen nicht weiterhelfen.
var (
	txtHumaneUnavailable = str("humane.unavailable", "Auf diesem Gerät nicht verfügbar.", "Not available on this device.")
	txtHumaneFailed      = str("humane.failed", "Das hat nicht geklappt. Einzelheiten stehen im Protokoll.", "That didn’t work. The log has the details.")
)
