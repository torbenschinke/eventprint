package relay

import (
	"net/url"

	"github.com/worldiety/i18n"
	"go.wdy.de/nago/application/permission"
)

// Address ist das, was der QR-Code zeigen soll.
type Address struct {
	// URL ist leer, solange kein brauchbarer Code gezeigt werden kann.
	URL string

	State State

	// Problem erklärt einen leeren Code in Worten, auf Deutsch. Die
	// Oberfläche zeigt ihn mit [Address.ProblemIn] in ihrer Sprache.
	Problem string

	// problem ist Problem als Text, der sich in jeder Sprache nachschlagen
	// lässt; ohne ihn gilt Problem, wie es ist.
	problem i18n.StrHnd
}

// ProblemIn ist [Address.Problem] in der Sprache von b.
func (a Address) ProblemIn(b *i18n.Bundle) string {
	if a.problem == 0 {
		return a.Problem
	}

	return a.problem.Get(b)
}

// explain hält fest, warum es keinen Code gibt.
func (a *Address) explain(h i18n.StrHnd) {
	a.problem = h
	a.Problem = h.Get(german())
}

// UploadAddress liefert die Adresse für den QR-Code.
//
// Im Heimbetrieb bekommt sie den Parameter m=inbox. Die Upload-Seite zeigt
// dann keine Layoutwahl, sondern nimmt mehrere Bilder auf einmal an – sie
// landen im Eingang, und gestaltet wird am Gerät.
type UploadAddress func(subject permission.Auditable, inbox bool) (Address, error)

// NewUploadAddress erzeugt den [UploadAddress] Anwendungsfall.
func NewUploadAddress(p *Poller) UploadAddress {
	return func(subject permission.Auditable, inbox bool) (Address, error) {
		if err := subject.Audit(PermUploadAddress); err != nil {
			return Address{}, err
		}

		a := Address{State: p.State()}
		switch a.State {
		case StateOff:
			a.explain(problemOff)
			return a, nil
		case StateMissingToken:
			a.explain(problemMissingToken)
			return a, nil
		case StateConnecting:
			a.explain(problemConnecting)
			if e := p.LastError(); e != "" {
				a.explain(problemUnreachable)
			}

			return a, nil
		}

		a.URL = p.UploadURL()
		if inbox {
			a.URL = withInbox(a.URL)
		}

		return a, nil
	}
}

func withInbox(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}

	q := u.Query()
	q.Set("m", "inbox")
	u.RawQuery = q.Encode()

	return u.String()
}
