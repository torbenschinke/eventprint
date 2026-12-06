package nas

import "github.com/torbenschinke/eventprint/pkg/localerr"

// Die Fehler sind so formuliert, dass die Oberfläche sie zeigen kann: Wer an
// der Box steht, soll wissen, was er ändern muss, nicht welcher NTSTATUS kam.
// Jeder ist ein fester Wert, den errors.Is wiederfindet, und spricht über
// localerr.Text die Sprache des Geräts.
var (
	ErrNotConfigured = localerr.New(msgNotConfigured)
	ErrUnreachable   = localerr.New(msgUnreachable)
	ErrLogin         = localerr.New(msgLogin)
	ErrShare         = localerr.New(msgShare)
	ErrDenied        = localerr.New(msgDenied)
	ErrNoImage       = localerr.New(msgNoImage)
	ErrTooLarge      = localerr.New(msgTooLarge)
)

// failure trägt eine Meldung für Menschen und die Ursache für das Protokoll.
// errors.Is findet beide.
type failure struct {
	msg   error
	cause error
}

func (f failure) Error() string   { return f.msg.Error() }
func (f failure) Unwrap() []error { return []error{f.msg, f.cause} }
