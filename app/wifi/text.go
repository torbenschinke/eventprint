package wifi

import "github.com/torbenschinke/eventprint/pkg/localerr"

// Die Fehler des Funknetzes stehen auf dem Bildschirm, darum gibt es sie auf
// Deutsch und Englisch. Error() bleibt der deutsche Satz für Protokoll und
// Tests; die Oberfläche zeigt sie mit localerr.Text in der Sprache des Geräts.
var (
	msgNoSSID = localerr.Msg("wifi.no-ssid",
		"ohne Netzname kann keine Verbindung aufgebaut werden",
		"cannot connect without a network name")

	// msgConnectFailed trägt den Netznamen in Anführungszeichen, wie %q ihn
	// schreibt.
	msgConnectFailed = localerr.Msg("wifi.connect-failed",
		"Verbindung mit {ssid} fehlgeschlagen",
		"connecting to {ssid} failed")

	msgWrongPassword = localerr.Msg("wifi.wrong-password",
		"das Kennwort für {ssid} wurde nicht angenommen",
		"the password for {ssid} was not accepted")
)
