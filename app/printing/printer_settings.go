package printing

import (
	"context"
)

// TestModeName ist der Anzeigename, solange keine Warteschlange gewählt ist.
const TestModeName = "Testmodus (kein Drucker)"

// LoadSettings liefert die aktuell gültigen Druckereinstellungen.
type LoadSettings func() Settings

// settingsPrinter leitet jeden Auftrag an das Ziel weiter, das gerade in den
// Einstellungen steht.
//
// Die Einstellung wird bewusst pro Auftrag gelesen und nicht beim Start
// zwischengespeichert: Wer die Fotobox während der Veranstaltung umkonfiguriert
// – etwa weil der Drucker gewechselt wurde – soll das Ergebnis sofort sehen,
// ohne die laufende Anwendung neu starten zu müssen.
type settingsPrinter struct {
	load LoadSettings

	// policy stellt die gewählte Warteschlange einmalig auf abort-job um.
	// Zeiger, damit die Merkliste auch über Kopien des Werts hinweg gilt.
	policy *policyGuard
}

// NewSettingsPrinter erzeugt einen Drucker, der seiner Konfiguration folgt.
func NewSettingsPrinter(load LoadSettings) Printer {
	return settingsPrinter{load: load, policy: &policyGuard{}}
}

func (p settingsPrinter) Name() string {
	return p.target().Name()
}

func (p settingsPrinter) Print(ctx context.Context, jpg []byte, name string) (Result, error) {
	target := p.target()

	// Vor dem ersten Auftrag an eine Warteschlange deren Fehlerbehandlung
	// absichern. Hier und nicht in target(): Die Oberfläche fragt den Zustand
	// im Sekundentakt ab, ein lpadmin-Aufruf gehört dort nicht hin.
	p.EnsureErrorPolicy(ctx)

	return target.Print(ctx, jpg, name)
}

// EnsureErrorPolicy stellt die eingestellte Warteschlange auf [AbortPolicy] um.
//
// Im Testbetrieb gibt es nichts umzustellen.
func (p settingsPrinter) EnsureErrorPolicy(ctx context.Context) {
	if p.policy == nil {
		return
	}

	if cups, ok := p.target().(CUPSPrinter); ok {
		p.policy.ensure(ctx, cups.Queue)
	}
}

// Await verfolgt den Auftrag über denselben Kanal, an den er übergeben wurde.
func (p settingsPrinter) Await(ctx context.Context, jobID string) Outcome {
	target, ok := p.target().(Tracker)
	if !ok {
		return Outcome{Done: true, Success: true}
	}

	return target.Await(ctx, jobID)
}

// Status beschreibt den Zustand des aktuell eingestellten Druckers.
func (p settingsPrinter) Status(ctx context.Context) PrinterStatus {
	target, ok := p.target().(Tracker)
	if !ok {
		return PrinterStatus{Queue: p.Name(), Exists: true, Enabled: true, Accepting: true}
	}

	return target.Status(ctx)
}

// Cancel nimmt einen Auftrag über denselben Kanal zurück, an den er
// übergeben wurde.
//
// Diese Methode fehlte bis Dezember 2026. Alle Stornos der Fotobox laufen
// über diesen Drucker, und ohne sie hat cancelPrinterJob jedes Storno
// stillschweigend übersprungen: Abbrechen, Wiederholen und das Aufräumen
// beim Start ließen den Auftrag in CUPS liegen. Am 11.12.2026 kamen so
// Aufträge nach dem Papierwechsel noch aus dem Drucker, die die Fotobox
// längst als fehlgeschlagen führte.
func (p settingsPrinter) Cancel(ctx context.Context, jobID string) error {
	target, ok := p.target().(Canceller)
	if !ok {
		return nil
	}

	return target.Cancel(ctx, jobID)
}

// PrintFinish druckt mit einer bestimmten Oberfläche.
//
// Die Oberfläche gehört zum Blatt und nicht zum Drucker: Im Druck-Studio
// wählt man sie je Auftrag. Deshalb überschreibt sie hier die Vorgabe.
func (p settingsPrinter) PrintFinish(ctx context.Context, jpg []byte, name string, finish Finish) (Result, error) {
	target := p.target()

	p.EnsureErrorPolicy(ctx)

	if cups, ok := target.(CUPSPrinter); ok {
		cups.Laminate = finish.laminate()
		return cups.Print(ctx, jpg, name)
	}

	return target.Print(ctx, jpg, name)
}

// FinishPrinter wird von Druckern implementiert, die die Oberfläche je
// Auftrag wählen können.
type FinishPrinter interface {
	PrintFinish(ctx context.Context, jpg []byte, name string, finish Finish) (Result, error)
}

// target wählt anhand der Einstellungen den konkreten Ausgabekanal.
func (p settingsPrinter) target() Printer {
	if p.load == nil {
		return DiscardPrinter{}
	}

	cfg := p.load()
	if cfg.TestMode() {
		return DiscardPrinter{}
	}

	return CUPSPrinter{
		Queue:      cfg.Queue,
		PageSize:   cfg.PageSize,
		PrintSpeed: cfg.Speed(),
	}
}

// TestPrinter wird von Ausgabekanälen implementiert, die nicht wirklich
// drucken. Die Oberfläche kann so ohne Namensvergleich erkennen, dass die
// Fotobox noch eingerichtet werden muss.
type TestPrinter interface {
	TestMode() bool
}

// TestMode meldet der Oberfläche, dass nur simuliert wird.
func (DiscardPrinter) TestMode() bool { return true }

// TestMode folgt der aktuellen Einstellung.
func (p settingsPrinter) TestMode() bool {
	t, ok := p.target().(TestPrinter)
	return ok && t.TestMode()
}

// IsTestMode meldet, ob der übergebene Drucker nur simuliert.
func IsTestMode(p Printer) bool {
	t, ok := p.(TestPrinter)
	return ok && t.TestMode()
}

// ErrorPolicyEnforcer wird von Druckern implementiert, die die Fehlerbehandlung
// ihrer Warteschlange beim Druckdienst absichern können.
//
// Die Verdrahtung nutzt das, um die Umstellung schon beim Start anzustoßen,
// statt auf den ersten Auftrag zu warten.
type ErrorPolicyEnforcer interface {
	EnsureErrorPolicy(ctx context.Context)
}
