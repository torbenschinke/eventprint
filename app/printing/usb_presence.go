package printing

import (
	"os"
	"path/filepath"
	"strings"
)

// citizenVendorID ist die USB-Herstellerkennung von Citizen Systems, unter
// der sich der CZ-01 meldet (1343:000c).
const citizenVendorID = "1343"

// usbDevicesDir ist das Verzeichnis, in dem Linux die USB-Geräte aufführt.
var usbDevicesDir = "/sys/bus/usb/devices"

// PrinterAttached meldet, ob ein Citizen-Drucker am USB-Bus hängt.
//
// known ist falsch, wenn sich das nicht feststellen lässt – etwa auf einem
// Entwicklungsrechner ohne sysfs. Dann darf daraus nichts geschlossen werden.
//
// Bewusst wird sysfs gelesen und nicht das Gutenprint-Backend gefragt: Das
// Backend findet den Drucker nicht, solange ein Druckauftrag ihn belegt, und
// braucht root. sysfs beantwortet nur die eine Frage, ob das Gerät am Bus
// steht, ohne es zu öffnen.
func PrinterAttached() (present, known bool) {
	vendors, err := filepath.Glob(filepath.Join(usbDevicesDir, "*", "idVendor"))
	if err != nil {
		return false, false
	}

	if len(vendors) == 0 {
		// Ganz ohne USB-Geräte gibt es auch keinen Hub; das ist ein System
		// ohne sysfs und kein abgezogener Drucker.
		if _, err := os.Stat(usbDevicesDir); err != nil {
			return false, false
		}
	}

	for _, file := range vendors {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		if strings.EqualFold(strings.TrimSpace(string(data)), citizenVendorID) {
			return true, true
		}
	}

	return false, true
}
