package cfgdevice

import (
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// Die Prüfungen vor dem Start des Kiosks gibt es auf Deutsch und Englisch,
// als Titel und Detail eines device.Check. Werte wie eine Anzahl stehen als
// Platzhalter darin, etwa {n}; Namen von Warteschlange und Kamera stehen als
// Detail da, wie sie sind.

// Der Drucker.
var (
	probeNoPrinter = text("printer.none",
		"Kein Drucker eingerichtet",
		"No Printer Set Up")

	probeNoPrinterDetail = text("printer.none.detail",
		"Aufträge laufen durch, gedruckt wird nichts",
		"Jobs go through, but nothing is printed")

	probePrinterUnknown = text("printer.unknown",
		"Drucker nicht abfragbar",
		"Can’t Check Printer")

	probePrinterNotReady = text("printer.not-ready",
		"Drucker nicht bereit",
		"Printer Not Ready")

	probePrinterReady = text("printer.ready",
		"Drucker bereit",
		"Printer Ready")
)

// Das Papier.
var (
	probePaperEmpty = text("paper.empty",
		"Papier leer",
		"Out of Paper")

	probePaperEmptyDetail = text("paper.empty.detail",
		"Bitte ein neues Set einlegen und in den Einstellungen melden",
		"Load a new pack and update the count in Settings")

	// probePaperLow ist ein Vorrat von wenigen Blatt, {n}; das Englische
	// braucht für ein einziges Blatt einen eigenen Satz, probePaperLast.
	probePaperLow = text("paper.low",
		"Nur noch {n} Blatt",
		"Only {n} Sheets Left")

	probePaperLast = text("paper.last",
		"Nur noch 1 Blatt",
		"Only 1 Sheet Left")

	probePaperLowDetail = text("paper.low.detail",
		"Ein Ersatzset bereitlegen",
		"Have a spare pack ready")

	// probePaperLeft ist ein reichlicher Vorrat, {n} Blatt.
	probePaperLeft = text("paper.left",
		"{n} Blatt Papier",
		"{n} Sheets of Paper")

	probePaperLeftDetail = text("paper.left.detail",
		"Reicht für etwa so viele Ausdrucke",
		"Enough for about as many prints")
)

// Der Handy-Upload.
var (
	probeUploadReady = text("upload.ready",
		"Handy-Upload erreichbar",
		"Phone Upload Available")

	probeUploadReadyDetail = text("upload.ready.detail",
		"Der QR-Code führt über den Upload-Dienst",
		"The QR code works through the upload service")

	probeNoUpload = text("upload.none",
		"Kein Handy-Upload",
		"No Phone Upload")

	probeNoUploadDetail = text("upload.none.detail",
		"Gäste können nur über die Kamera drucken",
		"Guests can only print from the camera")

	probeUploadUnreachable = text("upload.unreachable",
		"Upload-Dienst nicht erreichbar",
		"Upload Service Not Reachable")

	probeUploadUnreachableDetail = text("upload.unreachable.detail",
		"Ohne Internet zeigt der Kiosk keinen QR-Code",
		"Without internet, the kiosk shows no QR code")
)

// Die Kamera.
var (
	probeCameraOff = text("camera.off",
		"Kamera abgeschaltet",
		"Camera Turned Off")

	probeCameraOffDetail = text("camera.off.detail",
		"Nur Handy-Uploads",
		"Phone uploads only")

	probeCameraReady = text("camera.ready",
		"Kamera verbunden",
		"Camera Connected")

	probeNoCamera = text("camera.none",
		"Keine Kamera angeschlossen",
		"No Camera Connected")

	probeNoCameraDetail = text("camera.none.detail",
		"Gäste können nur vom Handy drucken",
		"Guests can only print from their phones")
)

// text meldet einen Text der Prüfungen auf Deutsch und Englisch an. Der
// Schlüssel beginnt mit "eventprint.device.probe.".
func text(key, de, en string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("eventprint.device.probe."+key), i18n.Values{language.German: de, language.English: en})
}
