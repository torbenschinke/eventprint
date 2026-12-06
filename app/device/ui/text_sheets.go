package uidevice

import "github.com/worldiety/i18n"

// Die Texte der Dialoge: Kiosk starten, Löschen und Kopieren auf einen
// USB-Stick.

// Der Start des Kiosks.
var (
	// txtKioskDefaultTitle ist der Name der Feier, wenn keiner eingestellt ist.
	txtKioskDefaultTitle = str("sheets.kiosk.default-title", "Fotobox", "Photo Booth")
	txtKioskChecking     = str("sheets.kiosk.checking", "Prüfe Drucker, Papier, Upload und Kamera …", "Checking printer, paper, upload and camera…")
	txtKioskStart        = str("sheets.kiosk.start", "Kiosk starten", "Start Kiosk")
	txtKioskStartAnyway  = str("sheets.kiosk.start-anyway", "Trotzdem starten", "Start Anyway")
	txtKioskStartTitle   = str("sheets.kiosk.title", "Kiosk starten?", "Start Kiosk?")
	txtKioskStartNotice  = str("sheets.kiosk.notice", "Der Kiosk bleibt aktiv, bis du ihn im Kontrollzentrum mit der Betreuer-PIN beendest oder die Box neu startet. Mediathek und Einstellungen sind bis dahin verborgen.", "The kiosk stays active until you end it in Control Center with the operator PIN or the box restarts. Until then, the library and settings are hidden.")
)

// Das Löschen.
var (
	txtDeleteAllTitle = str("sheets.delete-all.title", "Alle Bilder löschen?", "Delete All Photos?")
	txtDeleteAllBody  = str("sheets.delete-all.body", "Alle Fotos mit ihren Originalen, die Vorschaubilder und die abgeschlossenen Druckaufträge werden von der Box entfernt. WLAN, Upload-Dienst, Drucker und Kiosk bleiben eingestellt. Das lässt sich nicht rückgängig machen.", "All photos with their originals, the previews and finished print jobs will be removed from the box. Wi-Fi, upload service, printer and kiosk stay set up. This can’t be undone.")
	txtDeleteAll      = str("sheets.delete-all.confirm", "Alle löschen", "Delete All")
	// txtNPhotosDeleted meldet, wie viele Fotos gelöscht wurden.
	txtNPhotosDeleted = qstr("sheets.delete-all.done",
		i18n.Quantities{One: "1 Foto gelöscht.", Other: "{n} Fotos gelöscht."},
		i18n.Quantities{One: "1 photo deleted.", Other: "{n} photos deleted."})
	// txtDeleteNPhotos fragt, ob die Auswahl gelöscht werden soll.
	txtDeleteNPhotos = qstr("sheets.delete.title",
		i18n.Quantities{One: "1 Foto löschen?", Other: "{n} Fotos löschen?"},
		i18n.Quantities{One: "Delete 1 Photo?", Other: "Delete {n} Photos?"})
	txtDeleteBody = str("sheets.delete.body", "Die Originale werden von der Box entfernt. Das lässt sich nicht rückgängig machen.", "The originals will be removed from the box. This can’t be undone.")
)

// Das Kopieren auf einen USB-Stick.
var (
	// txtExportTitle ist auch die Beschriftung des Knopfs, der den Dialog
	// öffnet.
	txtExportTitle   = str("sheets.export.title", "Auf USB-Stick kopieren", "Copy to USB Drive")
	txtExportPlugIn  = str("sheets.export.plug-in", "Bitte einen USB-Stick einstecken. Er wird von selbst erkannt.", "Please plug in a USB drive. It will be detected automatically.")
	txtExportCopying = str("sheets.export.copying", "Kopiere …", "Copying…")
	// txtExportProgress ist der Stand: {done} von {total} Fotos.
	txtExportProgress = vstr("sheets.export.progress", "Kopiere {done} von {total} …", "Copying {done} of {total}…")
	// txtExportCopyN ist der Knopf, der das Kopieren beginnt.
	txtExportCopyN = qstr("sheets.export.copy",
		i18n.Quantities{One: "1 Foto kopieren", Other: "{n} Fotos kopieren"},
		i18n.Quantities{One: "Copy 1 Photo", Other: "Copy {n} Photos"})
	// txtExportSummary zählt die Fotos, die auf den Stick gehen, und nennt
	// den Ordner {folder}.
	txtExportSummary = qstr("sheets.export.summary",
		i18n.Quantities{One: "1 Foto · Ordner „{folder}“", Other: "{n} Fotos · Ordner „{folder}“"},
		i18n.Quantities{One: "1 photo · Folder “{folder}”", Other: "{n} photos · Folder “{folder}”"})
	// txtExportReport meldet das Ergebnis: {n} kopiert, {skipped} waren
	// schon auf dem Stick, alles im Ordner {folder}.
	txtExportReport = qstr("sheets.export.report",
		i18n.Quantities{One: "1 Foto kopiert, {skipped} waren schon da. Ordner: {folder}", Other: "{n} Fotos kopiert, {skipped} waren schon da. Ordner: {folder}"},
		i18n.Quantities{One: "Copied 1 photo ({skipped} already on the drive). Folder: {folder}", Other: "Copied {n} photos ({skipped} already on the drive). Folder: {folder}"})
)

// Die Ordner auf dem Stick. Sie tragen vorn das Datum, wie „2025-09-26
// Alle Fotos“, und stehen in der Sprache, die das Gerät beim Kopieren
// spricht.
var (
	txtExportFolderAll       = str("sheets.export.folder.all", "Alle Fotos", "All Photos")
	txtExportFolderSelection = str("sheets.export.folder.selection", "Auswahl", "Selection")
)
