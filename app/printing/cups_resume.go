package printing

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"time"
)

// cupsenableExecutable gibt eine angehaltene Warteschlange wieder frei.
var cupsenableExecutable = "cupsenable"

// resumeTimeout begrenzt den Aufruf, damit ein hängender Druckdienst weder
// die Oberfläche noch die Überwachung festhält.
const resumeTimeout = 10 * time.Second

// ResumeQueue gibt eine angehaltene CUPS-Warteschlange wieder frei.
//
// Angehalten wird sie nicht von der Fotobox, sondern vom Backend: Gutenprint
// beendet sich bei "Ribbon End" und bei einer abgerissenen USB-Verbindung mit
// Status 4 ("stop printer"). Die ErrorPolicy greift dann nicht – sie gilt nur
// für Status 1 –, und die Warteschlange bleibt angehalten, bis jemand
// cupsenable aufruft. Auch über einen Neustart hinweg, denn der Zustand steht
// in printers.conf.
//
// So geschehen am 05.09.2026: Nach jedem Papierwechsel und nach jedem
// USB-Abriss durch die Kamera musste im Terminal "sudo cupsenable CZ01"
// eingegeben werden.
//
// Wie bei lpadmin genügt die Mitgliedschaft in der SystemGroup von CUPS
// ("lpadmin"), root ist nicht nötig.
func ResumeQueue(ctx context.Context, queue string) error {
	if queue == "" {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, resumeTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, cupsenableExecutable, queue).CombinedOutput()
	if err != nil {
		return fmt.Errorf("cannot resume queue %s: %w: %s", queue, err, strings.TrimSpace(string(out)))
	}

	return nil
}

// ReleaseHeldJobs gibt die Aufträge der Warteschlange frei, die CUPS
// zurückgestellt hat, und meldet, wie viele es waren.
//
// Zurückgestellt wird ein Auftrag, wenn das Backend mit Status 6 ("retry job
// later") endet – etwa, weil es den Drucker nicht findet. Am 11.12.2026 um
// 23:38:15 geschah genau das: Der Drucker war nach dem Papierwechsel aus-
// und wieder eingeschaltet worden, die Freigabe kam eine Sekunde, bevor er
// am USB-Bus stand ("No matching printers found!"). CUPS hält den Auftrag
// dann für JobRetryInterval (300 s) zurück. Die Warteschlange gilt dabei als
// aktiv, cupsenable ändert nichts, und für die Bedienung sieht es so aus,
// als wäre der Drucker bereit und täte trotzdem nichts.
//
// "lp -i <job> -H resume" ist die Release-Job-Operation. Für einen Auftrag,
// der nicht zurückgestellt ist, lehnt CUPS sie ab; das ist hier kein Fehler,
// sondern der Normalfall und wird deshalb nicht gemeldet.
func ReleaseHeldJobs(ctx context.Context, queue string) (int, error) {
	if queue == "" {
		return 0, nil
	}

	ctx, cancel := context.WithTimeout(ctx, resumeTimeout)
	defer cancel()

	pending, err := PendingJobs(ctx, queue)
	if err != nil {
		return 0, fmt.Errorf("cannot list pending jobs of %s: %w", queue, err)
	}

	released := 0
	for _, id := range pending {
		if err := exec.CommandContext(ctx, lpExecutable, "-i", id, "-H", "resume").Run(); err == nil {
			released++
		}
	}

	return released, nil
}

// Releaser wird von Druckern implementiert, die zurückgestellte Aufträge
// sofort wieder anstoßen können.
type Releaser interface {
	ReleaseHeld(ctx context.Context) (int, error)
}

// ReleaseHeld gibt die zurückgestellten Aufträge der Warteschlange frei.
func (p CUPSPrinter) ReleaseHeld(ctx context.Context) (int, error) {
	return ReleaseHeldJobs(ctx, p.Queue)
}

// ReleaseHeld gibt die zurückgestellten Aufträge der eingestellten
// Warteschlange frei. Im Testbetrieb gibt es keine.
func (p settingsPrinter) ReleaseHeld(ctx context.Context) (int, error) {
	target, ok := p.target().(Releaser)
	if !ok {
		return 0, nil
	}

	return target.ReleaseHeld(ctx)
}

// Resumer wird von Druckern implementiert, die eine angehaltene Warteschlange
// wieder freigeben können.
type Resumer interface {
	Resume(ctx context.Context) error
}

// Resume gibt die Warteschlange wieder frei und stößt zurückgestellte
// Aufträge sofort an, statt sie die restlichen Minuten bis zum nächsten
// Versuch von CUPS liegen zu lassen.
//
// Beides gehört zusammen: Nach einem Papierwechsel kann die Warteschlange
// angehalten sein (Status 4), der Auftrag zurückgestellt (Status 6) oder
// beides nacheinander. Wer "weiter drucken" tippt, meint in jedem Fall:
// jetzt.
func (p CUPSPrinter) Resume(ctx context.Context) error {
	if err := ResumeQueue(ctx, p.Queue); err != nil {
		return err
	}

	if n, err := ReleaseHeldJobs(ctx, p.Queue); err != nil {
		slog.Warn("cannot release held print jobs", "queue", p.Queue, "err", err)
	} else if n > 0 {
		slog.Info("released held print jobs", "queue", p.Queue, "jobs", n)
	}

	return nil
}

// Resume gibt die aktuell eingestellte Warteschlange frei. Im Testbetrieb
// gibt es nichts freizugeben.
func (p settingsPrinter) Resume(ctx context.Context) error {
	target, ok := p.target().(Resumer)
	if !ok {
		return nil
	}

	return target.Resume(ctx)
}
