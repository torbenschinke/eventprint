package xgift

import (
	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
)

var squareType = gift.RegisterType("xgift.Square")

// SquareView gibt seinem Kind ein Quadrat, so groß, wie der angebotene Platz
// es erlaubt: so hoch wie angeboten, aber höchstens so breit, dass rechts
// daneben noch Reserve frei bleibt.
//
// Ein Bild mit festem Frame wächst nicht mit seiner Karte; ein QR-Code soll
// aber so groß sein, wie die Karte es hergibt, auf dem 7-Zoll-Panel wie auf
// dem 10-Zoll-Panel. In [HStretch] bekommt Square die volle Höhe der Zeile
// und gibt den Rest der Breite an die Geschwister mit Flex weiter.
type SquareView struct {
	child   gift.View
	reserve float32
	share   float32
	key     string
}

// Square wraps child.
func Square(child gift.View) SquareView { return SquareView{child: child} }

// Reserve hält so viele Punkte der angebotenen Breite für die Geschwister
// frei.
func (v SquareView) Reserve(r float32) SquareView { v.reserve = r; return v }

// MinShare sichert dem Quadrat diesen Anteil der angebotenen Breite, auch
// wenn dann weniger als die Reserve übrig bleibt: In einer schmalen Karte
// rückt der Text zusammen, statt das Quadrat zu schrumpfen.
func (v SquareView) MinShare(f float32) SquareView { v.share = f; return v }

// Key sets the identity among siblings.
func (v SquareView) Key(k string) SquareView { v.key = k; return v }

// ViewType implements gift.View.
func (v SquareView) ViewType() gift.TypeID { return squareType }

// Build implements gift.View.
func (v SquareView) Build(*gift.BuildContext) gift.Element {
	return gift.Element{Key: v.key, Layouter: squareLayout{reserve: v.reserve, share: v.share}, Children: []gift.View{v.child}}
}

type squareLayout struct{ reserve, share float32 }

// Layout nimmt die kleinere der beiden Kanten: die angebotene Höhe und die
// angebotene Breite ohne Reserve, mindestens aber ihr Anteil share. Das Kind liegt oben, eine Zeile mit
// größerer Höhe bekommt darunter Luft.
func (l squareLayout) Layout(ctx *gift.LayoutContext, c geom.Constraints) geom.Size {
	edge := float32(0)
	switch w, h := max(c.Max.W-l.reserve, c.Max.W*l.share), c.Max.H; {
	case isFinite(c.Max.W) && isFinite(h):
		edge = min(w, h)
	case isFinite(c.Max.W):
		edge = w
	case isFinite(h):
		edge = h
	}

	edge = max(edge, 0)
	if ctx.ChildCount() > 0 {
		ctx.Measure(0, geom.Tight(geom.Size{W: edge, H: edge}))
		ctx.Place(0, geom.Point{})
	}

	return c.Constrain(geom.Size{W: edge, H: edge})
}
