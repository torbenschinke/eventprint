package printing

import (
	"context"
	"os/exec"
	"strings"

	"github.com/worldiety/i18n"

	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// PrinterStatus beschreibt den Zustand einer CUPS-Warteschlange.
//
// Die Druckstatus-Seite zeigt ihn an, damit die häufigsten Ursachen ohne
// Terminal erkennbar sind: Warteschlange gelöscht, Drucker angehalten, oder
// Annahme gestoppt.
type PrinterStatus struct {
	// Queue ist der abgefragte Name.
	Queue string

	// Exists ist falsch, wenn es die Warteschlange nicht gibt – etwa nach
	// einem Tippfehler oder wenn CUPS nicht läuft.
	Exists bool

	// Enabled ist falsch, wenn der Drucker angehalten wurde. Aufträge bleiben
	// dann in der Warteschlange liegen, statt zu drucken.
	Enabled bool

	// Accepting ist falsch, wenn die Warteschlange keine neuen Aufträge
	// annimmt.
	Accepting bool

	// Detached ist wahr, wenn der Drucker nachweislich nicht am USB-Bus
	// hängt – ausgeschaltet oder abgezogen. CUPS merkt das erst beim
	// nächsten Auftrag; bis Dezember 2026 meldete die Fotobox deshalb
	// "Bereit" für einen Drucker, der gar nicht da war.
	Detached bool

	// Message ist die Zustandsmeldung des Geräts, z. B. "Out of paper".
	Message string

	// Spooled sind die Aufträge, die CUPS noch nicht abgeschlossen hat.
	//
	// Diese Liste ist die Warteschlange des Druckdienstes, nicht die der
	// Fotobox. Beide können auseinanderlaufen – etwa wenn die Fotobox einen
	// Auftrag aufgegeben hat, CUPS ihn aber weiterhin ausliefern will. Genau
	// dieser Unterschied blieb bisher unsichtbar.
	Spooled []string

	// Err beschreibt, warum der Zustand nicht ermittelt werden konnte.
	Err error
}

// OK meldet, ob aus Sicht von CUPS alles bereit ist.
func (s PrinterStatus) OK() bool {
	return s.Err == nil && s.Exists && !s.Detached && s.Enabled && s.Accepting
}

// Problem beschreibt in einem Satz, was der Aufstellung im Weg steht.
// Ein leeres Ergebnis bedeutet, dass alles bereit ist. Der Satz ist deutsch;
// die Oberfläche zeigt ihn mit [PrinterStatus.ProblemIn] in ihrer Sprache.
func (s PrinterStatus) Problem() string {
	return s.ProblemIn(german())
}

// ProblemIn ist [PrinterStatus.Problem] in der Sprache von b. Name der
// Warteschlange, Fehler und Gerätemeldung stehen darin, wie sie sind.
func (s PrinterStatus) ProblemIn(b *i18n.Bundle) string {
	switch {
	case s.Err != nil:
		return statusUnknown.Get(b, i18n.String("err", localerr.Text(s.Err, b)))
	case !s.Exists:
		return statusNoQueue.Get(b, i18n.String("queue", s.Queue))
	case s.Detached:
		return statusDetached.Get(b)
	case !s.Enabled:
		cause := s.cause(b)
		if cause != "" {
			cause += " "
		}

		return statusPaused.Get(b, i18n.String("cause", cause))
	case !s.Accepting:
		return statusRejecting.Get(b)
	default:
		return ""
	}
}

// cause übersetzt die Gerätemeldung in die Handlung, die sie verlangt, in
// der Sprache von b.
//
// Die Meldungen stammen aus dem Gutenprint-Backend und sind nicht übersetzt,
// etwa "Printer not ready: Ribbon End, please correct..." oder "Fatal
// Printer Error: 9999 => Communication Failure, halting queue!".
func (s PrinterStatus) cause(b *i18n.Bundle) string {
	lower := strings.ToLower(s.Message)

	switch {
	case strings.Contains(lower, "ribbon"), strings.Contains(lower, "paper"), strings.Contains(lower, "media"):
		return causeMedia.Get(b)
	case strings.Contains(lower, "communication"), strings.Contains(lower, "libusb"):
		return causeUSB.Get(b)
	default:
		return ""
	}
}

// QueryPrinter ermittelt den Zustand einer Warteschlange.
func QueryPrinter(ctx context.Context, queue string) PrinterStatus {
	status := PrinterStatus{Queue: queue}

	// "lpstat -p" meldet Freigabe und Gerätemeldung, "-a" die Annahme. Beide
	// Ausgaben sind übersetzt, weshalb ausschließlich der Rückgabewert und
	// die maschinenlesbaren Anteile ausgewertet werden.
	printerOut, printerErr := exec.CommandContext(ctx, lpstatExecutable, "-p", queue).CombinedOutput()
	acceptOut, acceptErr := exec.CommandContext(ctx, lpstatExecutable, "-a", queue).CombinedOutput()

	if printerErr != nil && len(printerOut) == 0 {
		status.Err = printerErr
		return status
	}

	// Eine unbekannte Warteschlange quittiert lpstat mit einem Fehlercode.
	status.Exists = printerErr == nil
	status.Enabled = status.Exists && !isDisabled(string(printerOut))
	status.Accepting = acceptErr == nil && !isRejecting(string(acceptOut))
	status.Message = deviceMessage(string(printerOut))

	if present, known := printerAttached(); known && !present {
		status.Detached = true
	}

	if status.Exists {
		if spooled, err := PendingJobs(ctx, queue); err == nil {
			status.Spooled = spooled
		}
	}

	return status
}

// printerAttached ist [PrinterAttached], in Tests ersetzbar.
var printerAttached = PrinterAttached

// isDisabled erkennt den angehaltenen Zustand.
//
// lpstat übersetzt den Satz, das Schlüsselwort "disabled" bzw. "deaktiviert"
// bleibt aber erhalten; zusätzlich wird die englische Fassung berücksichtigt,
// falls die Fotobox ohne deutsche Locale läuft.
func isDisabled(out string) bool {
	lower := strings.ToLower(out)

	return strings.Contains(lower, "disabled") || strings.Contains(lower, "deaktiviert")
}

// isRejecting erkennt eine Warteschlange, die keine Aufträge annimmt.
func isRejecting(out string) bool {
	lower := strings.ToLower(out)

	return strings.Contains(lower, "not accepting") || strings.Contains(lower, "nicht an")
}

// deviceMessage schneidet die Zustandsmeldung des Geräts heraus. Sie steht
// eingerückt unter der Kopfzeile, z. B.
//
//	Drucker CZ01 ist im Leerlauf.  Aktiviert seit ...
//		Printing started (1 copies)
func deviceMessage(out string) string {
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "\t") && !strings.HasPrefix(line, " ") {
			continue
		}

		if msg := strings.TrimSpace(line); msg != "" {
			return msg
		}
	}

	return ""
}
