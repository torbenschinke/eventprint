// Package localerr bildet Fehler, die eine Person auf dem Bildschirm liest,
// in der Sprache des Geräts.
//
// Ein Anwendungsfall weiß nicht, welche Sprache die Oberfläche spricht, und
// soll es auch nicht wissen. Er gibt darum einen Fehler zurück, der seinen
// Text als Ressource von github.com/worldiety/i18n trägt: Error() ist der
// deutsche Satz wie bisher, für Protokolle und Tests, und [Text] schlägt ihn
// in der Sprache nach, die die Oberfläche hat. Ein eingepackter Fehler, etwa
// der eines Werkzeugs, steht nach einem Doppelpunkt dahinter, wie er ist.
package localerr

import (
	"errors"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// Msg meldet den Text eines Fehlers an, auf Deutsch und Englisch, mit
// Platzhaltern wie {name}. Der Schlüssel beginnt mit "eventprint.err.".
func Msg(key, de, en string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("eventprint.err."+key), i18n.Values{language.German: de, language.English: en})
}

// Error ist ein Fehler mit übersetzbarem Text.
type Error struct {
	msg   i18n.VarStrHnd
	attrs []i18n.Attr
	cause error
}

// New ist ein Fehler mit dem Text msg und seinen Werten.
func New(msg i18n.VarStrHnd, attrs ...i18n.Attr) *Error {
	return &Error{msg: msg, attrs: attrs}
}

// Wrap ist ein Fehler mit dem Text msg, hinter dem cause steht.
func Wrap(cause error, msg i18n.VarStrHnd, attrs ...i18n.Attr) *Error {
	return &Error{msg: msg, attrs: attrs, cause: cause}
}

func (e *Error) Error() string { return e.In(german()) }

func (e *Error) Unwrap() error { return e.cause }

// In ist der Fehler in der Sprache von b.
func (e *Error) In(b *i18n.Bundle) string {
	s := e.msg.Get(b, e.attrs...)
	if e.cause != nil {
		s += ": " + Text(e.cause, b)
	}

	return s
}

// Text ist err in der Sprache von b: der erste übersetzbare Fehler in der
// Kette, und was ihn einpackt, steht davor wie es ist. Ein Fehler ohne
// übersetzbaren Text ist err.Error().
func Text(err error, b *i18n.Bundle) string {
	if err == nil {
		return ""
	}

	var e *Error
	if !errors.As(err, &e) {
		return err.Error()
	}

	full, own := err.Error(), e.Error()
	if len(full) > len(own) && full[len(full)-len(own):] == own {
		return full[:len(full)-len(own)] + e.In(b)
	}

	return e.In(b)
}

func german() *i18n.Bundle {
	return i18n.Default.MustMatchBundle(language.German)
}
