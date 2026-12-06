//go:build !linux && !darwin

package usb

import "github.com/torbenschinke/eventprint/pkg/localerr"

// StatfsFreeSpace gibt es nur auf Linux und macOS. Die Fotobox läuft auf
// Linux; macOS braucht es für die Entwicklung. Anderswo meldet der Export
// lieber einen Fehler, als ohne Platzprüfung loszukopieren.
func StatfsFreeSpace(path string) (int64, error) {
	return 0, localerr.New(msgFreeSpaceUnsupported)
}
