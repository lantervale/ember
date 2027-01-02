package ui

import "github.com/lantervale/ember/twod"

// RenderScale draws the Document at f times its window's pixels, from 0
// to 1, and stretches the picture smooth over the window: a page drawn
// at a fraction of its cost, softer. Text, pictures, blurs and the
// Documents in its iframes are rasterized at that fraction; the layout,
// the pointer and automation's bounds stay in the window's points. 1, the
// default, draws it at the window's pixels.
func RenderScale(f float32) DocumentOption { return func(d *Document) { d.SetRenderScale(f) } }

// RenderScale is the Document's render scale, 1 unless set.
func (d *Document) RenderScale() float32 {
	if d.renderScale <= 0 || d.renderScale >= 1 {
		return 1
	}
	return d.renderScale
}

// SetRenderScale changes the Document's render scale, from the next
// frame; f out of (0, 1] is 1.
func (d *Document) SetRenderScale(f float32) {
	if f <= 0 || f > 1 {
		f = 1
	}
	if f != d.RenderScale() {
		d.renderScale = f
		d.replay.repaint = true
		d.why("set repaint by %s", caller())
	}
}

// pixelScale is the share of its window's pixels d is rasterized at: its
// outermost Document's render scale, which paints the frames in it.
func (d *Document) pixelScale() float32 { return d.outermost().RenderScale() }

// scaled runs draw in a picture at d's render scale, shown over the
// window, when d is drawn in a window at a scale under 1.
func (d *Document) scaled(c *twod.Canvas, draw func()) {
	f := d.RenderScale()
	if f >= 1 || d.framed != nil {
		draw()
		return
	}
	before := c.NamePictures("page")
	c.BeginScaledPicture(f)
	c.NamePictures(before)
	draw()
	c.DrawPicture(c.EndPicture(0))
}
