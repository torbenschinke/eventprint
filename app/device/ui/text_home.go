package uidevice

import "github.com/worldiety/i18n"

// Die Texte des Home-Bildschirms und der Statusleiste.

// Die Angaben von eventprint in der Statusleiste: Papier und Upload-Dienst.
var (
	// txtHomeStatusPaper ist der Papiervorrat, „12 Blatt“; das Blatt als Maß
	// hat im Deutschen keine Mehrzahl.
	txtHomeStatusPaper = qstr("home.status.paper",
		i18n.Quantities{One: "{n} Blatt", Other: "{n} Blatt"},
		i18n.Quantities{One: "{n} sheet", Other: "{n} sheets"})
	txtHomeStatusUpload   = str("home.status.upload", "Upload", "Upload")
	txtHomeStatusNoUpload = str("home.status.no-upload", "Kein Upload", "No Upload")
)

// Die Begrüßung: was unter der Uhrzeit ansteht.
var (
	txtHomeNoNewPhotos = str("home.unseen.none", "Keine neuen Fotos", "No new photos")
	txtHomeUnseen      = qstr("home.unseen",
		i18n.Quantities{One: "1 neues Foto wartet im Eingang", Other: "{n} neue Fotos warten im Eingang"},
		i18n.Quantities{One: "1 new photo waiting in the Inbox", Other: "{n} new photos waiting in the Inbox"})
)

// Die Karte des Eingangs.
var (
	txtHomeInboxHeader = str("home.inbox", "EINGANG", "INBOX")
	// txtHomeInboxNew ist die Marke neben der Überschrift, „2 neu“.
	txtHomeInboxNew   = vstr("home.inbox.new", "{n} neu", "{n} new")
	txtHomeInboxEmpty = str("home.inbox.empty",
		"Noch nichts angekommen. Scanne den QR-Code mit dem Handy, um Fotos zu senden.",
		"Nothing here yet. Scan the QR code with your phone to send photos.")
	txtHomeSeeAll      = str("home.inbox.all", "Alle ansehen", "See All")
	txtHomeSeeAllShort = str("home.inbox.all.short", "Alle", "All")
	txtHomeInboxFooter = str("home.inbox.footer",
		"Vom Handy und von der Kamera – gedruckt wird erst, wenn du wählst.",
		"From phones and the camera. Nothing prints until you choose.")
	txtHomeSelectAndPrint = str("home.inbox.print", "Auswählen und drucken", "Select and Print")
)

// Die Karte des Druckers.
var (
	txtHomePrinterHeader = str("home.printer", "DRUCKER", "PRINTER")
	// txtHomePaperCapacity steht unter dem Vorrat: „von 120 Blatt“.
	txtHomePaperCapacity = qstr("home.printer.capacity",
		i18n.Quantities{One: "von {n} Blatt", Other: "von {n} Blatt"},
		i18n.Quantities{One: "of {n} sheet", Other: "of {n} sheets"})
	txtHomeViewJobs      = str("home.printer.jobs", "Aufträge ansehen", "View Jobs")
	txtHomeViewJobsShort = str("home.printer.jobs.short", "Aufträge", "Jobs")
)

// Die Karte des Handy-Uploads.
var (
	txtHomePhoneHeader      = str("home.phone", "VOM HANDY SENDEN", "SEND FROM PHONE")
	txtHomePhoneHeaderShort = str("home.phone.short", "VOM HANDY", "FROM PHONE")
	txtHomePhoneHint        = str("home.phone.hint",
		"Kamera öffnen, Code scannen, Fotos wählen. Sie landen im Eingang – gedruckt wird erst, wenn du hier auswählst.",
		"Open the camera, scan the code, choose photos. They arrive in the Inbox, and nothing prints until you select them here.")
	txtHomePhoneHintShort = str("home.phone.hint.short",
		"Code scannen, Fotos wählen – sie landen im Eingang.",
		"Scan the code, choose photos – they arrive in the Inbox.")
	// txtHomePhoneSetup steht da, wo ohne Upload-Dienst kein Code ist; problem
	// sagt, warum.
	txtHomePhoneSetup = vstr("home.phone.setup",
		"{problem} Einrichten unter Einstellungen → Handy-Upload.",
		"{problem} Set it up in Settings → Phone Upload.")
)

// Die Kapsel, die den Kiosk startet.
var (
	txtHomeKioskMode    = str("home.kiosk", "KIOSK-MODUS", "KIOSK MODE")
	txtHomeNextParty    = str("home.kiosk.next", "Nächste Feier", "Next Party")
	txtHomeUntilRestart = str("home.kiosk.until", "Aktiv bis zum Neustart", "Active until restart")
	txtHomeStartKiosk   = str("home.kiosk.start", "Kiosk starten", "Start Kiosk")
)
