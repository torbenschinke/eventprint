package uidevice

import "github.com/worldiety/i18n"

// Die Texte der Quellen außerhalb der Mediathek: USB-Stick und NAS, und die
// Leiste, mit der man ihre Fotos auf die Box übernimmt.

// Die Leiste zum Übernehmen.
var (
	txtSrcImport      = str("sources.import", "Übernehmen und drucken", "Import and Print")
	txtSrcImportShort = str("sources.import.short", "Übernehmen", "Import")
	txtSrcImporting   = str("sources.importing", "Wird übernommen …", "Importing…")
)

// Was in einer Quelle liegt. Die Fremden heißen auf Deutsch „Bilder“, die
// auf der Box „Fotos“; im Englischen sind beides „photos“.
var (
	// txtNImages ist „1 Bild“, „3 Bilder“.
	txtNImages = qstr("sources.images.n",
		i18n.Quantities{One: "1 Bild", Other: "{n} Bilder"},
		i18n.Quantities{One: "1 photo", Other: "{n} photos"})
	// txtNImagesFirst zählt die Bilder eines Ordners, der mehr hat, als
	// gezeigt werden.
	txtNImagesFirst = qstr("sources.images.first",
		i18n.Quantities{One: "1 Bild (die ersten)", Other: "{n} Bilder (die ersten)"},
		i18n.Quantities{One: "first photo", Other: "first {n} photos"})
	// txtNFolders ist „1 Ordner“, „3 Ordner“.
	txtNFolders = qstr("sources.folders.n",
		i18n.Quantities{One: "1 Ordner", Other: "{n} Ordner"},
		i18n.Quantities{One: "1 folder", Other: "{n} folders"})
)

// Der USB-Stick.
var (
	txtSrcUSBNone     = str("sources.usb.none", "Kein USB-Stick eingesteckt. Stecke einen Stick ein – er erscheint hier von selbst.", "No USB drive connected. Plug one in and it will appear here automatically.")
	txtSrcUSBCopyHint = str("sources.usb.copy-hint", "Die Bilder werden auf die Box kopiert", "The photos will be copied to the box")
	// txtEject wirft den Stick aus; auch nach dem Kopieren auf ihn.
	txtEject         = str("sources.usb.eject", "Auswerfen", "Eject")
	txtSrcUSBEjected = str("sources.usb.ejected", "Der USB-Stick kann jetzt abgezogen werden.", "You can now remove the USB drive.")
)

// Das NAS.
var (
	txtSrcNASUnset     = str("sources.nas.unset", "Nicht eingerichtet", "Not set up")
	txtSrcNASUnsetHint = str("sources.nas.unset.hint", "Trage dein NAS einmal in den Einstellungen ein – Adresse, Benutzer und Kennwort. Danach erscheinen seine Fotos hier.", "Add your NAS in Settings once – address, user name and password. Its photos will then appear here.")
	txtSrcNASSettings  = str("sources.nas.settings", "Zu den Einstellungen", "Open Settings")
	// txtSrcNASOpening steht unter dem Titel, solange die Freigabe {name}
	// geöffnet wird.
	txtSrcNASOpening  = vstr("sources.nas.opening", "{name} · wird geöffnet …", "{name} · opening…")
	txtSrcNASRetry    = str("sources.nas.retry", "Erneut versuchen", "Try Again")
	txtSrcNASCopyHint = str("sources.nas.copy-hint", "Die Originale werden auf die Box kopiert", "The originals will be copied to the box")
	txtSrcNASNoPhotos = str("sources.nas.no-photos", "In diesem Ordner liegen keine Fotos.", "There are no photos in this folder.")
	txtSrcNASOnlyDirs = str("sources.nas.only-folders", "Hier liegen nur Ordner. Tippe oben auf einen, um hineinzusehen.", "There are only folders here. Tap one above to look inside.")
)
