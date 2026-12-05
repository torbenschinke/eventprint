package printing_test

import (
	"errors"
	"testing"

	"github.com/worldiety/speclink/spec"

	"github.com/torbenschinke/eventprint/app/printing"
	"github.com/torbenschinke/eventprint/requirements/fun/archiv"
)

// Wird die Box verliehen, gehen die abgeschlossenen Aufträge mit den Fotos.
// Solange noch einer wartet, bleibt jeder: Seine Fotos würden ihm sonst
// unter dem Druck weggezogen.
func TestForgetFinishedWaitsForThePrinter(t *testing.T) {
	f := newFixture(t, &fakePrinter{})
	for id, state := range map[printing.JobID]printing.State{
		"001": printing.StateDone, "002": printing.StateFailed, "003": printing.StateQueued,
	} {
		if err := f.repo.Save(printing.Job{ID: id, State: state}); err != nil {
			t.Fatal(err)
		}
	}

	count := func() int {
		n := 0
		for _, err := range f.repo.All() {
			if err != nil {
				t.Fatal(err)
			}
			n++
		}
		return n
	}

	if _, err := f.uc.ForgetFinished(su); !errors.Is(err, printing.ErrJobsPending) {
		t.Fatalf("mit einem wartenden Auftrag: %v, erwartet ErrJobsPending", err)
	}
	if n := count(); n != 3 {
		t.Fatalf("mit einem wartenden Auftrag blieben %d von 3", n)
	}

	if err := f.repo.DeleteByID("003"); err != nil {
		t.Fatal(err)
	}
	if n, err := f.uc.ForgetFinished(su); n != 2 || err != nil {
		t.Fatalf("ForgetFinished = %d, %v", n, err)
	}
	if n := count(); n != 0 {
		t.Fatalf("danach noch %d Aufträge", n)
	}

	spec.Verified(t, archiv.RArchivLeeren)
}
