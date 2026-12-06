package uidevice

import (
	"time"

	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// Die Texte der Oberfläche sind Ressourcen von github.com/worldiety/i18n in
// i18n.Default, unter Schlüsseln, die mit "eventprint." beginnen, auf Deutsch
// und Englisch. Sie sprechen die Sprache des Geräts, die die Einrichtung des
// Kiosks oder Einstellungen → Allgemein → Sprache wählt (ui.SetLanguage), und
// werden bei jedem Aufbau nachgeschlagen: Ein Wechsel der Sprache baut alles
// neu auf und ist sofort zu sehen.
//
// Deutsch steht vorn, weil es die Sprache ist, in der die Box entstanden ist;
// das Englische ist die Übersetzung. Die Texte eines Bildschirms stehen in
// text_<bereich>.go neben ihm.

// str meldet einen Text auf Deutsch und Englisch an.
func str(key, de, en string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("eventprint."+key), i18n.Values{language.German: de, language.English: en})
}

// vstr meldet einen Text mit Platzhaltern an, {name} und dergleichen.
func vstr(key, de, en string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("eventprint."+key), i18n.Values{language.German: de, language.English: en})
}

// qstr meldet einen Text an, der von einer Anzahl abhängt; die Anzahl ist {n}.
func qstr(key string, de, en i18n.Quantities) i18n.QStrHnd {
	return i18n.MustQuantityString(i18n.Key("eventprint."+key), i18n.QValues{language.German: de, language.English: en})
}

// tr ist h in der Sprache des Geräts.
func tr(h i18n.StrHnd) string { return h.Get(ui.Texts()) }

// trv ist h mit seinen Werten in der Sprache des Geräts.
func trv(h i18n.VarStrHnd, attrs ...i18n.Attr) string { return h.Get(ui.Texts(), attrs...) }

// trn ist h für n Dinge in der Sprache des Geräts; n steht als {n} im Text.
func trn(h i18n.QStrHnd, n int, attrs ...i18n.Attr) string {
	return h.Get(ui.Texts(), float64(n), append([]i18n.Attr{i18n.Int("n", n)}, attrs...)...)
}

// english meldet, ob das Gerät Englisch spricht; für die wenigen Stellen,
// an denen sich nicht nur Wörter, sondern die Form unterscheidet, wie die
// Schreibweise eines Datums.
func english() bool {
	b, _ := ui.Texts().Tag().Base()
	return b.String() == "en"
}

// dayMonth ist ein Tag ohne Jahr: „26.09.“ oder „26 Sep“.
func dayMonth(t time.Time) string {
	if english() {
		return t.Format("2") + " " + ui.MonthName(t.Month(), true)
	}

	return t.Format("02.01.")
}

// dayMonthYear ist ein Tag mit kurzem Jahr: „26.09.25“ oder „26 Sep 25“.
func dayMonthYear(t time.Time) string {
	if english() {
		return dayMonth(t) + " " + t.Format("06")
	}

	return t.Format("02.01.06")
}

// date ist ein Tag mit Jahr: „26.09.2026“ oder „26 Sep 2026“.
func date(t time.Time) string {
	if english() {
		return dayMonth(t) + " " + t.Format("2006")
	}

	return t.Format("02.01.2006")
}

// clock ist eine Uhrzeit, in beiden Sprachen mit 24 Stunden: „21:06“.
func clock(t time.Time) string { return t.Format("15:04") }

// number ist v mit decimals Nachkommastellen und dem Dezimaltrennzeichen der
// Sprache.
func number(v float64, decimals int) string {
	return i18n.FormatFloat(ui.Texts().Tag(), v, decimals, "")
}

// Texte, die viele Bildschirme brauchen.
var (
	txtCancel = str("cancel", "Abbrechen", "Cancel")
	txtClose  = str("close", "Schließen", "Close")
	txtDone   = str("done", "Fertig", "Done")
	txtDelete = str("delete", "Löschen", "Delete")
	txtSave   = str("save", "Speichern", "Save")
	txtBack   = str("back", "Zurück", "Back")
	txtHome   = str("home", "Home", "Home")
	// txtNPhotos ist „1 Foto“, „3 Fotos“.
	txtNPhotos = qstr("photos.n",
		i18n.Quantities{One: "1 Foto", Other: "{n} Fotos"},
		i18n.Quantities{One: "1 photo", Other: "{n} photos"})
)
