package usb

import (
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// Die Fehler rund um den USB-Stick gibt es auf Deutsch und Englisch, denn
// sie stehen auf dem Bildschirm. Error() bleibt der deutsche Satz für
// Protokoll und Tests; die Oberfläche zeigt sie mit localerr.Text in der
// Sprache des Geräts. {name} ist der Name einer Datei oder eines Sticks, eine
// Größe steht so da, wie FormatSize sie schreibt.
var (
	// Laufwerke finden, einhängen und auswerfen.
	msgListDrives = localerr.Msg("usb.drives.list",
		"die angeschlossenen Laufwerke lassen sich nicht auflisten",
		"the connected drives cannot be listed")

	msgDriveList = localerr.Msg("usb.drives.unreadable",
		"die Laufwerksliste von lsblk ist unlesbar",
		"the drive list from lsblk cannot be read")

	msgBadBool = localerr.Msg("usb.drives.bad-bool",
		"unerwarteter Wahrheitswert {value}",
		"unexpected truth value {value}")

	msgBadSize = localerr.Msg("usb.drives.bad-size",
		"unerwartete Größe {value}",
		"unexpected size {value}")

	msgNoDrive = localerr.Msg("usb.drive.none",
		"es wurde kein USB-Stick ausgewählt",
		"no USB drive was selected")

	msgDriveGone = localerr.Msg("usb.drive.gone",
		"der USB-Stick {path} ist nicht (mehr) angeschlossen",
		"the USB drive {path} is not connected (any more)")

	// msgMountPointUnknown endet mit der Ausgabe von udisksctl.
	msgMountPointUnknown = localerr.Msg("usb.mount.unknown",
		"der USB-Stick {name} wurde eingehängt, aber sein Einhängepunkt ist unbekannt: {output}",
		"the USB drive {name} was mounted, but its mount point is unknown: {output}")

	msgMountDenied = localerr.Msg("usb.mount.denied",
		"der USB-Stick {name} darf nicht eingehängt werden; fehlt die polkit-Regel 51-eventprint-udisks.rules?",
		"the USB drive {name} may not be mounted; is the polkit rule 51-eventprint-udisks.rules missing?")

	msgMountFailed = localerr.Msg("usb.mount.failed",
		"der USB-Stick {name} lässt sich nicht einhängen",
		"the USB drive {name} cannot be mounted")

	msgUnmountFailed = localerr.Msg("usb.unmount.failed",
		"der USB-Stick {name} lässt sich nicht aushängen",
		"the USB drive {name} cannot be unmounted")

	msgBusy = localerr.Msg("usb.busy",
		"der USB-Stick wird gerade noch benutzt; bitte einen Moment warten und dann erneut auswerfen, erst danach abziehen",
		"the USB drive is still in use; please wait a moment and eject it again, only then unplug it")

	// Bilder vom Stick lesen.
	msgReadNotImage = localerr.Msg("usb.read.not-image",
		"{name} ist kein Bild auf einem USB-Stick",
		"{name} is not a picture on a USB drive")

	msgReadUnreadable = localerr.Msg("usb.read.unreadable",
		"das Bild {name} ist nicht lesbar",
		"the picture {name} cannot be read")

	msgReadOutside = localerr.Msg("usb.read.outside",
		"das Bild liegt nicht auf einem angeschlossenen USB-Stick",
		"the picture is not on a connected USB drive")

	msgNotImageFile = localerr.Msg("usb.not-image-file",
		"{name} ist keine Bilddatei",
		"{name} is not an image file")

	msgReadTooLargeSize = localerr.Msg("usb.read.too-large-size",
		"das Bild {name} ist mit {size} zu groß; höchstens {max} werden geladen",
		"the picture {name} is too large at {size}; at most {max} can be loaded")

	msgReadTooLarge = localerr.Msg("usb.read.too-large",
		"das Bild {name} ist zu groß",
		"the picture {name} is too large")

	// Fotos auf den Stick kopieren.
	msgFreeSpaceUnsupported = localerr.Msg("usb.export.free-unsupported",
		"freier Speicherplatz lässt sich auf diesem System nicht ermitteln",
		"free space cannot be determined on this system")

	msgFreeSpace = localerr.Msg("usb.export.free",
		"der freie Platz auf dem USB-Stick lässt sich nicht ermitteln",
		"the free space on the USB drive cannot be determined")

	msgNotEnoughSpace = localerr.Msg("usb.export.no-space",
		"auf dem USB-Stick ist nicht genug Platz: benötigt werden {needed}, frei sind {free}",
		"there is not enough space on the USB drive: {needed} needed, {free} free")

	msgMkdir = localerr.Msg("usb.export.mkdir",
		"der Ordner {folder} lässt sich auf dem USB-Stick nicht anlegen",
		"the folder {folder} cannot be created on the USB drive")

	msgCopy = localerr.Msg("usb.export.copy",
		"{name} ließ sich nicht auf den USB-Stick kopieren",
		"{name} could not be copied to the USB drive")

	msgSourceUnreadable = localerr.Msg("usb.export.source-unreadable",
		"das Foto {name} ist auf der Fotobox nicht mehr lesbar",
		"the photo {name} can no longer be read on the photo booth")

	msgCheckTarget = localerr.Msg("usb.export.check",
		"auf dem USB-Stick lässt sich {name} nicht prüfen",
		"{name} cannot be checked on the USB drive")

	msgNoFreeName = localerr.Msg("usb.export.no-free-name",
		"für {name} findet sich auf dem USB-Stick kein freier Dateiname",
		"there is no free file name for {name} on the USB drive")
)

// txtDrive ist der Name eines Sticks, der weder eine Bezeichnung noch
// Hersteller und Modell meldet; siehe [Drive.Title].
var txtDrive = i18n.MustString("eventprint.usb.drive", i18n.Values{
	language.German:  "USB-Stick",
	language.English: "USB Drive",
})

// german ist die Sprache, in der [Drive.Title] steht.
func german() *i18n.Bundle {
	return i18n.Default.MustMatchBundle(language.German)
}
