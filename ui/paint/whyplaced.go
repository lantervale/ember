package paint

import (
	"fmt"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// WhyNotPlaced says, for a measure alone, why PlacesAll is false of b.
func (l *LiveSet) WhyNotPlaced(b *box.Box) string {
	st := shown(b)
	id, _ := b.Node.Attr("id")
	where := fmt.Sprintf("id=%q at=%v size=%v ink=%v inkcut=%v viewport=%v visible=%t opacity=%v overflow=%v kids=%d text=%d",
		id, At(b, 1), b.Size, b.Ink, b.Ink.W <= 0 || b.Ink.H <= 0, l.viewport, st.Visible, st.Opacity, st.Overflow,
		len(b.Children), len(b.Node.Text()))
	for i := 1; i < len(l.nodes); i++ {
		k := &l.nodes[i]
		if k.part.e.b != b {
			continue
		}
		where += fmt.Sprintf(" | node=%d kind=%v chunk=%t kept=%t moving=%t pictured=%t placeable=%t across=%t down=%t by=%v gaps=%d",
			i, k.part.kind, k.chunk, k.kept, k.moving, k.pictured, k.placeable, k.across, k.down,
			pageScroll(b).Sub(k.scroll), len(k.kids))
		for c := k.part.e.clip; c != nil; c = c.parent {
			where += fmt.Sprintf(" clip(%v", c.rect)
			if c.by != nil && c.by.Node != nil {
				class, _ := c.by.Node.Attr("class")
				where += fmt.Sprintf(" by %s.%s", c.by.Node.TagName(), class)
			}
			where += ")"
		}
	}
	for p := dom.ParentOf(b.Node); p != nil; p = dom.ParentOf(p) {
		if s := dom.Data(p).Style; s != nil && (s.Overflow.Width != 0 || s.Overflow.Height != 0) {
			class, _ := p.Attr("class")
			where += fmt.Sprintf(" under %s.%s(%v)", p.TagName(), class, s.Overflow)
		}
	}

	return where
}
