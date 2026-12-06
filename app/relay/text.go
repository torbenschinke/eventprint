package relay

import (
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// Die Fehler der Kopplung, die eine Person auf dem Bildschirm liest, gibt es
// auf Deutsch und Englisch. Error() bleibt der deutsche Satz für Protokoll
// und Tests; die Oberfläche zeigt sie mit localerr.Text in der Sprache des
// Geräts.
var msgMail = localerr.Msg("relay.mail",
	"Das ist keine gültige Mailadresse.",
	"This is not a valid email address.")

// Die Sätze, die statt eines QR-Codes dastehen, gibt es ebenso auf Deutsch
// und Englisch. [Address.Problem] ist der deutsche Satz, [Address.ProblemIn]
// derselbe in der Sprache der Oberfläche.
var (
	problemOff = problem("off",
		"Kein Upload-Dienst eingerichtet.",
		"No upload service set up.")

	problemMissingToken = problem("missing-token",
		"Für den Upload-Dienst fehlt das Zugangstoken.",
		"The access token for the upload service is missing.")

	problemConnecting = problem("connecting",
		"Verbindung zum Upload-Dienst wird aufgebaut.",
		"Connecting to the upload service…")

	problemUnreachable = problem("unreachable",
		"Upload-Dienst nicht erreichbar.",
		"The upload service can’t be reached.")
)

// problem meldet einen Satz an, der erklärt, warum es keinen Code gibt.
func problem(key, de, en string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("eventprint.relay.problem."+key), i18n.Values{language.German: de, language.English: en})
}

// german ist die Sprache, in der [Address.Problem] steht.
func german() *i18n.Bundle {
	return i18n.Default.MustMatchBundle(language.German)
}
