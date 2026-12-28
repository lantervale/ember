package paint

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// marks is how many entries each layer that sorts by z-index, then by the document, holds.
type marks struct{ negative, positioned, positive int }

func (l *layers) marks() marks {
	return marks{
		negative:   len(l.negative),
		positioned: len(l.positioned),
		positive:   len(l.positive),
	}
}

// floatAhead is a float collected ahead of the lines round it (box.Box.FloatsAhead), and what
// it brought into the layers: the entries between from and to.
type floatAhead struct {
	float    *dom.Node
	from, to marks
}

// putBack moves what f brought behind the entries after it that the document has before the
// float.
func (l *layers) putBack(f floatAhead) {
	behind(l.negative, f.from.negative, f.to.negative, f.float)
	behind(l.positioned, f.from.positioned, f.to.positioned, f.float)
	behind(l.positive, f.from.positive, f.to.positive, f.float)
}

// behind moves entries[from:to], what float brought, behind those after them that are drawn
// before it.
func behind(entries []entry, from, to int, float *dom.Node) {
	if from == to {
		return
	}

	end := to
	for end < len(entries) && dom.DrawnBefore(entries[end].b.Node, float) {
		end++
	}
	if end == to {
		return
	}

	brought := slices.Clone(entries[from:to])
	copy(entries[from:], entries[to:end])
	copy(entries[end-len(brought):], brought)
}

// floatSwaps reports two children of one box of which one is a float ahead of its lines: the
// document says which is drawn first.
func floatSwaps(x, y *box.Box) bool {
	return x.Parent.FloatsAhead && floats(x) != floats(y)
}

func floats(b *box.Box) bool {
	return b.Kind == box.Element && shown(b).Float != computed.FloatNone
}

// nodeOr is b's node, that of held, which b holds, where b is of no element.
func nodeOr(b, held *box.Box) *dom.Node {
	if b.Node != nil {
		return b.Node
	}

	return held.Node
}
