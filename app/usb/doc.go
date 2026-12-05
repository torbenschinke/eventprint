// Package usb bindet einen USB-Stick an die Fotobox an.
//
// Hauptzweck ist der Weg der Fotos nach draußen: Nach der Feier liegen die im
// Kioskbetrieb entstandenen Bilder nur auf der Speicherkarte der Fotobox, und
// die hat weder Bildschirmfreigabe noch Cloud. Ein Stick ist das Einzige, was
// jeder Gastgeber dabeihat. Nebenbei lassen sich Bilder vom Stick durchsehen
// und drucken.
//
// Die Fotobox läuft als Kiosk von gift ohne Desktop und ohne
// Desktop-Automounter (gvfs ist maskiert). Niemand hängt den Stick also von
// selbst ein; das geschieht hier ausdrücklich über udisksctl, und zwar erst
// dann, wenn er gebraucht wird. Sie läuft als root und braucht dafür keine
// polkit-Freigabe.
package usb
