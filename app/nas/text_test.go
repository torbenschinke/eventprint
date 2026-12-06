package nas_test

import (
	"testing"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/app/nas"
)

// TestTitleSpeaksTheDeviceLanguage: Die Freigabe heißt auf einem englischen
// Gerät "photo on diskstation"; Title bleibt deutsch.
func TestTitleSpeaksTheDeviceLanguage(t *testing.T) {
	en := i18n.Default.MustMatchBundle(language.English)

	c := nas.Config{Host: "diskstation", Share: "photo"}
	if c.Title() != "photo auf diskstation" || c.TitleIn(en) != "photo on diskstation" {
		t.Errorf("Titel: %q, %q", c.Title(), c.TitleIn(en))
	}

	if host := (nas.Config{Host: "diskstation"}); host.TitleIn(en) != "diskstation" {
		t.Errorf("ohne Freigabe: %q", host.TitleIn(en))
	}
}
