package localerr

import (
	"errors"
	"fmt"
	"testing"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

var msgGone = Msg("test.gone", "das Bild {name} ist weg", "the picture {name} is gone")

func TestAnErrorSpeaksTheLanguageItIsAskedIn(t *testing.T) {
	en := i18n.Default.MustMatchBundle(language.English)
	err := fmt.Errorf("Import: %w", Wrap(errors.New("EIO"), msgGone, i18n.String("name", "a.jpg")))
	if got := err.Error(); got != "Import: das Bild a.jpg ist weg: EIO" {
		t.Errorf("Error() = %q", got)
	}
	if got := Text(err, en); got != "Import: the picture a.jpg is gone: EIO" {
		t.Errorf("Text(en) = %q", got)
	}
	if got := Text(errors.New("plain"), en); got != "plain" {
		t.Errorf("a plain error is %q", got)
	}
	sentinel := New(msgGone, i18n.String("name", "b.jpg"))
	if !errors.Is(fmt.Errorf("x: %w", sentinel), sentinel) {
		t.Error("errors.Is does not find the sentinel")
	}
}
