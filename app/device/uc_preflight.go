package device

import (
	"context"

	"github.com/worldiety/i18n"
	"go.wdy.de/nago/application/permission"
)

// Level ist die Schwere eines Prüfergebnisses.
type Level int

const (
	LevelOK Level = iota
	LevelWarning
	LevelError
)

// Check ist ein einzelnes Prüfergebnis.
//
// Title und Detail sind deutsch. Die Oberfläche zeigt sie mit
// [Check.TitleIn] und [Check.DetailIn] in ihrer Sprache; ein Prüfergebnis,
// das ohne [NewCheck] entstanden ist, zeigt sie, wie sie sind.
type Check struct {
	Title  string
	Detail string
	Level  Level

	// title und detail sind Title und Detail als Texte, die sich in jeder
	// Sprache nachschlagen lassen, attrs ihre Werte.
	title, detail i18n.VarStrHnd
	attrs         []i18n.Attr

	// detailIn liefert ein Detail, das ein anderer Bereich in Worte fasst
	// und übersetzt, etwa den Zustand des Druckers.
	detailIn func(*i18n.Bundle) string
}

// NewCheck ist ein Prüfergebnis mit übersetzbarem Titel und Detail; attrs
// sind die Werte beider, etwa {n} für eine Anzahl. Ist detail 0, hat das
// Ergebnis kein Detail, oder [Check.WithDetail] und [Check.WithDetailIn]
// reichen es nach.
func NewCheck(level Level, title, detail i18n.VarStrHnd, attrs ...i18n.Attr) Check {
	c := Check{Level: level, title: title, detail: detail, attrs: attrs}
	c.Title, c.Detail = c.TitleIn(german()), c.DetailIn(german())

	return c
}

// WithDetail ist c mit einem Detail, das in jeder Sprache gleich lautet,
// etwa dem Namen einer Warteschlange oder einer Kamera.
func (c Check) WithDetail(detail string) Check {
	c.Detail, c.detail, c.detailIn = detail, 0, nil

	return c
}

// WithDetailIn ist c mit einem Detail, das ein anderer Bereich in Worte
// fasst und übersetzt, etwa dem Zustand des Druckers; in liefert es in der
// Sprache eines Bundles.
func (c Check) WithDetailIn(in func(*i18n.Bundle) string) Check {
	c.detail, c.detailIn = 0, in
	c.Detail = in(german())

	return c
}

// TitleIn ist [Check.Title] in der Sprache von b.
func (c Check) TitleIn(b *i18n.Bundle) string {
	if c.title == 0 {
		return c.Title
	}

	return c.title.Get(b, c.attrs...)
}

// DetailIn ist [Check.Detail] in der Sprache von b.
func (c Check) DetailIn(b *i18n.Bundle) string {
	switch {
	case c.detailIn != nil:
		return c.detailIn(b)
	case c.detail != 0:
		return c.detail.Get(b, c.attrs...)
	default:
		return c.Detail
	}
}

// Report ist das Ergebnis der Vorabprüfung.
type Report struct {
	Checks []Check
}

// Blocking meldet, ob etwas den Kiosk unbrauchbar machen würde.
func (r Report) Blocking() bool {
	for _, c := range r.Checks {
		if c.Level == LevelError {
			return true
		}
	}

	return false
}

// Probe prüft einen Aspekt des Geräts. Die Verdrahtung liefert sie, weil nur
// sie Drucker, Upload-Dienst und Kamera kennt.
type Probe func(ctx context.Context, s Settings) Check

// Preflight prüft vor einer Feier, ob das Gerät bereit ist.
//
// Ein Fehler, der beim Aufbau auffällt, kostet eine Minute. Derselbe Fehler
// mitten auf der Feier kostet den Abend – dann steht die Box mit einem
// Gast davor, und niemand weiß, wo die Einstellungen sind.
type Preflight func(subject permission.Auditable, ctx context.Context) (Report, error)

// NewPreflight erzeugt den [Preflight] Anwendungsfall.
func NewPreflight(store SettingsStore, probes []Probe) Preflight {
	return func(subject permission.Auditable, ctx context.Context) (Report, error) {
		if err := subject.Audit(PermPreflight); err != nil {
			return Report{}, err
		}

		s, err := store.Load()
		if err != nil {
			return Report{}, err
		}

		s = s.Normalized()

		var r Report
		for _, probe := range probes {
			r.Checks = append(r.Checks, probe(ctx, s))
		}

		if s.Pin.Configured() {
			r.Checks = append(r.Checks, NewCheck(LevelOK, checkPinSet, checkPinSetDetail))
		} else {
			r.Checks = append(r.Checks, NewCheck(LevelWarning, checkNoPin, checkNoPinDetail))
		}

		return r, nil
	}
}
