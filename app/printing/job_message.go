package printing

import (
	"strings"
	"sync"

	"github.com/worldiety/i18n"
)

// MessageIn ist [Job.Message] in der Sprache von b.
//
// Die Meldung wird mit dem Auftrag gespeichert, und zwar auf Deutsch – auch
// die eines Auftrags von gestern, als das Gerät vielleicht noch eine andere
// Sprache sprach. Übersetzt wird sie darum erst beim Anzeigen: Einen Satz,
// den die Fotobox selbst geschrieben hat, erkennt MessageIn wieder und gibt
// ihn in der Sprache von b aus, samt seinem Wert. Was CUPS meldet, ist
// englisch und bleibt, wie es ist, ebenso jede andere unbekannte Meldung.
func (j Job) MessageIn(b *i18n.Bundle) string {
	return messageIn(j.Message, b)
}

func messageIn(msg string, b *i18n.Bundle) string {
	// Der Hinweis auf einen liegen gebliebenen Auftrag steht hinter der
	// eigentlichen Meldung, mit einem Leerzeichen dazwischen.
	if rest, ok := strings.CutSuffix(msg, " "+jobNotRemoved.Get(german())); ok {
		return messageIn(rest, b) + " " + jobNotRemoved.Get(b)
	}

	t := messages()
	if h, ok := t.fixed[msg]; ok {
		return h.Get(b)
	}

	for _, p := range t.patterns {
		if v, ok := p.value(msg); ok {
			return p.text.Get(b, i18n.String(p.name, v))
		}
	}

	return msg
}

// messageTable sind die Sätze, die die Fotobox in [Job.Message] schreibt,
// nach ihrem deutschen Wortlaut: die festen zum Nachschlagen, die mit einem
// Wert als Muster.
type messageTable struct {
	fixed    map[string]i18n.VarStrHnd
	patterns []messagePattern
}

// messagePattern ist ein Satz mit genau einem Wert, {name}. prefix und
// suffix sind der deutsche Wortlaut davor und dahinter.
type messagePattern struct {
	text           i18n.VarStrHnd
	name           string
	prefix, suffix string
}

// value ist der Wert in msg, wenn msg der deutsche Satz des Musters ist.
func (p messagePattern) value(msg string) (string, bool) {
	if len(msg) < len(p.prefix)+len(p.suffix) || !strings.HasPrefix(msg, p.prefix) || !strings.HasSuffix(msg, p.suffix) {
		return "", false
	}

	return msg[len(p.prefix) : len(msg)-len(p.suffix)], true
}

// messages baut die Tabelle beim ersten Gebrauch aus den Texten selbst. So
// steht jeder deutsche Satz nur einmal da, in text.go, und Tabelle und
// gespeicherte Meldung können nicht auseinanderlaufen. Dazu gehören auch die
// Fehler, deren Error() beim Scheitern eines Auftrags in der Meldung landet.
var messages = sync.OnceValue(func() messageTable {
	de := german()
	t := messageTable{fixed: map[string]i18n.VarStrHnd{}}

	for _, h := range []i18n.VarStrHnd{
		jobCanceled, jobInterrupted, jobTooOld, jobNoID, jobVanished, jobShutDown,
		msgPhotoGone, msgShuttingDown, msgQueueFull,
	} {
		t.fixed[h.Get(de)] = h
	}

	for _, p := range []messagePattern{
		{text: jobNotExecuted, name: "reason"},
		{text: jobTimeout, name: "timeout"},
	} {
		// Ein Nullbyte kommt in keinem Satz vor und markiert die Stelle des
		// Werts im deutschen Wortlaut.
		p.prefix, p.suffix, _ = strings.Cut(p.text.Get(de, i18n.String(p.name, "\x00")), "\x00")
		t.patterns = append(t.patterns, p)
	}

	return t
})
