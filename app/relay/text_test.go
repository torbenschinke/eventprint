package relay_test

import (
	"testing"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/app/relay"
)

// TestUploadAddressProblemSpeaksTheDeviceLanguage: Der Satz statt des
// QR-Codes bleibt in Problem deutsch und steht auf einem englischen Gerät
// auf Englisch. Eine Adresse ohne Problem bleibt auch übersetzt leer.
func TestUploadAddressProblemSpeaksTheDeviceLanguage(t *testing.T) {
	de := i18n.Default.MustMatchBundle(language.German)
	en := i18n.Default.MustMatchBundle(language.English)

	cases := []struct {
		opts relay.Options
		en   string
	}{
		{relay.Options{}, "No upload service set up."},
		{relay.Options{URL: "https://upload.example"}, "The access token for the upload service is missing."},
		{relay.Options{URL: "https://upload.example", Token: token}, "Connecting to the upload service…"},
	}

	for _, c := range cases {
		p := relay.NewPoller(newSettings(c.opts).load, (&inbox{}).deliver)

		a, err := relay.NewUploadAddress(p)(su, false)
		if err != nil {
			t.Fatal(err)
		}

		if got := a.ProblemIn(en); got != c.en {
			t.Errorf("ProblemIn(en) = %q, erwartet %q", got, c.en)
		}

		if got := a.ProblemIn(de); got != a.Problem {
			t.Errorf("ProblemIn(de) = %q, Problem = %q", got, a.Problem)
		}
	}

	if got := (relay.Address{URL: "https://upload.example/upload"}).ProblemIn(en); got != "" {
		t.Errorf("ProblemIn(en) ohne Problem = %q", got)
	}

	// Eine Adresse, die nicht aus dem Anwendungsfall stammt, zeigt ihr
	// Problem, wie es ist.
	if got := (relay.Address{Problem: "frei"}).ProblemIn(en); got != "frei" {
		t.Errorf("ProblemIn(en) ohne Text = %q", got)
	}
}
