package uidevice

// Die Texte des Rahmens: die Apps im Dock, die Schalter im Kontrollzentrum
// und die Seiten von eventprint in den Einstellungen. Der Kiosk von gift
// bekommt sie einmal, als Griff wie txtAppPhotos.String(), und schlägt sie
// selbst in der Sprache des Geräts nach; so folgen sie auch einem Wechsel
// der Sprache.

// Die Apps im Dock und die Feier, die nicht im Dock steht.
var (
	txtAppPhotos = str("app.photos", "Fotos", "Photos")
	txtAppPrint  = str("app.print", "Drucken", "Print")
	txtAppJobs   = str("app.jobs", "Aufträge", "Jobs")
	txtAppParty  = str("app.party", "Feier", "Party")
)

// Die Schalter im Kontrollzentrum.
var (
	txtAppStartParty = str("app.party.start", "Feier starten", "Start Party")
	// txtAppOperator ist die Betreuung der Feier: der Schalter im
	// Kontrollzentrum und der Titel ihres Menüs.
	txtAppOperator = str("app.operator", "Betreuung", "Operator")
)

// Die Seiten von eventprint in den Einstellungen des Kiosks.
var (
	txtAppPagePrinter = str("app.page.printer", "Drucker & Papier", "Printer & Paper")
	txtAppPageUpload  = str("app.page.upload", "Handy-Upload", "Phone Upload")
	txtAppPageSources = str("app.page.sources", "Konten & Quellen", "Accounts & Sources")
	txtAppPageParty   = str("app.page.party", "Kiosk-Modus", "Kiosk Mode")
	txtAppPageStorage = str("app.page.storage", "Speicher & USB", "Storage & USB")
)

// Der Hinweis am unteren Rand.
var (
	txtAppOK = str("app.ok", "OK", "OK")
)
