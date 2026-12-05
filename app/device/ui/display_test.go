package uidevice

import (
	"testing"

	"github.com/worldiety/gift/geom"
)

// Die Größenklasse folgt aus der Fläche in Punkten, die der Kiosk von gift
// nach der Pixeldichte des Panels bemisst.
func TestTheSizeClassFollowsTheAreaInPoints(t *testing.T) {
	for _, c := range []struct {
		name    string
		v       geom.Size
		compact bool
	}{
		{"Pi 7 Zoll, erste Generation, 800 x 480 bei 1", geom.Sz(800, 480), true},
		{"Touch Display 2, 7 Zoll, 1280 x 720 bei 1,5", geom.Sz(853, 480), true},
		{"10 Zoll 1280 x 800 bei 1,25", geom.Sz(1024, 640), false},
		{"10 Zoll 1920 x 1200 bei 1,75", geom.Sz(1097, 686), false},
		{"10 Zoll 1920 x 1200 bei 2,25, größer", geom.Sz(853, 533), true},
		{"Fenster am Schreibtisch", geom.Sz(1280, 720), false},
		{"noch nicht bemessen", geom.Size{}, false},
	} {
		if got := isCompact(c.v); got != c.compact {
			t.Errorf("%s: compact %v, want %v", c.name, got, c.compact)
		}
	}
}
