package printing

import (
	"context"
	"log/slog"
	"time"
)

// Grenzen für die selbsttätige Freigabe.
//
// Bis Dezember 2026 wuchs der Abstand zwischen zwei Freigaben bis auf zwei
// Minuten. Am 11.12.2026 hieß das: Das neue Farbband war längst eingelegt,
// die Fotobox wartete aber noch bis zu zwei Minuten auf ihren nächsten
// Versuch – lange genug, dass die Betreuung die Box zweimal neu startete.
// Ein Versuch bei leerem Farbband kostet kein Papier, ohne Farbband druckt
// das Gerät nichts. Deshalb jetzt kurze, nur mäßig wachsende Abstände.
const (
	resumeCheckInterval = 5 * time.Second
	resumeFirstDelay    = 10 * time.Second
	resumeMaxDelay      = 30 * time.Second

	// releaseInterval ist der Abstand, in dem bei aktiver Warteschlange
	// zurückgestellte Aufträge angestoßen werden, solange der Drucker am
	// USB-Bus hängt.
	releaseInterval = 15 * time.Second

	// releaseBlindInterval gilt, wenn sich nicht feststellen lässt, ob der
	// Drucker angeschlossen ist. CUPS bricht einen Auftrag nach fünf
	// gescheiterten Versuchen ab ("Job aborted after 5 unsuccessful
	// attempts", so am 12.12.2026 mit Job 544). Blind im 15-Sekunden-Takt
	// angestoßen, wäre ein ausgeschalteter Drucker nach gut einer Minute
	// seinen Auftrag los.
	releaseBlindInterval = 2 * time.Minute

	// usbSettle ist die Wartezeit zwischen dem Erscheinen des Druckers am
	// USB-Bus und der Freigabe. Am 11.12.2026 kam die Freigabe eine Sekunde
	// nach dem Einstecken und damit zu früh: "Printer open failure (No
	// matching printers found!)". Das Gerät braucht nach dem Einschalten
	// einige Sekunden, bis das Backend es öffnen kann.
	usbSettle = 5 * time.Second
)

// resumeGuard bringt den Drucker nach einem Papierwechsel oder USB-Abriss
// selbsttätig wieder in Gang.
//
// Ohne ihn braucht jeder Papierwechsel und jeder USB-Abriss jemanden, der
// die Fotobox kennt – und auf einer Feier steht dort meistens niemand, der
// das tut. Er behandelt drei Fälle:
//
//   - Die Warteschlange ist angehalten (Backend-Status 4, etwa "Ribbon End").
//     Sie wird in kurzen Abständen freigegeben.
//   - Ein Auftrag ist zurückgestellt (Backend-Status 6, "retry job later").
//     Die Warteschlange gilt dann als aktiv, CUPS versucht es aber erst nach
//     fünf Minuten wieder. Der Auftrag wird angestoßen, sobald der Drucker
//     am USB-Bus hängt.
//   - Der Drucker erscheint wieder am USB-Bus, nachdem er aus- und wieder
//     eingeschaltet wurde. Dann wird ohne Wartezeit freigegeben und
//     angestoßen – das ist der Moment, in dem die Bedienung den Wechsel
//     abgeschlossen hat.
type resumeGuard struct {
	printer  Printer
	interval time.Duration
	first    time.Duration
	max      time.Duration
	release  time.Duration
	blind    time.Duration
	settle   time.Duration

	// attached meldet, ob der Drucker am USB-Bus hängt, und ob sich das
	// überhaupt feststellen ließ. Nil heißt: unbekannt.
	attached func() (present, known bool)
}

func newResumeGuard(printer Printer) *resumeGuard {
	return &resumeGuard{
		printer:  printer,
		interval: resumeCheckInterval,
		first:    resumeFirstDelay,
		max:      resumeMaxDelay,
		release:  releaseInterval,
		blind:    releaseBlindInterval,
		settle:   usbSettle,
		attached: PrinterAttached,
	}
}

func (g *resumeGuard) run(ctx context.Context) {
	tracker, ok := g.printer.(Tracker)
	if !ok {
		return
	}

	resumer, ok := g.printer.(Resumer)
	if !ok {
		return
	}

	releaser, _ := g.printer.(Releaser)

	var (
		// stoppedSince ist der Beginn des aktuellen Stillstands, der Nullwert
		// bedeutet "läuft".
		stoppedSince time.Time
		nextAttempt  time.Time
		delay        time.Duration

		nextRelease time.Time

		// wasPresent ist der USB-Zustand der vorigen Runde, kickAt der
		// Zeitpunkt der Freigabe nach dem Wiedererscheinen.
		wasPresent = true
		kickAt     time.Time
	)

	ticker := time.NewTicker(g.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		now := time.Now()

		present, known := true, false
		if g.attached != nil {
			present, known = g.attached()
		}

		if known {
			switch {
			case present && !wasPresent:
				slog.Info("printer attached to usb", "printer", g.printer.Name())
				kickAt = now.Add(g.settle)
			case !present && wasPresent:
				slog.Warn("printer detached from usb", "printer", g.printer.Name())
				kickAt = time.Time{}
			}

			wasPresent = present
		}

		status := g.status(ctx, tracker)

		// Eine fehlende Warteschlange oder eine gestoppte Annahme hat jemand
		// bewusst so eingerichtet, das lässt sich nicht durch Freigeben
		// beheben.
		if status.Err != nil || !status.Exists {
			continue
		}

		// Der Drucker ist gerade wieder aufgetaucht: jetzt alles anstoßen,
		// ohne auf den nächsten planmäßigen Versuch zu warten.
		if !kickAt.IsZero() && !now.Before(kickAt) {
			kickAt = time.Time{}

			if err := resumer.Resume(ctx); err != nil {
				slog.Error("cannot resume printer after usb attach", "printer", g.printer.Name(), "err", err)
			} else {
				slog.Info("printer resumed after usb attach", "printer", g.printer.Name())
			}

			delay = g.first
			nextAttempt = now.Add(delay)
			nextRelease = now.Add(g.release)

			continue
		}

		if status.Enabled {
			if !stoppedSince.IsZero() {
				slog.Info("printer running again", "printer", g.printer.Name(), "stopped", time.Since(stoppedSince).Round(time.Second))
				stoppedSince = time.Time{}
			}

			// Zurückgestellte Aufträge anstoßen. Nur mit wartenden Aufträgen
			// und nur, wenn der Drucker da ist – sonst verbrennt jeder
			// Anstoß einen der fünf Versuche, die CUPS einem Auftrag gibt.
			if releaser == nil || len(status.Spooled) == 0 || (known && !present) || now.Before(nextRelease) {
				continue
			}

			if known {
				nextRelease = now.Add(g.release)
			} else {
				nextRelease = now.Add(g.blind)
			}

			if n, err := releaser.ReleaseHeld(ctx); err != nil {
				slog.Warn("cannot release held print jobs", "printer", g.printer.Name(), "err", err)
			} else if n > 0 {
				slog.Info("released held print jobs", "printer", g.printer.Name(), "jobs", n)
			}

			continue
		}

		if stoppedSince.IsZero() {
			stoppedSince = now
			delay = g.first
			nextAttempt = now.Add(delay)

			slog.Warn("printer stopped by cups", "printer", g.printer.Name(), "message", status.Message)

			continue
		}

		// Ohne Drucker am Bus scheitert jede Freigabe sofort wieder. Sein
		// Wiedererscheinen löst sie ohnehin aus.
		if known && !present {
			continue
		}

		if now.Before(nextAttempt) {
			continue
		}

		if err := resumer.Resume(ctx); err != nil {
			slog.Error("cannot resume stopped printer", "printer", g.printer.Name(), "err", err)
		} else {
			slog.Info("resuming stopped printer", "printer", g.printer.Name(), "message", status.Message)
		}

		delay = min(delay*2, g.max)
		nextAttempt = now.Add(delay)
	}
}

func (g *resumeGuard) status(ctx context.Context, tracker Tracker) PrinterStatus {
	ctx, cancel := context.WithTimeout(ctx, diagnoseTimeout)
	defer cancel()

	return tracker.Status(ctx)
}
