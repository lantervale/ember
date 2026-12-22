package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// remember keeps, once a rendering ends, the last remembered size of
// each element layout listed: its content box, inline then block, unless
// content-visibility skips its contents. An element taken out of the
// Document forgets its own, unless put back before the next rendering.
func (d *Document) remember() {
	if d.tree != nil {
		for _, b := range d.tree.Remembering {
			d.rememberBox(b)
		}
	}
	for n := range d.remembered {
		data := dom.Data(n)
		if !data.Remembers {
			delete(d.remembered, n)
			continue
		}
		if !d.holds(n) {
			n.Forget()
			delete(d.remembered, n)
		}
	}
}

func (d *Document) rememberBox(b *box.Box) {
	st := b.Style
	if st.ContentVisibility == computed.ContentHidden {
		return
	}
	inset := geom.V2(
		b.Border.Horizontal()+b.Padding.Horizontal(),
		b.Border.Vertical()+b.Padding.Vertical(),
	)
	content := b.Size.Sub(inset).Sub(b.Scrollbar)
	content = geom.V2(max(content.X, 0), max(content.Y, 0))
	if st.Mode.Vertical() {
		content = geom.V2(content.Y, content.X)
	}

	data := dom.Data(b.Node)
	data.Remembered = content
	data.Remembers = true
	if d.remembered == nil {
		d.remembered = map[*dom.Node]struct{}{}
	}
	d.remembered[b.Node] = struct{}{}
}
