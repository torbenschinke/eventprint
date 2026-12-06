package cfgdevice

import (
	"context"
	"fmt"
	"testing"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/app/device"
	"github.com/torbenschinke/eventprint/app/relay"
)

// TestPaperProbeSpeaksTheDeviceLanguage: Die Prüfung des Papiers nennt den
// Vorrat als Wert. Deutsch steht sie da wie früher, auf einem englischen
// Gerät auf Englisch, auch mit einem einzigen Blatt.
func TestPaperProbeSpeaksTheDeviceLanguage(t *testing.T) {
	en := i18n.Default.MustMatchBundle(language.English)
	paper := probes(nil, nil, nil)[1]

	cases := []struct {
		left      int
		de, en    string
		enDetail  string
		wantLevel device.Level
	}{
		{0, "Papier leer", "Out of Paper", "Load a new pack and update the count in Settings", device.LevelError},
		{1, fmt.Sprintf("Nur noch %d Blatt", 1), "Only 1 Sheet Left", "Have a spare pack ready", device.LevelWarning},
		{3, fmt.Sprintf("Nur noch %d Blatt", 3), "Only 3 Sheets Left", "Have a spare pack ready", device.LevelWarning},
		{37, fmt.Sprintf("%d Blatt Papier", 37), "37 Sheets of Paper", "Enough for about as many prints", device.LevelOK},
	}

	for _, c := range cases {
		check := paper(context.Background(), device.Settings{PaperLeft: c.left})

		if check.Title != c.de || check.Level != c.wantLevel {
			t.Errorf("%d Blatt: %q (%d)", c.left, check.Title, check.Level)
		}

		if got := check.TitleIn(en); got != c.en {
			t.Errorf("%d Blatt: TitleIn(en) = %q, erwartet %q", c.left, got, c.en)
		}

		if got := check.DetailIn(en); got != c.enDetail {
			t.Errorf("%d Blatt: DetailIn(en) = %q, erwartet %q", c.left, got, c.enDetail)
		}
	}
}

// TestUploadProbeSpeaksTheDeviceLanguage: Ohne Upload-Dienst warnt die
// Prüfung, auf Deutsch wie bisher und auf einem englischen Gerät auf
// Englisch.
func TestUploadProbeSpeaksTheDeviceLanguage(t *testing.T) {
	en := i18n.Default.MustMatchBundle(language.English)

	poller := relay.NewPoller(func() relay.Options { return relay.Options{} }, func(context.Context, relay.Job, []byte) error { return nil })
	check := probes(nil, poller, nil)[2](context.Background(), device.Settings{})

	if check.Title != "Kein Handy-Upload" || check.Detail != "Gäste können nur über die Kamera drucken" {
		t.Errorf("deutsch: %q / %q", check.Title, check.Detail)
	}

	if got := check.TitleIn(en) + " / " + check.DetailIn(en); got != "No Phone Upload / Guests can only print from the camera" {
		t.Errorf("englisch: %q", got)
	}
}
