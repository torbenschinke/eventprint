package uidevice

import "github.com/worldiety/i18n"

// Die Texte der Seiten von eventprint in den Einstellungen des Kiosks:
// Drucker & Papier, Handy-Upload, Konten & Quellen, Kiosk-Modus und
// Speicher & USB. Ihre Namen beginnen mit txtSet, damit sie sich nicht mit
// denen anderer Bildschirme im selben Paket in die Quere kommen.

// Drucker & Papier.
var (
	txtSetTestMode       = str("settings.printer.test", "Testbetrieb", "Test Mode")
	txtSetQueue          = str("settings.printer.queue", "WARTESCHLANGE", "PRINT QUEUE")
	txtSetTestModeFooter = str("settings.printer.test.footer",
		"Im Testbetrieb laufen Aufträge durch, ohne dass etwas gedruckt wird.",
		"In test mode, jobs run through without anything being printed.")
	txtSetPrint       = str("settings.printer.print", "DRUCK", "PRINTING")
	txtSetSpeed       = str("settings.printer.speed", "Geschwindigkeit", "Speed")
	txtSetSpeedHint   = str("settings.printer.speed.hint", "Langsam färbt kräftiger", "Slow gives richer colors")
	txtSetSpeedSlow   = str("settings.printer.speed.slow", "Langsam", "Slow")
	txtSetSpeedNormal = str("settings.printer.speed.normal", "Normal", "Normal")
	txtSetFaceCrop    = str("settings.printer.facecrop", "Ausschnitt auf Gesichter", "Crop to Faces")
	txtSetFaceHint    = str("settings.printer.facecrop.hint", "Vorgabe für neue Druckvorgänge", "Default for new prints")
	txtSetPaper       = str("settings.printer.paper", "PAPIER", "PAPER")
	txtSetPaperLeft   = str("settings.printer.paper.left", "Vorrat", "Remaining")
	// txtSetPaperOf ist „37 von 50 Blatt“; die Größe eines Sets beginnt bei
	// 10 Blatt, darum braucht es keine Einzahl.
	txtSetPaperOf     = vstr("settings.printer.paper.of", "{left} von {capacity} Blatt", "{left} of {capacity} sheets")
	txtSetPaperPerSet = str("settings.printer.paper.capacity", "Blatt je Set", "Sheets per Pack")
	txtSetPaperRefill = str("settings.printer.paper.refill", "Neues Set eingelegt", "New Pack Loaded")
	txtSetPaperReset  = str("settings.printer.paper.refilled", "Papiervorrat zurückgesetzt.", "Paper count reset.")
	txtSetViewJobs    = str("settings.printer.jobs", "Druckaufträge ansehen", "View Print Jobs")
)

// Handy-Upload: der Upload-Dienst, die Kopplung per Code aus der Mail und
// das Token von Hand.
var (
	txtSetPaired = vstr("settings.upload.paired",
		"Verbunden mit {mail}. Gäste können jetzt Fotos senden.",
		"Connected to {mail}. Guests can now send photos.")
	txtSetCodeExpired = str("settings.upload.code.expired",
		"Der Code ist abgelaufen. Fordere einen neuen an.",
		"The code has expired. Request a new one.")
	txtSetCodeLocked = str("settings.upload.code.locked",
		"Zu viele falsche Versuche. Fordere einen neuen Code an.",
		"Too many incorrect attempts. Request a new code.")
	txtSetCodeWrong = str("settings.upload.code.wrong",
		"Der Code stimmt nicht. Bitte noch einmal.",
		"That code isn’t right. Please try again.")
	txtSetCodeSent = vstr("settings.upload.code.sent",
		"Wir haben einen Code an {mail} geschickt – falls es dazu ein Konto gibt. Er gilt 30 Minuten.",
		"We’ve sent a code to {mail} if there’s an account for it. It’s valid for 30 minutes.")
	txtSetOtherAddress   = str("settings.upload.code.other", "Andere Adresse", "Use Another Address")
	txtSetNewCode        = str("settings.upload.code.new", "Neuen Code anfordern", "Request New Code")
	txtSetOneMoment      = str("settings.upload.wait", "Einen Moment …", "One moment…")
	txtSetNotConnected   = str("settings.upload.disconnected", "Nicht verbunden", "Not Connected")
	txtSetConnectedTo    = vstr("settings.upload.connected", "Verbunden mit {account}", "Connected to {account}")
	txtSetConnectedToken = str("settings.upload.connected.token",
		"Verbunden mit einem von Hand eingetragenen Token",
		"Connected with a manually entered token")
	txtSetRequestCode   = str("settings.upload.request", "Code per Mail anfordern", "Email Me a Code")
	txtSetPairOther     = str("settings.upload.repair", "Mit anderem Konto koppeln", "Pair with Another Account")
	txtSetRequesting    = str("settings.upload.requesting", "Wird angefordert …", "Requesting…")
	txtSetAccount       = str("settings.upload.account", "KONTO", "ACCOUNT")
	txtSetMail          = str("settings.upload.mail", "Mailadresse", "Email")
	txtSetMailHint      = str("settings.upload.mail.hint", "du@example.de", "you@example.com")
	txtSetAccountFooter = str("settings.upload.account.footer",
		"Trage die Adresse deines Kontos beim Upload-Dienst ein. Du bekommst einen sechsstelligen Code per Mail und tippst ihn hier ein – die Box holt sich ihren Zugang dann selbst.",
		"Enter the email address of your upload service account. You’ll get a six-digit code by email – type it in here, and the box sets up its access on its own.")
	txtSetStatus        = str("settings.upload.status", "ZUSTAND", "STATUS")
	txtSetUploadService = str("settings.upload.service", "UPLOAD-DIENST", "UPLOAD SERVICE")
	txtSetUploadURL     = str("settings.upload.url", "Adresse", "URL")
	txtSetManualToken   = str("settings.upload.token.manual", "TOKEN VON HAND", "MANUAL TOKEN")
	txtSetToken         = str("settings.upload.token", "Token", "Token")
	txtSetTokenHint     = str("settings.upload.token.hint", "Zugangstoken", "Access token")
	txtSetSaveToken     = str("settings.upload.token.save", "Token speichern", "Save Token")
	txtSetTokenSaved    = str("settings.upload.token.saved",
		"Gespeichert. Die Verbindung wird neu aufgebaut.",
		"Saved. Reconnecting now.")
	txtSetEnterToken = str("settings.upload.token.enter", "Token von Hand eintragen", "Enter Token Manually")
)

// Konten & Quellen: die Quellen neben dem NAS.
var (
	txtSetCameraOff     = str("settings.sources.camera.off", "abgeschaltet", "Off")
	txtSetNoCamera      = str("settings.sources.camera.none", "keine Kamera", "No camera")
	txtSetMoreSources   = str("settings.sources.more", "WEITERE QUELLEN", "OTHER SOURCES")
	txtSetPhoneUpload   = str("settings.sources.phone", "Handy-Upload per QR", "Phone Upload via QR Code")
	txtSetPhoneHint     = str("settings.sources.phone.hint", "über den öffentlichen Upload-Dienst", "via the public upload service")
	txtSetAlwaysOn      = str("settings.sources.phone.value", "immer an", "Always on")
	txtSetUSBStick      = str("settings.sources.usb", "USB-Stick", "USB Drive")
	txtSetUSBHint       = str("settings.sources.usb.hint", "erscheint unter Fotos, sobald eingesteckt", "appears in Photos when plugged in")
	txtSetAutomatic     = str("settings.sources.usb.value", "automatisch", "Automatic")
	txtSetUSBCamera     = str("settings.sources.camera", "Kamera per USB", "USB Camera")
	txtSetUSBCameraHint = str("settings.sources.camera.hint", "Aufnahmen landen im Eingang", "shots arrive in the Inbox")
)

// Konten & Quellen: das NAS im Heimnetz.
var (
	txtSetNASReady = vstr("settings.nas.ready", "NAS eingerichtet: {share} auf {host}", "NAS set up: {share} on {host}")
	txtSetPassword = str("settings.nas.password", "Kennwort", "Password")
	txtSetPassKept = str("settings.nas.password.kept", "gespeichert – leer lassen", "saved – leave blank")
	txtSetChecking = str("settings.nas.checking", "wird geprüft …", "checking…")
	// txtSetReachable ist „erreichbar · 3 Ordner · 12 Bilder oben“, mit
	// txtSetNFolders und txtSetNImages für die beiden Anzahlen.
	txtSetReachable = vstr("settings.nas.reachable", "erreichbar · {folders} · {images}", "reachable · {folders} · {images}")
	txtSetNFolders  = qstr("settings.nas.folders",
		i18n.Quantities{One: "1 Ordner", Other: "{n} Ordner"},
		i18n.Quantities{One: "1 folder", Other: "{n} folders"})
	txtSetNImages = qstr("settings.nas.images",
		i18n.Quantities{One: "1 Bild oben", Other: "{n} Bilder oben"},
		i18n.Quantities{One: "1 photo at the top level", Other: "{n} photos at the top level"})
	txtSetBrowse      = str("settings.nas.browse", "Fotos durchsuchen", "Browse Photos")
	txtSetNASAddress  = str("settings.nas.host", "Adresse", "Address")
	txtSetNASHostHint = str("settings.nas.host.hint", "diskstation.local oder 192.168.178.20", "diskstation.local or 192.168.178.20")
	txtSetNASUser     = str("settings.nas.user", "Benutzer", "User Name")
	txtSetNASUserHint = str("settings.nas.user.hint", "Benutzer auf dem NAS", "User name on the NAS")
	txtSetSigningIn   = str("settings.nas.signingin", "Anmelden …", "Signing in…")
	txtSetNoShares    = str("settings.nas.noshares", "Angemeldet, aber dieser Benutzer sieht keine Freigabe.", "Signed in, but this user can’t see any shares.")
	txtSetChooseShare = str("settings.nas.choose", "Freigabe wählen:", "Choose a share:")
	txtSetFindShares  = str("settings.nas.search", "Anmelden und Freigaben suchen", "Sign In and Find Shares")
	txtSetRemoveNAS   = str("settings.nas.remove", "NAS entfernen", "Remove NAS")
	txtSetNASRemoved  = str("settings.nas.removed", "NAS entfernt. Übernommene Fotos bleiben auf der Box.", "NAS removed. Photos already copied stay on the box.")
	txtSetNASSection  = str("settings.nas.section", "NAS IM HEIMNETZ (SMB)", "NAS ON YOUR HOME NETWORK (SMB)")
	txtSetNASFootnote = str("settings.nas.footer",
		"Bei einer Synology DiskStation liegen die Fotos meist in der Freigabe „photo“ oder „home“. Am besten legst du einen eigenen Benutzer an, der die Fotos nur lesen darf: Das Kennwort liegt auf der Speicherkarte der Box.",
		"On a Synology DiskStation, photos are usually in the “photo” or “home” share. It’s best to create a separate user who can only read the photos: the password is stored on the box’s memory card.")
)

// Kiosk-Modus.
var (
	// txtSetAccentLabel ist der Name eines Farbknopfs für Bildschirmleser.
	txtSetAccentLabel = vstr("settings.kiosk.accent.label", "Farbe {color}", "Color {color}")
	txtSetPinUnset    = str("settings.kiosk.pin.unset", "nicht festgelegt", "Not set")
	txtSetPinIsSet    = str("settings.kiosk.pin.set", "festgelegt", "Set")
	txtSetKioskIntro  = str("settings.kiosk.intro",
		"Für Feiern: Gäste drucken selbst, deine Mediathek bleibt verborgen. Aktiv bis zum nächsten Neustart.",
		"For parties: guests print on their own, and your library stays hidden. Active until the next restart.")
	txtSetKioskStart   = str("settings.kiosk.start", "Kiosk starten …", "Start Kiosk…")
	txtSetEvent        = str("settings.kiosk.event", "VERANSTALTUNG", "PARTY")
	txtSetEventTitle   = str("settings.kiosk.event.title", "Titel", "Title")
	txtSetEventHint    = str("settings.kiosk.event.hint", "z. B. Hochzeit Anna & Ben", "e.g. Anna & Ben’s Wedding")
	txtSetEventColor   = str("settings.kiosk.event.color", "Eventfarbe", "Party Color")
	txtSetKioskPrint   = str("settings.kiosk.print", "DRUCKEN IM KIOSK", "PRINTING IN KIOSK MODE")
	txtSetPrintUploads = str("settings.kiosk.print.uploads", "Handy-Uploads sofort drucken", "Print Phone Uploads Right Away")
	txtSetPrintCamera  = str("settings.kiosk.print.camera", "Kamerabilder sofort drucken", "Print Camera Shots Right Away")
	txtSetGuestLayouts = str("settings.kiosk.layouts", "Layouts für Gäste", "Layouts for Guests")
	txtSetLayoutPreset = str("settings.kiosk.layouts.default", "Vorgabe ohne Wahl", "Default Layout")
	txtSetMaxCopies    = str("settings.kiosk.copies", "Höchstens je Foto", "Max Copies per Photo")
	txtSetKioskMat     = str("settings.kiosk.mat", "Rand des Passepartouts", "Border Width")
	txtSetAccess       = str("settings.kiosk.access", "ZUGANG", "ACCESS")
	txtSetOperatorPin  = str("settings.kiosk.pin", "Betreuer-PIN", "Operator PIN")
	txtSetNewPin       = str("settings.kiosk.pin.new", "Neue PIN", "New PIN")
	txtSetPinHint      = str("settings.kiosk.pin.hint", "4 oder 6 Ziffern", "4 or 6 digits")
	txtSetPinApply     = str("settings.kiosk.pin.apply", "Festlegen", "Set")
	txtSetPinSaved     = str("settings.kiosk.pin.saved", "PIN festgelegt.", "PIN set.")
	txtSetPinFootnote  = str("settings.kiosk.pin.footnote",
		"Die Betreuer-PIN gilt auf der Feier: für „Betreuung“ und „Feier beenden“ im Kontrollzentrum. Sie ist nicht der Code des Geräts aus den Systemeinstellungen, der im Heimbetrieb die Einstellungen sperrt. Wer beide gleich wählt, muss sich nur eine merken.",
		"The operator PIN applies during the party: for “Operator” and “End Party” in Control Center. It is not the device passcode from the system settings, which locks the settings in normal use. Choose the same for both and there is only one to remember.")
	// txtSetKioskFooter nennt die Knöpfe des Kontrollzentrums beim Namen;
	// er muss zu deren Texten passen.
	txtSetKioskFooter = str("settings.kiosk.footer",
		"Im Kiosk sind Einstellungen und Mediathek gesperrt. Zurück zum Heimbetrieb: das Kontrollzentrum von oben herunterziehen, „Feier beenden“ und die PIN – oder die Box aus- und wieder einschalten. „Betreuung“ dort zeigt Papier, Aufträge und USB-Stick, ohne die Feier zu beenden.",
		"In kiosk mode, Settings and the library are locked. To return to normal use, pull down Control Center from the top, tap “End Party” and enter the PIN – or turn the box off and on again. “Operator” there shows paper, jobs and the USB drive without ending the party.")
)

// Speicher & USB.
var (
	txtSetNoEvent     = str("settings.storage.noevent", "Noch keine Feier", "No Parties Yet")
	txtSetNoEventHint = str("settings.storage.noevent.hint", "Fotos aus dem Kiosk erscheinen hier je Feier.", "Photos from kiosk mode appear here, one entry per party.")
	txtSetMemoryCard  = str("settings.storage.card", "SPEICHERKARTE", "MEMORY CARD")
	txtSetUsedBy      = str("settings.storage.used", "Belegt durch Fotos", "Used by Photos")
	// txtSetUsedFiles ist „1,2 GB · 340 Dateien“; {size} ist der belegte
	// Platz.
	txtSetUsedFiles = qstr("settings.storage.used.files",
		i18n.Quantities{One: "{size} · 1 Datei", Other: "{size} · {n} Dateien"},
		i18n.Quantities{One: "{size} · 1 file", Other: "{size} · {n} files"})
	txtSetFree       = str("settings.storage.free", "Frei", "Available")
	txtSetTotal      = str("settings.storage.total", "Gesamt", "Capacity")
	txtSetCopyToUSB  = str("settings.storage.usb", "AUF USB-STICK KOPIEREN", "COPY TO USB DRIVE")
	txtSetAllPhotos  = str("settings.storage.usb.all", "Alle Fotos", "All Photos")
	txtSetCopyFooter = str("settings.storage.usb.footer",
		"Stick einstecken, Feier wählen, kopieren. Die Originale landen in einem Ordner mit dem Namen der Feier.",
		"Plug in a USB drive, choose a party, copy. The originals go into a folder named after the party.")
	txtSetLendBox    = str("settings.storage.lend", "BOX VERLEIHEN", "LENDING THE BOX")
	txtSetDeleteAll  = str("settings.storage.deleteall", "Alle Bilder löschen", "Delete All Photos")
	txtSetDeleteFoot = str("settings.storage.deleteall.footer",
		"Löscht alle Fotos, Vorschaubilder und abgeschlossenen Druckaufträge. WLAN, Upload-Dienst, Drucker und Kiosk bleiben eingestellt.",
		"Deletes all photos, previews and finished print jobs. Wi-Fi, upload service, printer and kiosk stay set up.")
)
