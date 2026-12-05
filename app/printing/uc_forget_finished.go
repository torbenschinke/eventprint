package printing

import (
	"fmt"
	"sync"

	"go.wdy.de/nago/application/permission"
)

// ForgetFinished entfernt alle abgeschlossenen Druckaufträge, gedruckte wie
// fehlgeschlagene, und liefert deren Zahl. Solange ein Auftrag wartet oder
// gedruckt wird, entfernt es keinen und meldet [ErrJobsPending].
//
// Gedacht für die Weitergabe der Box: Die Aufträge zeigen auf Fotos, die
// danach nicht mehr da sind, und ihre Beschriftungen gehören zu einer
// fremden Feier.
type ForgetFinished func(subject permission.Auditable) (int, error)

// NewForgetFinished erzeugt den [ForgetFinished] Anwendungsfall.
func NewForgetFinished(mutex *sync.Mutex, repo Repository) ForgetFinished {
	return func(subject permission.Auditable) (int, error) {
		if err := subject.Audit(PermForgetFinished); err != nil {
			return 0, err
		}

		mutex.Lock()
		defer mutex.Unlock()

		var done []JobID
		for job, err := range repo.All() {
			if err != nil {
				return 0, fmt.Errorf("cannot read print jobs: %w", err)
			}

			if !job.State.Done() {
				return 0, ErrJobsPending
			}

			done = append(done, job.ID)
		}

		for _, id := range done {
			if err := repo.DeleteByID(id); err != nil {
				return 0, fmt.Errorf("cannot delete print job: %w", err)
			}
		}

		return len(done), nil
	}
}
