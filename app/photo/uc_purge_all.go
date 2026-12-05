package photo

import (
	"fmt"
	"sync"

	"go.wdy.de/nago/application/permission"
)

// PurgeAll entfernt alle Fotos samt Originalen, private wie die aller
// Feiern, und liefert deren Zahl.
//
// Gedacht für die Weitergabe der Box: Die Mediathek ist danach leer, die
// Einstellungen bleiben.
type PurgeAll func(subject permission.Auditable) (int, error)

// NewPurgeAll erzeugt den [PurgeAll] Anwendungsfall.
func NewPurgeAll(mutex *sync.Mutex, repo Repository, originals Originals) PurgeAll {
	return func(subject permission.Auditable) (int, error) {
		if err := subject.Audit(PermPurgeAll); err != nil {
			return 0, err
		}

		// Erst sperren, dann suchen: Ein Foto, das in diesem Augenblick noch
		// hereinkommt, soll nicht übrig bleiben.
		mutex.Lock()
		defer mutex.Unlock()

		victims, err := query(repo, Query{Scope: ScopeAll})
		if err != nil {
			return 0, err
		}

		for _, p := range victims {
			if err := originals.Remove(p.File); err != nil {
				return 0, fmt.Errorf("cannot remove original: %w", err)
			}

			if err := repo.DeleteByID(p.ID); err != nil {
				return 0, fmt.Errorf("cannot delete photo: %w", err)
			}
		}

		return len(victims), nil
	}
}
