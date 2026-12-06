package wifi

import (
	"context"
	"strconv"
	"strings"

	"github.com/worldiety/i18n"
	"go.wdy.de/nago/application/permission"

	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// Connect verbindet die Fotobox mit einem Funknetz.
//
// Ein leeres Kennwort ist gültig und bedeutet ein offenes Netz.
type Connect func(subject permission.Auditable, ctx context.Context, ssid, password string) error

// WrongPasswordError meldet ein abgelehntes Kennwort.
//
// Ein Typ und keine Paketvariable: Der Anwendungsfall soll keinen Paketzustand
// lesen, sonst haengt sein Verhalten an einer Initialisierung, die an der
// Aufrufstelle unsichtbar ist. Der Unterschied zum sonstigen Scheitern ist für
// die Bedienung wesentlich – neu eintippen oder näher ans Funknetz.
type WrongPasswordError struct {
	SSID string
}

func (e WrongPasswordError) Error() string { return e.Unwrap().Error() }

// Unwrap liefert den Satz als übersetzbaren Fehler. So findet localerr.Text
// ihn und zeigt ihn in der Sprache des Geräts.
func (e WrongPasswordError) Unwrap() error {
	return localerr.New(msgWrongPassword, i18n.String("ssid", e.SSID))
}

// NewConnect bindet den Verbindungsaufbau an NetworkManager.
//
// nmcli und nicht wpa_supplicant von Hand: Raspberry Pi OS verwaltet das Netz
// seit Bookworm über NetworkManager. Wer daran vorbei konfiguriert, bekommt
// zwei Stellen, die sich widersprechen, und beim nächsten Start gewinnt die
// falsche.
func NewConnect() Connect {
	return func(subject permission.Auditable, ctx context.Context, ssid, password string) error {
		if err := subject.Audit(PermConnect); err != nil {
			return err
		}

		if strings.TrimSpace(ssid) == "" {
			return localerr.New(msgNoSSID)
		}

		args := []string{"device", "wifi", "connect", ssid}
		if password != "" {
			args = append(args, "password", password)
		}

		out, err := runNmcli(ctx, connectTimeout, args...)
		if err == nil {
			return nil
		}

		// NetworkManager meldet ein falsches Kennwort nicht als eigenen Code,
		// sondern im Text. Der Unterschied ist für die Bedienung wesentlich:
		// Kennwort neu eingeben oder näher ans Funknetz.
		if IsWrongPassword(out) {
			return WrongPasswordError{SSID: ssid}
		}

		return localerr.Wrap(err, msgConnectFailed, i18n.String("ssid", strconv.Quote(ssid)))
	}
}

// IsWrongPassword erkennt ein abgelehntes Kennwort in der Ausgabe von nmcli.
func IsWrongPassword(out string) bool {
	low := strings.ToLower(out)

	for _, marker := range []string{
		"secrets were required",
		"invalid password",
		"802.1x supplicant",
	} {
		if strings.Contains(low, marker) {
			return true
		}
	}

	return false
}
