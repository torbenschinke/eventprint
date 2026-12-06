package uidevice

import "github.com/worldiety/i18n"

// Die Texte der Mediathek: Seitenleiste, Kopfzeile, leere Listen und die
// Leiste, die über einer Auswahl schwebt.

// Die Seitenleiste.
var (
	txtLibJobs    = str("library.jobs", "Aufträge", "Jobs")
	txtLibPhotos  = str("library.photos", "Fotos", "Photos")
	txtLibLibrary = str("library.section.library", "MEDIATHEK", "LIBRARY")
	txtLibEvents  = str("library.section.events", "FEIERN", "PARTIES")
	txtLibSources = str("library.section.sources", "QUELLEN", "SOURCES")
	// txtLibUSB ist der USB-Stick als Quelle; auch der Titel seiner Ansicht.
	txtLibUSB = str("library.usb", "USB-Stick", "USB Drive")
)

// Die Ausschnitte der Mediathek, mit der Zeile unter ihrem Namen. Die Namen
// stehen auch in der Seitenleiste.
var (
	txtLibInbox         = str("library.scope.inbox", "Eingang", "Inbox")
	txtLibInboxHint     = str("library.scope.inbox.hint", "Vom Handy und von der Kamera", "From phones and cameras")
	txtLibFavorites     = str("library.scope.favorites", "Favoriten", "Favorites")
	txtLibFavoritesHint = str("library.scope.favorites.hint", "Von dir markiert", "Marked by you")
	txtLibPrinted       = str("library.scope.printed", "Gedruckt", "Printed")
	txtLibPrintedHint   = str("library.scope.printed.hint", "Schon einmal auf Papier", "Already on paper")
	txtLibEvent         = str("library.scope.event", "Feier", "Party")
	txtLibEventHint     = str("library.scope.event.hint", "Fotos einer Feier im Kiosk", "Photos from a kiosk party")
	txtLibAll           = str("library.scope.all", "Alle Fotos", "All Photos")
	txtLibAllHint       = str("library.scope.all.hint", "Alles auf der Box", "Everything on the box")
)

// Was eine leere Liste sagt.
var (
	txtLibEmptyInbox     = str("library.empty.inbox", "Der Eingang ist leer. Scanne den QR-Code auf dem Home-Bildschirm mit dem Handy und sende Fotos.", "The inbox is empty. Scan the QR code on the Home screen with your phone to send photos.")
	txtLibEmptyFavorites = str("library.empty.favorites", "Noch keine Favoriten. Wähle Fotos aus und tippe auf das Herz.", "No favorites yet. Select photos and tap the heart.")
	txtLibEmptyPrinted   = str("library.empty.printed", "Noch nichts gedruckt.", "Nothing printed yet.")
	txtLibEmptyAll       = str("library.empty.all", "Noch keine Fotos auf der Box.", "No photos on the box yet.")
)

// Die Auswahl und die Leiste darüber. Die Leiste zum Übernehmen vom
// USB-Stick und vom NAS zählt die Auswahl mit denselben Texten.
var (
	txtLibDeselectAll = str("library.deselect-all", "Auswahl aufheben", "Deselect All")
	txtLibSelectAll   = str("library.select-all", "Alle auswählen", "Select All")
	// txtNSelectedPhotos ist „1 Foto ausgewählt“, „3 Fotos ausgewählt“.
	txtNSelectedPhotos = qstr("library.selected.photos",
		i18n.Quantities{One: "1 Foto ausgewählt", Other: "{n} Fotos ausgewählt"},
		i18n.Quantities{One: "1 photo selected", Other: "{n} photos selected"})
	// txtNSelectedShort ist die knappe Zählung auf kleinen Panels.
	txtNSelectedShort  = vstr("library.selected.short", "{n} ausgewählt", "{n} selected")
	txtLibFavorite     = str("library.favorite", "Favorit", "Favorite")
	txtLibFavoriteDone = str("library.favorite.done", "Als Favorit markiert.", "Marked as favorite.")
	txtLibPrint        = str("library.print", "Weiter zum Drucken", "Continue to Print")
	txtLibPrintShort   = str("library.print.short", "Drucken", "Print")
)
