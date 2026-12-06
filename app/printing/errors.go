package printing

import "github.com/torbenschinke/eventprint/pkg/localerr"

// errPhotoGone tritt auf, wenn ein Foto zwischen dem Anlegen und dem
// Ausführen des Druckauftrags gelöscht wurde.
var errPhotoGone = localerr.New(msgPhotoGone)

// ErrJobsPending tritt auf, wenn Aufträge vergessen werden sollen, während
// noch gedruckt wird.
var ErrJobsPending = localerr.New(msgJobsPending)
