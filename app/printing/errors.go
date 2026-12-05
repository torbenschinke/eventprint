package printing

import "go.wdy.de/nago/pkg/std"

// errPhotoGone tritt auf, wenn ein Foto zwischen dem Anlegen und dem
// Ausführen des Druckauftrags gelöscht wurde.
var errPhotoGone = std.NewLocalizedError(
	"Foto nicht gefunden",
	"Das Foto wurde gelöscht, bevor es gedruckt werden konnte.",
)

// ErrJobsPending tritt auf, wenn Aufträge vergessen werden sollen, während
// noch gedruckt wird.
var ErrJobsPending = std.NewLocalizedError(
	"Es wird noch gedruckt",
	"Erst wenn alle Aufträge gedruckt oder abgebrochen sind, lassen sich die Bilder löschen.",
)
