package uidevice

// Die Texte der Feier: der Bildschirm der Gäste, ihr Dialog zum Drucken und
// das Menü der Betreuung.

// Der geführte Zugriff. txtKioskEndParty bekommt der Kiosk als Griff, für den
// Knopf im Kontrollzentrum; das Menü der Betreuung zeigt ihn ebenso.
var (
	txtKioskEndParty = str("kiosk.end", "Feier beenden", "End Party")
)

// Der Bildschirm der Gäste.
var (
	txtKioskPrinting = str("kiosk.printing", "Wird gedruckt", "Printing")
	// txtKioskQueue ist der Druck mit n weiteren Aufträgen dahinter.
	txtKioskQueue = vstr("kiosk.printing.queue",
		"Wird gedruckt · noch {n} in der Warteschlange",
		"Printing · {n} more in the queue")
	txtKioskEmpty = str("kiosk.empty",
		"Noch keine Fotos. Das erste Bild von Kamera oder Handy erscheint hier.",
		"No photos yet. The first picture from the camera or a phone appears here.")
	txtKioskTap = str("kiosk.tap", "Tippe auf ein Foto, um es zu drucken", "Tap a photo to print it")
)

// Die Einladung, eigene Fotos zu senden.
var (
	txtKioskInviteUnavailable = str("kiosk.invite.unavailable", "Gerade nicht möglich", "Not available right now")
	txtKioskCameraOff         = str("kiosk.camera.off", "Kamera nicht verbunden", "Camera not connected")
	txtKioskCameraReady       = str("kiosk.camera.ready", "Kamera bereit", "Camera ready")
	txtKioskInviteTitle       = str("kiosk.invite", "Eigene Fotos drucken", "Print Your Own Photos")
	txtKioskInviteSteps       = str("kiosk.invite.steps", "Scannen · Foto wählen · abholen", "Scan · Choose a photo · Pick it up")
)

// Der Dialog, in dem ein Gast sein Foto druckt.
var (
	txtKioskQuestion = str("kiosk.print.question", "Wie soll dein Foto aussehen?", "How should your photo look?")
	// txtKioskCloses zählt die Sekunden, bis der Dialog sich schließt.
	txtKioskCloses    = vstr("kiosk.print.closes", "schließt in {n} s", "closes in {n} s")
	txtKioskCopies    = str("kiosk.print.copies", "Anzahl", "Copies")
	txtKioskMaxCopies = vstr("kiosk.print.max", "höchstens {n}", "up to {n}")
	txtKioskPrint     = str("kiosk.print", "Drucken", "Print")
	txtKioskPrinted   = str("kiosk.print.done", "Dein Foto wird gedruckt. Abholen am Drucker.", "Your photo is printing. Pick it up at the printer.")
)

// Das Menü der Betreuung.
var (
	txtKioskLock       = str("kiosk.operator.lock", "Sperren", "Lock")
	txtKioskCopyToUSB  = str("kiosk.operator.usb", "Fotos auf USB-Stick kopieren", "Copy Photos to USB Drive")
	txtKioskUnlockNote = str("kiosk.operator.note",
		"Die Freischaltung endet nach zehn Minuten von selbst. Ausschalten der Box führt ebenfalls zurück in den Heimbetrieb.",
		"Operator access ends by itself after ten minutes. Turning off the box also returns it to home mode.")
)
