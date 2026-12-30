package svg

import (
	"image"
	"math"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// A pointer finds more than is painted, and less: a shape of no opacity, but not a marker. So a
// picture is built once more for it, as Chrome's hit testing has it: of each shape the outline it
// takes the pointer on, the clips round it, and the element it came from.

// ElementAt is the element that a pointer finds at a point of the picture, shown w×h CSS pixels
// large: its place among the elements of the file, in the order they start, the root's 0. What a use
// draws is the use's. It is false where there is none but the root.
func (p *Picture) ElementAt(at Point, w, h float64) (int, bool) {
	if p.doc == nil || !(w > 0) || !(h > 0) {
		return 0, false
	}

	shown := p.pointing.Load()
	if shown == nil || shown.w != w || shown.h != h {
		shown = p.pointedAt(w, h)
		p.pointing.Store(shown)
	}

	for i := len(shown.found) - 1; i >= 0; i-- {
		if f := &shown.found[i]; f.holds(at, shown.view) {
			return f.place, true
		}
	}

	return 0, false
}

// pointed is what a pointer can find in a picture shown at one size, the last on top.
type pointed struct {
	w, h  float64
	view  Matrix
	found []found

	// place is of the element being read, and events what pointer-events is there.
	place  int
	events string
}

// found is an outline that takes the pointer, by its fill, its stroke or both, for the element at
// place, where every one of clips shows it.
type found struct {
	place        int
	shape        *Shape
	fill, stroke bool
	clips        []*Clip
	// bounds are the pixels it may touch, where the picture is shown.
	bounds image.Rectangle
}

func (p *Picture) pointedAt(w, h float64) *pointed {
	out := &pointed{w: w, h: h}
	built := &Picture{
		currentColor: p.currentColor,
		nesting:      p.nesting,
		doc:          p.doc,
		viewport:     p.shownAt(w, h).viewport,
		pointed:      out,
	}
	if err := build(p.doc, built); err != nil {
		return &pointed{w: w, h: h}
	}
	out.view = built.viewTransform(w, h, 1)
	reach := drawer{unit: 1}
	for i := range out.found {
		f := &out.found[i]
		f.bounds = reach.shapeBounds(f.shape, out.view.Mul(f.shape.Transform)).Inset(-1)
	}

	return out
}

// pointAt gathers what n and what it holds take the pointer on: walk for a pointer.
func (b *builder) pointAt(n *node, props map[string]string, st style, m Matrix, out *[]Item, useDepth int) error {
	p := b.pointed
	place, events, from := p.place, p.events, len(p.found)
	defer func() { p.place, p.events = place, events }()

	if len(b.using) == 0 {
		p.place = n.place
	}
	if v := strings.TrimSpace(props["pointer-events"]); v != "" && v != "inherit" {
		p.events = v
	}
	if err := b.content(n, props, st, m, out, useDepth); err != nil {
		return err
	}

	return b.clipFound(props, &st, m, from)
}

// clipFound cuts what was found from place from on by the clip-path of props.
func (b *builder) clipFound(props map[string]string, st *style, m Matrix, from int) error {
	p := b.pointed
	value := strings.TrimSpace(props["clip-path"])
	if value == "" || value == none || from == len(p.found) {
		return nil
	}

	var items []Item
	for _, f := range p.found[from:] {
		items = append(items, Item{Shape: f.shape})
	}
	bbox := Box{}
	if inv, ok := m.Inverse(); ok {
		bbox = itemsBox(items, inv)
	}
	if !strings.HasPrefix(value, "url(") {
		p.cut(from, b.shapeClip(value, st, m, items, bbox))
		return nil
	}

	named, cyclic := b.reference(value, "clip-path", "clipPath")
	if cyclic {
		p.found = p.found[:from]
	}
	if named == nil {
		return nil
	}
	clip, err := b.clipPath(named, m, bbox)
	p.cut(from, clip)

	return err
}

// count is how many outlines p has, none for a picture to draw.
func (p *pointed) count() int {
	if p == nil {
		return 0
	}

	return len(p.found)
}

func (p *pointed) cut(from int, clip *Clip) {
	if clip == nil {
		return
	}
	for i := range p.found[from:] {
		f := &p.found[from+i]
		f.clips = append(f.clips, clip)
	}
}

// takes reports whether a shape takes the pointer on its fill and on its stroke, by pointer-events.
func (p *pointed) takes(st *style) (bool, bool) {
	filled := st.fill.kind != paintNone
	stroked := st.stroke.kind != paintNone
	shows := !st.hidden

	switch strings.ToLower(p.events) {
	case none:
		return false, false
	case "visiblefill":
		return shows, false
	case "visiblestroke":
		return false, shows
	case "visible":
		return shows, shows
	case "painted":
		return filled, stroked
	case "fill":
		return true, false
	case "stroke":
		return false, true
	case "all", "bounding-box":
		return true, true
	}

	return shows && filled, shows && stroked
}

func (p *pointed) outline(path Path, st *style, m Matrix, unfilled, nonScaling bool) {
	fill, stroke := p.takes(st)
	fill = fill && !unfilled
	stroke = stroke && st.width > 0
	if !fill && !stroke {
		return
	}

	s := &Shape{
		Path:             path,
		Transform:        m,
		StrokeWidth:      st.width,
		Cap:              st.cap,
		Join:             st.join,
		MiterLimit:       st.miter,
		Dashes:           st.dashes,
		DashOffset:       st.dashOffset,
		NonScalingStroke: nonScaling,
	}
	if st.evenOdd {
		s.FillRule = EvenOdd
	}
	p.found = append(p.found, found{place: p.place, shape: s, fill: fill, stroke: stroke})
}

// room is a rectangle that takes the pointer whole, as an image's does.
func (p *pointed) room(path Path, m Matrix) {
	if strings.EqualFold(p.events, none) {
		return
	}
	p.found = append(p.found, found{place: p.place, shape: &Shape{Path: path, Transform: m}, fill: true})
}

// characters has each of chars take the pointer on its cell: its advance, from the top of its face to
// the bottom.
func (p *pointed) characters(chars []textChar, buf *sfnt.Buffer, m Matrix) {
	for i := range chars {
		c := &chars[i]
		if c.font == nil || c.scale == 0 || c.hidden {
			continue
		}
		fill, stroke := p.takes(c.st)
		if !fill && !stroke {
			continue
		}
		upem := fixed.Int26_6(c.font.UnitsPerEm()) << 6
		face, err := c.font.Metrics(buf, upem, font.HintingNone)
		if err != nil {
			continue
		}

		up, down := float64(face.Ascent)*c.scale, float64(face.Descent)*c.scale
		place := translate(c.at.X, c.at.Y)
		if c.path != nil {
			place = c.along
		}
		p.room(rectPath(0, -up, c.advance, up+down, 0, 0), m.Mul(place))
	}
}

// holds reports whether f takes a pointer at at, in the viewport that view takes user space to.
func (f *found) holds(at Point, view Matrix) bool {
	far := at.X < float64(f.bounds.Min.X) || at.X > float64(f.bounds.Max.X) ||
		at.Y < float64(f.bounds.Min.Y) || at.Y > float64(f.bounds.Max.Y)
	if far {
		return false
	}
	for _, clip := range f.clips {
		if !clip.holds(at, view) {
			return false
		}
	}

	return f.fill && f.shape.fills(at, view) || f.stroke && f.shape.strokes(at, view)
}

func (c *Clip) holds(at Point, view Matrix) bool {
	inside := false
	for _, s := range c.Shapes {
		inside = inside || s.fills(at, view)
	}

	return inside && (c.Clip == nil || c.Clip.holds(at, view))
}

// finer is how much finer than a pixel a curve is followed for a pointer.
const finer = 4

func (s *Shape) fills(at Point, view Matrix) bool {
	m := view.Mul(s.Transform)
	if !s.Path.sound() || !m.finite() {
		return false
	}

	turns := 0
	for _, sub := range flatten(s.Path, m.stretch()*finer, 0) {
		round, edge := winding(sub.pts, m, at)
		if edge {
			return true
		}
		turns += round
	}
	if s.FillRule == EvenOdd {
		return turns%2 != 0
	}

	return turns != 0
}

func (s *Shape) strokes(at Point, view Matrix) bool {
	m := view.Mul(s.Transform)
	if !s.Path.sound() || !m.finite() {
		return false
	}

	scale := m.stretch()
	lines := flatten(s.Path, scale*finer, s.StrokeWidth/2*scale)
	if s.NonScalingStroke {
		for i := range lines {
			moved := make([]Point, len(lines[i].pts))
			for k, p := range lines[i].pts {
				moved[k] = m.Apply(p)
			}
			lines[i].pts = moved
		}
		m, scale = Identity(), 1
	}
	if pattern := s.dashes(); pattern != nil && !math.IsNaN(s.DashOffset) && !math.IsInf(s.DashOffset, 0) {
		lines = dash(s.Path, lines, pattern, s.DashOffset)
	}

	turns := 0
	for _, side := range strokeOutline(lines, s, scale*finer) {
		round, edge := winding(side, m, at)
		if edge {
			return true
		}
		turns += round
	}

	return turns != 0
}

// onEdge is how near a line a point lies on it, in pixels: a float's noise, not a pointer's.
const onEdge = 1e-4

// winding is how many times the closed polygon pts, moved by m, goes round at, and whether at lies on
// its line, which Chrome counts as inside.
func winding(pts []Point, m Matrix, at Point) (int, bool) {
	if len(pts) < 3 {
		return 0, false
	}

	turns := 0
	a := m.Apply(pts[len(pts)-1])
	for _, p := range pts {
		b := m.Apply(p)
		side := (b.X-a.X)*(at.Y-a.Y) - (at.X-a.X)*(b.Y-a.Y)
		long := math.Hypot(b.X-a.X, b.Y-a.Y)
		beside := at.X < math.Min(a.X, b.X)-onEdge || at.X > math.Max(a.X, b.X)+onEdge ||
			at.Y < math.Min(a.Y, b.Y)-onEdge || at.Y > math.Max(a.Y, b.Y)+onEdge
		if !beside && math.Abs(side) <= onEdge*long {
			return 0, true
		}

		switch {
		case a.Y <= at.Y && b.Y > at.Y && side > 0:
			turns++
		case a.Y > at.Y && b.Y <= at.Y && side < 0:
			turns--
		}
		a = b
	}

	return turns, false
}
