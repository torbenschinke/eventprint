package printing

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/worldiety/speclink/spec"

	"github.com/torbenschinke/eventprint/requirements/fun/druck"
)

// fakeCommand ersetzt ein CUPS-Kommando durch ein Skript, das seine
// Argumente zeilenweise mitschreibt, und liefert eine Funktion, die sie
// zurückgibt.
func fakeCommand(t *testing.T, target *string, body string) func() []string {
	t.Helper()

	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	script := filepath.Join(dir, filepath.Base(*target))

	if err := os.WriteFile(script, []byte("#!/bin/sh\necho \"$@\" >> "+log+"\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	old := *target
	*target = script
	t.Cleanup(func() { *target = old })

	return func() []string {
		data, err := os.ReadFile(log)
		if err != nil {
			return nil
		}

		return strings.Split(strings.TrimSpace(string(data)), "\n")
	}
}

// TestSettingsPrinterCancels: Alle Stornos laufen über den Drucker aus den
// Einstellungen. Ohne Cancel daran blieben Abbrechen, Wiederholen und das
// Aufräumen beim Start in CUPS wirkungslos – so geschehen am 11.12.2026.
func TestSettingsPrinterCancels(t *testing.T) {
	calls := fakeCommand(t, &cancelExecutable, "")

	printer := NewSettingsPrinter(func() Settings { return Settings{Queue: "CZ01"} })

	if _, ok := printer.(Canceller); !ok {
		t.Fatal("der Drucker aus den Einstellungen kann nicht stornieren")
	}

	cancelPrinterJob(context.Background(), printer, Job{ID: "a", PrinterJob: "CZ01-394"})

	if got := calls(); len(got) != 1 || got[0] != "-x CZ01-394" {
		t.Fatalf("Storno = %q, erwartet '-x CZ01-394'", got)
	}

	spec.Verified(t, druck.RDruckKeinNachdruck)
}

// TestSettingsPrinterCancelInTestMode: Im Testbetrieb gibt es nichts zu
// stornieren, und es darf auch kein CUPS-Kommando laufen.
func TestSettingsPrinterCancelInTestMode(t *testing.T) {
	calls := fakeCommand(t, &cancelExecutable, "")

	printer := NewSettingsPrinter(func() Settings { return Settings{} })
	cancelPrinterJob(context.Background(), printer, Job{ID: "a", PrinterJob: "CZ01-1"})

	if got := calls(); len(got) != 0 {
		t.Fatalf("Storno im Testbetrieb: %q", got)
	}
}

// TestReleaseHeldJobsUsesReleaseJob: Ein von CUPS zurückgestellter Auftrag
// wird mit "lp -i <job> -H resume" sofort angestoßen.
func TestReleaseHeldJobsUsesReleaseJob(t *testing.T) {
	fakeCommand(t, &lpstatExecutable, "printf 'CZ01-395 olaf 1024 Do 11 Dez 23:37:10 2026\\nCZ01-396 olaf 1024 Do 11 Dez 23:37:40 2026\\n'")
	calls := fakeCommand(t, &lpExecutable, "")

	n, err := ReleaseHeldJobs(context.Background(), "CZ01")
	if err != nil {
		t.Fatalf("ReleaseHeldJobs: %v", err)
	}

	if n != 2 {
		t.Fatalf("freigegeben = %d, erwartet 2", n)
	}

	got := calls()
	want := []string{"-i CZ01-395 -H resume", "-i CZ01-396 -H resume"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("lp-Aufrufe = %q, erwartet %q", got, want)
	}
}

// TestCUPSResumeReleasesHeldJobs: "Weiter drucken" gibt die Warteschlange frei
// und stößt zurückgestellte Aufträge an – beides in einem Griff.
func TestCUPSResumeReleasesHeldJobs(t *testing.T) {
	enabled := fakeCommand(t, &cupsenableExecutable, "")
	fakeCommand(t, &lpstatExecutable, "printf 'CZ01-395 olaf 1024 Do 11 Dez 23:37:10 2026\\n'")
	released := fakeCommand(t, &lpExecutable, "")

	if err := (CUPSPrinter{Queue: "CZ01"}).Resume(context.Background()); err != nil {
		t.Fatalf("Resume: %v", err)
	}

	if got := enabled(); len(got) != 1 || got[0] != "CZ01" {
		t.Fatalf("cupsenable = %q", got)
	}

	if got := released(); len(got) != 1 || got[0] != "-i CZ01-395 -H resume" {
		t.Fatalf("lp = %q", got)
	}

	spec.Verified(t, druck.RDruckFreigabe)
}

// usbPrinter bildet Drucker und USB-Bus nach: enabled ist die Freigabe der
// Warteschlange, present das Gerät am Bus, spooled die wartenden Aufträge.
type usbPrinter struct {
	stoppedPrinter

	present  bool
	spooled  []string
	released int
}

func (p *usbPrinter) Status(context.Context) PrinterStatus {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	return PrinterStatus{Queue: "CZ01", Exists: true, Enabled: p.enabled, Accepting: true, Spooled: p.spooled}
}

func (p *usbPrinter) ReleaseHeld(context.Context) (int, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.released++

	return len(p.spooled), nil
}

func (p *usbPrinter) attached() (bool, bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	return p.present, true
}

func (p *usbPrinter) set(fn func()) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	fn()
}

func (p *usbPrinter) counts() (resumed, released int) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	return p.resumed, p.released
}

func runUSBGuard(t *testing.T, p *usbPrinter, first time.Duration) {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	g := &resumeGuard{
		printer:  p,
		interval: 5 * time.Millisecond,
		first:    first,
		max:      first,
		release:  20 * time.Millisecond,
		blind:    time.Hour,
		settle:   10 * time.Millisecond,
		attached: p.attached,
	}
	go g.run(ctx)
}

func waitFor(t *testing.T, cond func() bool, msg string) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal(msg)
		}

		time.Sleep(5 * time.Millisecond)
	}
}

// TestResumeGuardKicksOnUSBAttach ist der zweite Papierwechsel vom
// 11.12.2026: Der Drucker wurde aus- und eingeschaltet. Sobald er wieder am
// Bus steht, wird freigegeben – ohne auf den planmäßigen Versuch zu warten.
func TestResumeGuardKicksOnUSBAttach(t *testing.T) {
	p := &usbPrinter{present: true}
	p.stubborn = true
	runUSBGuard(t, p, time.Hour)

	time.Sleep(50 * time.Millisecond)
	p.set(func() { p.present = false })
	time.Sleep(50 * time.Millisecond)

	if resumed, _ := p.counts(); resumed != 0 {
		t.Fatalf("ohne Drucker am Bus freigegeben: %d", resumed)
	}

	p.set(func() { p.present = true })
	waitFor(t, func() bool { r, _ := p.counts(); return r == 1 }, "nach dem Einstecken nicht freigegeben")

	spec.Verified(t, druck.RDruckFreigabe)
}

// TestResumeGuardReleasesHeldJobs: Ein zurückgestellter Auftrag (Status 6)
// lässt die Warteschlange aktiv. Er wird angestoßen, solange der Drucker
// da ist – und nicht, solange er fehlt, damit CUPS ihn nicht nach fünf
// Fehlversuchen verwirft.
func TestResumeGuardReleasesHeldJobs(t *testing.T) {
	p := &usbPrinter{present: false, spooled: []string{"CZ01-395"}}
	p.enabled = true
	runUSBGuard(t, p, time.Hour)

	time.Sleep(80 * time.Millisecond)
	if _, released := p.counts(); released != 0 {
		t.Fatalf("ohne Drucker am Bus angestoßen: %d", released)
	}

	p.set(func() { p.present = true })
	waitFor(t, func() bool { _, n := p.counts(); return n >= 2 }, "zurückgestellter Auftrag nicht angestoßen")

	p.set(func() { p.spooled = nil })
	_, before := p.counts()
	time.Sleep(80 * time.Millisecond)
	if _, after := p.counts(); after != before {
		t.Fatalf("ohne wartende Aufträge angestoßen: %d -> %d", before, after)
	}
}

// TestPrinterAttachedReadsSysfs prüft die Erkennung des CZ-01 am USB-Bus.
func TestPrinterAttachedReadsSysfs(t *testing.T) {
	dir := t.TempDir()
	old := usbDevicesDir
	usbDevicesDir = dir
	t.Cleanup(func() { usbDevicesDir = old })

	write := func(dev, vendor string) {
		if err := os.MkdirAll(filepath.Join(dir, dev), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, dev, "idVendor"), []byte(vendor+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("usb1", "1d6b")
	if present, known := PrinterAttached(); present || !known {
		t.Fatalf("ohne Drucker: present=%v known=%v", present, known)
	}

	write("1-2", "1343")
	if present, known := PrinterAttached(); !present || !known {
		t.Fatalf("mit Drucker: present=%v known=%v", present, known)
	}

	usbDevicesDir = filepath.Join(dir, "fehlt")
	if _, known := PrinterAttached(); known {
		t.Fatal("ohne sysfs darf der Zustand nicht als bekannt gelten")
	}
}

// TestDetachedPrinterIsNotReady: Ein ausgeschalteter oder abgezogener
// Drucker darf nicht als "Bereit" erscheinen, nur weil CUPS es noch nicht
// gemerkt hat.
func TestDetachedPrinterIsNotReady(t *testing.T) {
	status := PrinterStatus{Queue: "CZ01", Exists: true, Enabled: true, Accepting: true, Detached: true}

	if status.OK() {
		t.Fatal("ein abgezogener Drucker gilt als bereit")
	}

	if !strings.Contains(status.Problem(), "nicht angeschlossen") {
		t.Fatalf("Problem = %q", status.Problem())
	}

	fakeCommand(t, &lpstatExecutable, "echo 'printer CZ01 is idle.  enabled since Sat 12 Dec 2026'")

	old := printerAttached
	t.Cleanup(func() { printerAttached = old })

	printerAttached = func() (bool, bool) { return false, true }
	if s := QueryPrinter(context.Background(), "CZ01"); !s.Detached || s.OK() {
		t.Fatalf("abgezogen nicht erkannt: %+v", s)
	}

	printerAttached = func() (bool, bool) { return false, false }
	if s := QueryPrinter(context.Background(), "CZ01"); s.Detached {
		t.Fatal("ohne sysfs darf nicht auf abgezogen geschlossen werden")
	}

	printerAttached = func() (bool, bool) { return true, true }
	if s := QueryPrinter(context.Background(), "CZ01"); !s.OK() {
		t.Fatalf("angeschlossener Drucker nicht bereit: %+v", s)
	}
}
