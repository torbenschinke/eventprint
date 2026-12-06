package nas

import (
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// Die Meldungen des NAS gibt es auf Deutsch und Englisch. Error() bleibt der
// deutsche Satz für Protokoll und Tests; die Oberfläche zeigt sie mit
// localerr.Text in der Sprache des Geräts. Der Weg in die Einstellungen heißt
// im Englischen so, wie die Oberfläche ihn auf Englisch beschriftet.
var (
	msgNotConfigured = localerr.Msg("nas.not-configured",
		"Kein NAS eingerichtet. Trage es unter Einstellungen → Konten & Quellen ein.",
		"No NAS set up. Add it under Settings → Accounts & Sources.")

	msgUnreachable = localerr.Msg("nas.unreachable",
		"Das NAS antwortet nicht. Ist es eingeschaltet und im selben Netz?",
		"The NAS does not answer. Is it switched on and in the same network?")

	msgLogin = localerr.Msg("nas.login",
		"Benutzername oder Kennwort stimmen nicht.",
		"User name or password is wrong.")

	msgShare = localerr.Msg("nas.share",
		"Diese Freigabe gibt es nicht, oder der Benutzer darf sie nicht öffnen.",
		"This share does not exist, or the user may not open it.")

	msgDenied = localerr.Msg("nas.denied",
		"Der Benutzer darf diesen Ordner nicht lesen.",
		"The user may not read this folder.")

	msgNoImage = localerr.Msg("nas.no-image",
		"Das ist kein Bild, das die Box drucken kann.",
		"This is not a picture the box can print.")

	msgTooLarge = localerr.Msg("nas.too-large",
		"Das Bild ist zu groß für die Box.",
		"The picture is too large for the box.")

	// msgInvalidPath trägt den Pfad in Anführungszeichen, wie %q ihn
	// schreibt.
	msgInvalidPath = localerr.Msg("nas.invalid-path",
		"ungültiger Pfad {path}",
		"invalid path {path}")
)

// txtShareOnHost nennt eine Freigabe, {share}, mit dem NAS, auf dem sie
// liegt, {host}; siehe [Config.Title].
var txtShareOnHost = i18n.MustVarString("eventprint.nas.share-on-host", i18n.Values{
	language.German:  "{share} auf {host}",
	language.English: "{share} on {host}",
})

// german ist die Sprache, in der [Config.Title] steht.
func german() *i18n.Bundle {
	return i18n.Default.MustMatchBundle(language.German)
}
