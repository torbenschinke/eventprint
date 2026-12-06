package printing_test

import (
	"errors"
	"testing"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/app/printing"
)

// TestPrinterProblemSpeaksTheDeviceLanguage: Der Zustand des Druckers steht
// auf einem englischen Gerät auf Englisch, mit dem Namen der Warteschlange
// und der Gerätemeldung, wie CUPS sie nennt. Problem() bleibt deutsch.
func TestPrinterProblemSpeaksTheDeviceLanguage(t *testing.T) {
	de := i18n.Default.MustMatchBundle(language.German)
	en := i18n.Default.MustMatchBundle(language.English)

	cases := []struct {
		status printing.PrinterStatus
		en     string
	}{
		{
			printing.PrinterStatus{Queue: "CZ01-e2e"},
			"The queue CZ01-e2e is not set up in CUPS.",
		},
		{
			printing.PrinterStatus{Queue: "CZ01", Exists: true, Accepting: true, Message: "Printer not ready: Ribbon End, please correct..."},
			"The printer is paused. The paper or ribbon has run out. The box tries to resume it every few moments; after changing paper or ribbon, “Loaded – Continue Printing” continues right away.",
		},
		{
			printing.PrinterStatus{Queue: "CZ01", Exists: true, Accepting: true, Message: "Fatal Printer Error: 9999 => Communication Failure, halting queue!"},
			"The printer is paused. The USB connection to the printer was lost. The box tries to resume it every few moments; after changing paper or ribbon, “Loaded – Continue Printing” continues right away.",
		},
		{
			printing.PrinterStatus{Queue: "CZ01", Exists: true, Enabled: true},
			"The queue is not accepting new jobs.",
		},
		{
			printing.PrinterStatus{Queue: "CZ01", Err: errors.New("exec: \"lpstat\": executable file not found in $PATH")},
			"The printer’s status could not be determined: exec: \"lpstat\": executable file not found in $PATH",
		},
		{
			printing.PrinterStatus{Queue: "CZ01", Exists: true, Enabled: true, Accepting: true},
			"",
		},
	}

	for _, c := range cases {
		if got := c.status.ProblemIn(en); got != c.en {
			t.Errorf("ProblemIn(en) = %q,\nerwartet       %q", got, c.en)
		}

		if got := c.status.ProblemIn(de); got != c.status.Problem() {
			t.Errorf("ProblemIn(de) = %q, Problem() = %q", got, c.status.Problem())
		}
	}
}

// TestJobMessageSpeaksTheDeviceLanguage: Ein Auftrag trägt seine Meldung
// gespeichert auf Deutsch, auch von einem früheren Lauf. Beim Anzeigen
// steht ein Satz der Fotobox auf Englisch da, samt seinem Wert; was CUPS
// meldet, bleibt, wie es ist.
func TestJobMessageSpeaksTheDeviceLanguage(t *testing.T) {
	en := i18n.Default.MustMatchBundle(language.English)
	de := i18n.Default.MustMatchBundle(language.German)

	cases := []struct {
		stored string
		en     string
	}{
		{
			"Der Auftrag wurde durch einen Neustart der Fotobox unterbrochen.",
			"The job was interrupted when the box restarted.",
		},
		{
			"Abgebrochen.",
			"Canceled.",
		},
		{
			"Der Drucker hat den Auftrag nicht ausgeführt (aborted-by-system).",
			"The printer did not carry out the job (aborted-by-system).",
		},
		{
			"CUPS hat den Auftrag auch nach 5m0s nicht als abgeschlossen gemeldet. Er wurde aus der Warteschlange entfernt, damit der Drucker ihn nicht später von sich aus nachdruckt. Möglicherweise ist das Blatt dennoch entstanden. " +
				"Achtung: Der Auftrag ließ sich nicht aus der CUPS-Warteschlange entfernen. Solange er dort liegt, kann der Drucker ihn erneut ausgeben – im Terminal hilft 'cancel -a'.",
			"CUPS still had not reported the job as finished after 5m0s. It was removed from the queue so that the printer won’t print it later by itself. The sheet may have been printed anyway. " +
				"Warning: The job could not be removed from the CUPS queue. As long as it is there, the printer may print it again. In a terminal, 'cancel -a' helps.",
		},
		{
			"Das Foto wurde gelöscht, bevor es gedruckt werden konnte.",
			"The photo was deleted before it could be printed.",
		},
		{
			"The print file could not be opened.",
			"The print file could not be opened.",
		},
		{
			"",
			"",
		},
	}

	for _, c := range cases {
		job := printing.Job{State: printing.StateFailed, Message: c.stored}

		if got := job.MessageIn(en); got != c.en {
			t.Errorf("MessageIn(en) = %q,\nerwartet       %q", got, c.en)
		}

		if got := job.MessageIn(de); got != c.stored {
			t.Errorf("MessageIn(de) = %q, gespeichert %q", got, c.stored)
		}
	}
}
