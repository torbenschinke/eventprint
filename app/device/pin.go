package device

import (
	"bytes"
	"crypto/rand"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/worldiety/i18n"
	"golang.org/x/crypto/argon2"

	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// PinLength ist die Länge einer Betreuer-PIN, die vor der Wahl zwischen vier
// und sechs Stellen festgelegt wurde. Ihr Hash trägt keine Stellenzahl.
const PinLength = 6

// PinLengths sind die erlaubten Längen der Betreuer-PIN.
//
// Dieselben wie beim Code des Geräts in den Systemeinstellungen. Wer dort
// eine vierstellige PIN vergibt, versucht sie auch hier; sie mit "6 Ziffern"
// abzulehnen, hinterließ eine Feier, an deren Tastenfeld die vertraute PIN
// nie ankam. Die Sperre nach Fehlversuchen trägt die Last gegen Raten.
var PinLengths = []int{4, 6}

// PinMaxAttempts ist die Zahl der Fehlversuche vor der ersten Sperre.
const PinMaxAttempts = 3

// UnlockTTL ist die Gültigkeit einer Freischaltung.
//
// Die Box steht unbeaufsichtigt. Bleibt die Betreuung freigeschaltet und geht
// weg, hätte der nächste Gast alle Rechte.
const UnlockTTL = 10 * time.Minute

// PinHash ist die PIN in abgeleiteter Form.
type PinHash struct {
	Salt []byte `json:"salt,omitempty"`
	Hash []byte `json:"hash,omitempty"`

	// Digits ist die Stellenzahl der PIN. Das Tastenfeld des Kiosks prüft,
	// sobald so viele Ziffern getippt sind. Null stammt aus einer Fassung,
	// in der jede PIN [PinLength] Stellen hatte.
	Digits int `json:"digits,omitempty"`
}

// Configured meldet, ob eine PIN festgelegt ist.
func (h PinHash) Configured() bool { return len(h.Salt) > 0 && len(h.Hash) > 0 }

// Length ist die Stellenzahl der PIN; siehe [PinHash.Digits].
func (h PinHash) Length() int {
	if h.Digits > 0 {
		return h.Digits
	}

	return PinLength
}

// Matches prüft eine eingegebene PIN.
func (h PinHash) Matches(pin string) bool {
	if !h.Configured() {
		return false
	}

	return bytes.Equal(derive(pin, h.Salt), h.Hash)
}

// HashPin leitet eine neue PIN ab.
func HashPin(pin string) (PinHash, error) {
	if err := ValidPin(pin); err != nil {
		return PinHash{}, err
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return PinHash{}, localerr.Wrap(err, msgPinDerive)
	}

	return PinHash{Salt: salt, Hash: derive(pin, salt), Digits: len(pin)}, nil
}

// derive ist Argon2id mit bescheidenen Parametern: Ein Raspberry Pi soll die
// Eingabe in einem Bruchteil einer Sekunde prüfen, und die Sperre nach
// Fehlversuchen trägt die eigentliche Last gegen Raten.
func derive(pin string, salt []byte) []byte {
	return argon2.IDKey([]byte(pin), salt, 1, 19*1024, 1, 32)
}

// ValidPin prüft die Form einer neuen PIN.
func ValidPin(pin string) error {
	if !slices.Contains(PinLengths, len(pin)) {
		return localerr.New(msgPinLength)
	}

	for _, r := range pin {
		if r < '0' || r > '9' {
			return localerr.New(msgPinDigits)
		}
	}

	if strings.Count(pin, pin[:1]) == len(pin) {
		return localerr.New(msgPinSameDigit)
	}

	return nil
}

// ErrPinWrong meldet eine falsche PIN.
var ErrPinWrong = localerr.New(msgPinWrong)

// ErrNoPin meldet, dass keine PIN festgelegt ist.
var ErrNoPin = localerr.New(msgNoPin)

// PinLockedError meldet die Sperre nach Fehlversuchen.
type PinLockedError struct {
	Retry time.Duration
}

func (e PinLockedError) Error() string { return e.Unwrap().Error() }

// Unwrap liefert den Satz als übersetzbaren Fehler. So findet localerr.Text
// ihn und zeigt ihn in der Sprache des Geräts.
func (e PinLockedError) Unwrap() error {
	return localerr.New(msgPinLocked, i18n.String("retry", e.Retry.Round(time.Second).String()))
}

// Lock verwaltet die Freischaltung der Betreuung und bremst das Raten aus.
//
// Der Zustand liegt nur im Speicher. Ein Neustart sperrt jede Freischaltung
// wieder zu – nach einem Neustart weiß niemand mehr, wer vor dem Bildschirm
// steht.
type Lock struct {
	mu         sync.Mutex
	until      time.Time
	failures   int
	blockedTil time.Time
	now        func() time.Time
}

// NewLock erzeugt eine gesperrte Freischaltung.
func NewLock(now func() time.Time) *Lock {
	if now == nil {
		now = time.Now
	}

	return &Lock{now: now}
}

// Unlocked meldet, ob die Betreuung gerade freigeschaltet ist.
func (l *Lock) Unlocked() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.now().Before(l.until)
}

// Relock beendet eine Freischaltung sofort.
func (l *Lock) Relock() {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.until = time.Time{}
}

func (l *Lock) verify(pin string, hash PinHash) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if now.Before(l.blockedTil) {
		return PinLockedError{Retry: l.blockedTil.Sub(now)}
	}

	if !hash.Configured() {
		return ErrNoPin
	}

	if !hash.Matches(pin) {
		l.failures++
		if l.failures >= PinMaxAttempts {
			// Der Exponent wird vor dem Schieben begrenzt. Danach begrenzt,
			// liefe die Multiplikation nach gut dreißig Fehlversuchen über,
			// die Wartezeit würde negativ – und das Raten wäre unbegrenzt.
			shift := min(l.failures-PinMaxAttempts, 6)
			d := time.Duration(1<<shift) * 15 * time.Second
			l.blockedTil = now.Add(min(d, 15*time.Minute))
		}

		return ErrPinWrong
	}

	l.failures = 0
	l.blockedTil = time.Time{}
	l.until = now.Add(UnlockTTL)

	return nil
}
