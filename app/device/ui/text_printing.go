package uidevice

import (
	"strings"

	"github.com/worldiety/i18n"

	"github.com/torbenschinke/eventprint/app/printing"
)

// Die Namen aus dem Katalog des Druckens – Formate, Gestaltungen, Ränder,
// Filter, Schriften, Vorlagen und die Zustände eines Auftrags – stehen im
// Paket printing auf Deutsch. Die Oberfläche zeigt sie über diese
// Funktionen, die sie in der Sprache des Geräts nachschlagen und ohne
// Übersetzung den Namen des Katalogs nehmen.
//
// Jeder Eintrag ist unter seiner ID angemeldet, etwa
// "printing.format.single.name"; das Deutsche ist wörtlich das des Katalogs,
// ein Test wacht darüber. Die Hinweise der Rahmenfarben sind keine Texte,
// sondern Farbwerte, und Filter und Schriften haben keine; sie bleiben ohne
// Übersetzung.

// catalogNames, catalogHints und catalogDescriptions sind die Texte des
// Katalogs nach der ID ihres Eintrags. Die IDs behalten ihren Typ, sodass
// gleich geschriebene IDs verschiedener Arten verschiedene Einträge sind.
var catalogNames, catalogHints, catalogDescriptions = catalogTexts()

func catalogTexts() (names, hints, descriptions map[any]i18n.StrHnd) {
	names, hints, descriptions = map[any]i18n.StrHnd{}, map[any]i18n.StrHnd{}, map[any]i18n.StrHnd{}
	name := func(id any, de, en string) { names[id] = str(catalogKey(id, "name"), de, en) }
	hint := func(id any, de, en string) { hints[id] = str(catalogKey(id, "hint"), de, en) }
	description := func(id any, de, en string) { descriptions[id] = str(catalogKey(id, "description"), de, en) }

	// Formate. Die Hinweise sind Maße; das Englische schreibt den Punkt als
	// Dezimaltrennzeichen.
	name(printing.FormatSingle, "Einzelbild", "Single Photo")
	hint(printing.FormatSingle, "10 × 15 cm", "10 × 15 cm")
	name(printing.FormatSquare, "Quadrat", "Square")
	hint(printing.FormatSquare, "10 × 10 cm", "10 × 10 cm")
	name(printing.FormatDuo, "Zwei Bilder", "Two Photos")
	hint(printing.FormatDuo, "2 × 10 × 7,5 cm", "2 × 10 × 7.5 cm")
	name(printing.FormatStrip, "Fotostreifen", "Photo Strip")
	hint(printing.FormatStrip, "2 × 5 × 15 cm", "2 × 5 × 15 cm")
	name(printing.FormatPassport, "Passfotos", "Passport Photos")
	hint(printing.FormatPassport, "4 × 3,5 × 4,5 cm", "4 × 3.5 × 4.5 cm")
	name(printing.FormatCollage, "Collage", "Collage")
	hint(printing.FormatCollage, "3 Motive", "3 photos")

	// Gestaltungen. Das Passepartout heißt im Englischen schlicht Border;
	// "Mat" stünde zu nah an der matten Oberfläche des Drucks.
	name(printing.DesignBorderless, "Randlos", "Borderless")
	hint(printing.DesignBorderless, "bis an die Kante", "edge to edge")
	name(printing.DesignMatte, "Passepartout", "Border")
	hint(printing.DesignMatte, "gleichmäßiger Rand", "even on all sides")
	name(printing.DesignPolaroid, "Polaroid", "Polaroid")
	hint(printing.DesignPolaroid, "breiter Steg unten", "wide bottom border")
	name(printing.DesignFilm, "Film", "Film")
	hint(printing.DesignFilm, "Negativstreifen", "negative strip")
	name(printing.DesignGallery, "Galerie", "Gallery")
	hint(printing.DesignGallery, "breiter Rand mit Linie", "wide border with a line")

	// Rahmenfarben; ihr Hinweis ist der Farbwert.
	name(printing.FrameWhite, "Weiß", "White")
	name(printing.FrameCream, "Creme", "Cream")
	name(printing.FrameBlack, "Schwarz", "Black")

	// Breiten des Passepartouts.
	name(printing.MatNarrow, "5 mm", "5 mm")
	hint(printing.MatNarrow, "schmal", "narrow")
	name(printing.MatMedium, "7,5 mm", "7.5 mm")
	hint(printing.MatMedium, "mittel", "medium")
	name(printing.MatWide, "1 cm", "1 cm")
	hint(printing.MatWide, "breit", "wide")

	// Filter.
	name(printing.FilterOriginal, "Original", "Original")
	name(printing.FilterBW, "Schwarzweiß", "Black & White")
	name(printing.FilterWarm, "Warm", "Warm")
	name(printing.FilterCool, "Kühl", "Cool")
	name(printing.FilterVintage, "Vintage", "Vintage")

	// Schriften der Beschriftung.
	name(printing.FontClassic, "Klassisch", "Classic")
	name(printing.FontBold, "Kräftig", "Bold")
	name(printing.FontMono, "Schreibmaschine", "Typewriter")

	// Vorlagen des Kiosks. Die Vorlage "border" ist das Passepartout und
	// heißt im Englischen wie dessen Gestaltung.
	name(printing.TemplateFull, "Formatfüllend", "Edge to Edge")
	description(printing.TemplateFull,
		"Randlos über das ganze Papier. Die Ränder des Motivs werden passend beschnitten.",
		"Borderless across the whole sheet. The edges of the photo are cropped to fit.")
	name(printing.TemplatePassepartout, "Passepartout", "Border")
	description(printing.TemplatePassepartout,
		"Das Bild sitzt in einem weißen Rahmen, der überall gleich breit ist. Dafür wird das Bild an den Kanten etwas beschnitten.",
		"The photo sits in a white frame, equally wide on every side. To fit, the photo is cropped slightly at the edges.")
	name(printing.TemplatePolaroid, "Polaroid", "Polaroid")
	description(printing.TemplatePolaroid,
		"Sofortbild-Look mit breitem weißem Steg unten – Platz für einen Gruß.",
		"The instant photo look, with a wide white border at the bottom — room for a note.")

	// Zustände eines Druckauftrags.
	name(printing.StateQueued, "Wartet", "Waiting")
	name(printing.StatePrinting, "Druckt", "Printing")
	name(printing.StateDone, "Fertig", "Done")
	name(printing.StateFailed, "Fehler", "Failed")

	return names, hints, descriptions
}

// catalogKey ist der Schlüssel des Textes field zum Eintrag id, etwa
// "printing.mat.7_5mm.name". Punkte in der ID werden zu Unterstrichen, damit
// sie keine weitere Ebene des Schlüssels vortäuschen.
func catalogKey(id any, field string) string {
	var kind, value string
	switch v := id.(type) {
	case printing.Format:
		kind, value = "format", string(v)
	case printing.Design:
		kind, value = "design", string(v)
	case printing.FrameColor:
		kind, value = "frame", string(v)
	case printing.MatWidth:
		kind, value = "mat", string(v)
	case printing.Filter:
		kind, value = "filter", string(v)
	case printing.CaptionFont:
		kind, value = "font", string(v)
	case printing.TemplateID:
		kind, value = "template", string(v)
	case printing.State:
		kind, value = "state", string(v)
	default:
		panic("uidevice: unbekannte Art eines Katalogeintrags")
	}

	return "printing." + kind + "." + strings.ReplaceAll(value, ".", "_") + "." + field
}

// catalogText ist der Text zum Eintrag id in der Sprache des Geräts, oder
// fallback, der Text des Katalogs, wenn keiner angemeldet ist.
func catalogText(texts map[any]i18n.StrHnd, id any, fallback string) string {
	if h, ok := texts[id]; ok {
		return tr(h)
	}

	return fallback
}

// choiceName ist der Name einer Wahl aus dem Katalog.
func choiceName[T ~string](c printing.Choice[T]) string {
	return catalogText(catalogNames, c.ID, c.Name)
}

// choiceHint ist der Hinweis unter dem Namen einer Wahl.
func choiceHint[T ~string](c printing.Choice[T]) string {
	return catalogText(catalogHints, c.ID, c.Hint)
}

// templateName ist der Name einer Vorlage des Kiosks.
func templateName(t printing.Template) string {
	return catalogText(catalogNames, t.ID, t.Name)
}

// templateDescription beschreibt eine Vorlage des Kiosks.
func templateDescription(t printing.Template) string {
	return catalogText(catalogDescriptions, t.ID, t.Description)
}

// jobStateName ist der Zustand eines Druckauftrags.
func jobStateName(s printing.State) string {
	return catalogText(catalogNames, s, s.String())
}
