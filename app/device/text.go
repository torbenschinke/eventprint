package device

import (
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// Die Fehler des Geräts, die eine Person auf dem Bildschirm liest, gibt es
// auf Deutsch und Englisch. Error() bleibt der deutsche Satz für Protokoll
// und Tests; die Oberfläche zeigt sie mit localerr.Text in der Sprache des
// Geräts.
var (
	msgPinDerive = localerr.Msg("device.pin.derive",
		"PIN kann nicht abgeleitet werden",
		"the PIN cannot be derived")

	msgPinLength = localerr.Msg("device.pin.length",
		"die PIN muss 4 oder 6 Stellen haben",
		"the PIN must have 4 or 6 digits")

	msgPinDigits = localerr.Msg("device.pin.digits",
		"die PIN darf nur Ziffern enthalten",
		"the PIN may only contain digits")

	msgPinSameDigit = localerr.Msg("device.pin.same-digit",
		"die PIN darf nicht aus einer einzigen Ziffer bestehen",
		"the PIN must not repeat a single digit")

	msgPinWrong = localerr.Msg("device.pin.wrong",
		"falsche PIN",
		"wrong PIN")

	msgNoPin = localerr.Msg("device.pin.none",
		"es ist keine PIN festgelegt",
		"no PIN has been set")

	// msgPinLocked nennt die Wartezeit, wie time.Duration sie schreibt,
	// etwa 45s oder 1m0s.
	msgPinLocked = localerr.Msg("device.pin.locked",
		"zu viele Fehlversuche, noch {retry} gesperrt",
		"too many failed attempts, locked for another {retry}")

	msgKioskRunning = localerr.Msg("device.kiosk.running",
		"der Kiosk läuft bereits",
		"the kiosk is already running")

	// Die verweigerte Berechtigung nennt die Rolle im Satz. Für jede Rolle
	// gibt es einen eigenen Satz, denn ihr Name ist selbst ein Wort, das
	// übersetzt werden will; {permission} ist die Kennung der Berechtigung.
	msgDeniedOwner = localerr.Msg("device.denied.owner",
		"als Besitzer nicht erlaubt ({permission})",
		"not allowed as owner ({permission})")

	msgDeniedGuest = localerr.Msg("device.denied.guest",
		"als Gast nicht erlaubt ({permission})",
		"not allowed as guest ({permission})")

	msgDeniedOperator = localerr.Msg("device.denied.operator",
		"als Betreuung nicht erlaubt ({permission})",
		"not allowed as operator ({permission})")

	msgDeniedRole = localerr.Msg("device.denied.role",
		"als {role} nicht erlaubt ({permission})",
		"not allowed as {role} ({permission})")
)

// Die Prüfung der Betreuer-PIN vor dem Start des Kiosks, als Titel und
// Detail eines [Check].
var (
	checkPinSet = text("check.pin.set",
		"Betreuer-PIN festgelegt",
		"Operator PIN Set")

	checkPinSetDetail = text("check.pin.set.detail",
		"Für den Notausstieg ohne Neustart",
		"To leave the kiosk without a restart")

	checkNoPin = text("check.pin.none",
		"Keine Betreuer-PIN",
		"No Operator PIN")

	checkNoPinDetail = text("check.pin.none.detail",
		"Ohne sie lässt sich auf der Feier weder Papier wechseln noch die Feier beenden. Festlegen unter Kiosk-Modus › Zugang.",
		"Without it, you can neither change paper nor end the party. Set it under Kiosk Mode › Access.")
)

// text meldet einen Text des Geräts auf Deutsch und Englisch an, mit
// Platzhaltern wie {n}. Der Schlüssel beginnt mit "eventprint.device.".
func text(key, de, en string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("eventprint.device."+key), i18n.Values{language.German: de, language.English: en})
}

// german ist die Sprache, in der [Check.Title] und [Check.Detail] stehen.
func german() *i18n.Bundle {
	return i18n.Default.MustMatchBundle(language.German)
}
