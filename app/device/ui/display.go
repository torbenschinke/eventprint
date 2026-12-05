package uidevice

import "github.com/worldiety/gift/geom"

// Die Box läuft an sehr verschiedenen Bildschirmen: am alten 7-Zoll-Panel mit
// 800 x 480, an 7-Zoll-Panels mit 1024 x 600, am Raspberry Pi Touch Display 2
// mit 1280 x 720 auf 5 oder 7 Zoll, an 10-Zoll-Panels und an Full-HD. Wie
// groß ein Punkt ist, wählt der Kiosk von gift nach der Pixeldichte des
// Panels, ein Punkt je 1/132 Zoll wie beim iPad, und nach der Skalierung in
// Einstellungen → Anzeige. Ein Knopf von 44 Punkten ist so gut 8 mm hoch,
// gleich auf welchem Panel. Die Oberfläche richtet nur ihre Anordnung nach
// der Fläche in Punkten.

// Unterhalb dieser Maße gilt die kompakte Größenklasse: Seitenleisten werden
// zu Leisten über dem Inhalt, Listen und Details zu zwei Bildschirmen. Der Pi
// mit 10-Zoll-Panel von 1920 x 1200 ist bei 1,75 eine Fläche von 1097 x 686,
// eines mit 1280 x 800 bei 1,25 eine von 1024 x 640, beide nicht kompakt;
// das Touch Display 2 mit 7 Zoll ist bei 1,5 eine von 853 x 480, kompakt.
const (
	compactWidth  = 1000
	compactHeight = 600
)

// isCompact meldet die kompakte Größenklasse für eine Fläche in Punkten.
func isCompact(v geom.Size) bool {
	return v.W > 0 && v.H > 0 && (v.W < compactWidth || v.H < compactHeight)
}
