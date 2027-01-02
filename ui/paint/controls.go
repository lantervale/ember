package paint

import (
	"slices"
	"strconv"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/textedit"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/box"
)

// The marks a control shows of its state, which CSS can't draw with
// appearance: none: a checkbox's tick, a switch's thumb, a range's track
// and thumb, a bar's fill, a summary's triangle in its
// marker box, a text field's caret and selection, and a modal dialog's
// backdrop. They draw in the element's colour, over its background,
// inside its content box.

//nolint:gochecknoglobals // fixed values every paint reads; Go has no constant colours, tables or shapes
var (
	selectionColor = color.Hex("#3390ff66")
	// darkCanvas is Chrome's Canvas in the dark scheme.
	darkCanvas = color.Hex("#121212")
	// pageSelection is the colour behind text selected outside a field
	// with no ::selection rule: Chrome's on macOS with the blue accent,
	// #b3d7fe over white, measured over black and white.
	pageSelection = color.Hex("#80bcfd99")
	// inactiveSelection is pageSelection while the window is inactive:
	// macOS's unemphasized #dcdcdc, made translucent as Chrome makes it.
	inactiveSelection = color.Hex("#c4c4c499")
	// darkTick is the tick of a checkbox whose accent is light.
	darkTick = color.Hex("#3b3b3b")
	// meterColors are a meter's fill by region, Chrome's green, amber and
	// red.
	meterColors = map[control.Region]color.Color{
		control.Optimum:      color.Hex("#107c10"),
		control.Suboptimal:   color.Hex("#ffb900"),
		control.EvenLessGood: color.Hex("#d83b01"),
	}
)

// progressPeriod is how long an indeterminate progress's segment takes
// across its bar, in seconds.
const progressPeriod = 1.5

// faint is how much of the colour the empty part of a track or bar takes.
const faint = 0.25

func (p *painter) machine(n *dom.Node) any {
	if p.control == nil || n == nil {
		return nil
	}
	return p.control(n)
}

func inputType(n *dom.Node) string {
	if t, ok := n.Attr("type"); ok {
		return t
	}
	return "text"
}

// lostItsArrow reports whether n, of style st, is a select that drops down with its own look and a
// background of the page's in place of the default's, whose picture is the arrow: Chrome draws
// the arrow over it.
func lostItsArrow(n *dom.Node, st *computed.Computed) bool {
	if dom.TagOf(n) != dom.Select || dom.ListBox(n) {
		return false
	}
	if !st.Appearance.Native() || st.Appearance == computed.AppearanceBaseSelect {
		return false
	}

	return !slices.ContainsFunc(st.BackgroundImages, func(img computed.Image) bool {
		return img.Source == computed.SelectArrowSource
	})
}

// selectArrow draws the arrow of the select e, of style st, where its background lost it.
func (p *painter) selectArrow(e entry, st *computed.Computed, alpha float32) {
	if !lostItsArrow(e.b.Node, st) {
		return
	}

	box := geom.Rect{X: e.at.X, Y: e.at.Y, W: e.b.Size.X, H: e.b.Size.Y}
	padding := inside(box, e.b.Border)
	arrow := computed.SelectArrow(st.Dir)

	p.backgroundImage(padding, padding, radii{}, &arrow, st, alpha)
}

// marked reports whether b is a control that draws marks.
func marked(b *box.Box) bool {
	if b.Kind != box.Element || b.Node == nil {
		return false
	}
	does := dom.BehaviourOf(b.Node)
	if does.EditsText() || does == dom.Choice || dom.ShowsItsPicture(b.Node) {
		return true
	}
	if _, replaced := dom.ContentPicture(b.Node); replaced {
		return true
	}
	st := shown(b)
	if dom.DrawnAsCheck(b.Node, st) || dom.DrawnAsRange(b.Node, st) || dom.DrawnAsProgress(b.Node, st) {
		return true
	}
	t := dom.TagOf(b.Node)
	return t == dom.Input || t == dom.Meter ||
		t == dom.Svg || t == dom.Canvas || t == dom.Iframe
}

// modal reports whether b is a dialog shown modal, with a backdrop.
func (p *painter) modal(b *box.Box) bool {
	if b.Kind != box.Element || b.Node == nil || dom.BehaviourOf(b.Node) != dom.OpensModal {
		return false
	}
	d, ok := p.machine(b.Node).(*control.Dialog)
	return ok && d.Open && d.Modal
}

// topLayer reports whether b is in the top layer: a dialog shown modal, a
// popover shown, or one its overlay transition holds there as it leaves.
func (p *painter) topLayer(b *box.Box) bool {
	if p.modal(b) {
		return true
	}
	if b.Kind != box.Element || b.Node == nil {
		return false
	}
	if dom.StateOf(b.Node).Has(dom.PopoverOpen) {
		return true
	}
	st := shown(b)
	return st != nil && st.InTopLayer()
}

func (p *painter) layer(b *box.Box) uint64 {
	if d, ok := p.machine(b.Node).(*control.Dialog); ok && d.Modal {
		return d.Layer
	}
	return dom.Data(b.Node).TopLayer()
}

func content(e entry) geom.Rect {
	c := e.b.ContentRect()
	c.X, c.Y = c.X+e.at.X, c.Y+e.at.Y
	return c
}

// parted reports a control laid out round a ControlPart box.
func parted(b *box.Box) bool {
	for _, k := range b.Children {
		if k.Kind == box.ControlPart {
			return true
		}
	}
	return false
}

// partRect is where e's ControlPart box lies, between its ::before and
// its ::after, else its content box c.
func partRect(e entry, c geom.Rect) geom.Rect {
	for _, k := range e.b.Children {
		if k.Kind == box.ControlPart {
			return geom.Rect{X: e.at.X + k.Pos.X, Y: e.at.Y + k.Pos.Y, W: k.Size.X, H: k.Size.Y}
		}
	}
	return c
}

// rangeControl draws a range in its content box c: its own look, or its
// parts where its sheet gives it one.
func (p *painter) rangeControl(e entry, c geom.Rect, st *computed.Computed, alpha float32) {
	n := e.b.Node
	if st.Appearance.Native() {
		p.rangeMarks(n, c, st, alpha)
		return
	}

	part := partRect(e, c)
	c.X, c.W = part.X, part.W
	p.rangeParts(c, st, dom.StateOf(n), float32(p.rangeAt(n).Fraction()), alpha)
}

func (p *painter) marks(e entry, alpha float32) {
	n, st := e.b.Node, shown(e.b)
	if !st.Visible {
		return
	}
	if p.culled(e, inkOf(e, st)) {
		if dom.BehaviourOf(n) == dom.Choice {
			p.open(e)
		}
		return
	}
	ink := fade(st.Color, alpha)
	c := content(e)
	if dom.ShowsItsPicture(n) {
		p.elementPicture(e, alpha)
		return
	}
	if _, replaced := dom.ContentPicture(n); replaced {
		p.img(e, alpha)
		return
	}
	own := st.Appearance.Native()
	if dom.BehaviourOf(n).EditsText() {
		p.caret(e, caretInk(st, alpha))
		return
	}
	if dom.BehaviourOf(n) == dom.Choice {
		p.selectArrow(e, st, alpha)
		p.open(e)
		return
	}
	if dom.DrawnAsCheck(n, st) {
		if own {
			p.checkbox(n, c, p.accented(e, st, alpha, ink))
		}
		return
	}
	if dom.DrawnAsRange(n, st) {
		p.rangeControl(e, c, st, alpha)
		return
	}
	if dom.DrawnAsProgress(n, st) {
		p.progress(e, c, st, alpha)
		return
	}
	switch dom.TagOf(n) {
	case dom.Input:
		switch inputType(n) {
		case "radio":
			if own {
				p.radio(n, c, p.accented(e, st, alpha, ink))
			}
		default:
			p.caret(e, caretInk(st, alpha))
		}
	case dom.Meter:
		if !own {
			c = partRect(e, c)
		}
		p.meter(n, c, st, alpha)
	case dom.Svg:
		p.elementPicture(e, alpha)
	case dom.Canvas, dom.Iframe:
		p.canvasElement(e, c)
	case dom.TextTag, dom.HTML, dom.Body, dom.Div, dom.Section, dom.Header, dom.Footer, dom.Nav, dom.Main, dom.Aside,
		dom.Unknown,
		dom.Article, dom.P, dom.H1, dom.H2, dom.H3, dom.H4, dom.Span, dom.Strong, dom.Em, dom.Code, dom.Label, dom.Button,
		dom.Option, dom.Textarea, dom.Select,
		dom.Details, dom.Summary, dom.Dialog, dom.Table, dom.Thead, dom.Tbody, dom.Tr, dom.Th, dom.Td,
		dom.Hr,
		dom.Kbd, dom.Samp, dom.Pre, dom.Caption, dom.Tfoot,
		dom.Ul, dom.Ol, dom.Li, dom.Dl, dom.Dt, dom.Dd, dom.H5, dom.H6, dom.Blockquote, dom.Figure, dom.Figcaption,
		dom.Form, dom.Address, dom.Hgroup, dom.Menu, dom.Search, dom.A, dom.B, dom.I, dom.U, dom.S, dom.Small,
		dom.Abbr, dom.Cite, dom.Mark, dom.Time, dom.Var, dom.Del, dom.Ins, dom.Dfn, dom.Bdi, dom.Bdo, dom.DataElement,
		dom.Ruby, dom.Rb, dom.Rt, dom.Rtc, dom.Rp,
		dom.Br,
		dom.Center, dom.Big, dom.Font, dom.Sub, dom.Sup, dom.Q, dom.Fieldset, dom.Legend,
		dom.Col, dom.Colgroup, dom.PictureElement, dom.Source, dom.Optgroup, dom.Progress,
		dom.Img: // only marked controls come here
	}
}

// accented draws a checked checkbox or radio of e whose accent-color is
// set as Chrome does: the checkbox filled with it, the radio's ring in
// it, darker or lighter while hovered or pressed as Chrome shades its
// accent, and returns the ink of its mark, a radio's dot in the accent, a
// checkbox's tick white or dark as the accent contrasts more with each;
// ink where the accent is auto, the control unchecked, or disabled. The
// dash of a checkbox that shows neither is white on any accent but where
// it is ticked.
func (p *painter) accented(e entry, st *computed.Computed, alpha float32, ink color.Color) color.Color {
	n := e.b.Node
	checked, mixed := dom.StateOf(n).Has(dom.Checked), false
	switch m := p.machine(n).(type) {
	case *control.Checkbox:
		checked, mixed = m.Checked, m.Indeterminate
	case *control.Radio:
		checked = m.Checked
	}
	filled := checked || mixed
	if st.AccentAuto || !filled || dom.StateOf(n).Has(dom.Disabled) {
		return ink
	}
	light := computed.LightCheck(st.AccentColor)
	accent := fade(computed.AccentShade(st.AccentColor, dom.StateOf(n).Shade(dom.Hover, dom.Active), light), alpha)
	r := geom.Rect{X: e.at.X, Y: e.at.Y, W: e.b.Size.X, H: e.b.Size.Y}
	if inputType(n) == "radio" {
		p.s.Border(r, min(r.W, r.H)/2, st.Border.Top, accent)
		return accent
	}
	radius, _ := st.Radius.TopLeft.Width.Resolve(r.W)
	p.s.RoundRect(r, radius, accent)
	if light && checked {
		return fade(darkTick, alpha)
	}
	return fade(color.White, alpha)
}

// progress draws a progress in its content box c: its parts where its
// appearance is none, else its track filled to its value in its accent,
// or an indeterminate one's segment sliding across it.
func (p *painter) progress(e entry, c geom.Rect, st *computed.Computed, alpha float32) {
	n := e.b.Node
	f, known := progressOf(p.machine(n), n)
	if !st.Appearance.Native() {
		parts := partsOf(st)
		c = partRect(e, c)
		if !known {
			f = 0
		}
		p.barParts(c, parts.Inner, parts.Bar, parts.Value, f, st.Dir == computed.RTL, false, alpha)
		return
	}
	p.bar(c, f, trackInk(st, alpha), accentInk(st, alpha))
	ink := fade(st.Color, alpha)
	if !known && p.timed && p.record(livePart{kind: liveSlide, e: e, rect: c, ink: ink}, c) {
		p.slide(c, ink)
		p.endGap()
	}
}

// meter draws a meter in its content box c: its parts where its
// appearance is none, else its track filled to its value in its region's
// colour, its styled parts' colours where a sheet gives them.
func (p *painter) meter(n *dom.Node, c geom.Rect, st *computed.Computed, alpha float32) {
	m := meterOf(p.machine(n), n)
	parts := partsOf(st)
	value := parts.Regions[m.Region()]
	if !st.Appearance.Native() {
		p.barParts(c, parts.Inner, parts.Bar, value, float32(m.Fraction()), st.Dir == computed.RTL, true, alpha)
		return
	}
	p.bar(c, float32(m.Fraction()), partInk(parts.Bar, trackInk(st, alpha), alpha),
		partInk(value, fade(meterColors[m.Region()], alpha), alpha))
}

// partsOf is st's control parts, none styled where it has none.
func partsOf(st *computed.Computed) *computed.ControlParts {
	if st.Parts == nil {
		return &computed.ControlParts{}
	}
	return st.Parts
}

// radioGap is the space Chrome leaves between a checked radio's ring and
// its dot.
const radioGap = 1.5

// radio draws a checked radio's dot in its colour, filling the content box
// but radioGap.
func (p *painter) radio(n *dom.Node, c geom.Rect, ink color.Color) {
	checked := dom.StateOf(n).Has(dom.Checked)
	if m, ok := p.machine(n).(*control.Radio); ok {
		checked = m.Checked
	}
	if r := min(c.W, c.H)/2 - radioGap; checked && r > 0 {
		p.s.Circle(c.Center(), r, ink)
	}
}

func (p *painter) checkbox(n *dom.Node, c geom.Rect, ink color.Color) {
	checked, mixed := dom.StateOf(n).Has(dom.Checked), false
	if m, ok := p.machine(n).(*control.Checkbox); ok {
		checked, mixed = m.Checked, m.Indeterminate
	}
	if _, ok := n.Attr("switch"); ok {
		p.switchThumb(c, checked && !mixed, ink)
		return
	}
	at := func(x, y float32) geom.Vec2 { return geom.V2(c.X+x*c.W, c.Y+y*c.H) }
	switch {
	case mixed:
		w, h := c.W*8/11, c.H*2/11
		dash := geom.Rect{X: c.X + (c.W-w)/2, Y: c.Y + (c.H-h)/2, W: w, H: h}
		p.s.RoundRect(dash, h/2, ink)
	case checked:
		w := max(1.5, c.W/8)
		p.s.Line(at(0.2, 0.5), at(0.42, 0.72), w, ink)
		p.s.Line(at(0.42, 0.72), at(0.8, 0.3), w, ink)
	}
}

// switchThumb draws a switch's thumb, inset 2 points in its track, at
// the start while off and the end while on. The track is the element's
// background, from CSS.
func (p *painter) switchThumb(c geom.Rect, on bool, ink color.Color) {
	r := c.H / 2
	x := c.X + r
	if on {
		x = c.X + c.W - r
	}
	p.s.Circle(geom.V2(x, c.Y+r), max(r-2, 1), ink)
}

// ownRange is where a range of its own look and style st draws its marks
// in its content box c at value f: a track 6 thick (or the box's
// thickness) along the middle, filled from its start to the value, and
// a thumb 14 across centred on the value, overhanging the ends as
// Chrome's does; down the box where it runs vertically.
func ownRange(c geom.Rect, st *computed.Computed, f float32) (geom.Rect, geom.Rect, geom.Rect) {
	fl := flowOfRange(st)
	fc := fl.in(c, c)
	h := min(rangeTrack, fc.H)
	cy := fc.Y + fc.H/2
	t := geom.Rect{X: fc.X, Y: cy - h/2, W: fc.W, H: h}
	at := min(max(f, 0), 1)
	filled := t
	filled.W *= at
	if fl.reversed {
		filled.X += t.W - filled.W
		at = 1 - at
	}
	d := min(rangeThumb, fc.H)
	th := geom.Rect{X: fc.X + at*fc.W - d/2, Y: cy - d/2, W: d, H: d}
	return fl.out(c, t), fl.out(c, filled), fl.out(c, th)
}

// rangeMarks draws a range as ember's convention has it (ownRange): the
// track in its background-color, filled in its accent-color, the thumb
// in its accent where one is set, else its color; the fill darker or
// lighter while the range is hovered or pressed, the thumb while it is,
// as Chrome shades its accent.
func (p *painter) rangeMarks(n *dom.Node, c geom.Rect, st *computed.Computed, alpha float32) {
	track, fill, thumb := ownRange(c, st, float32(p.rangeAt(n).Fraction()))
	r := min(track.W, track.H) / 2
	p.s.RoundRect(track, r, trackInk(st, alpha))
	s := dom.StateOf(n)
	if fill.W > 0 && fill.H > 0 {
		p.s.RoundRect(fill, r, shaded(accentInk(st, 1), s.Shade(dom.Hover, dom.Active), alpha))
	}
	p.s.Circle(thumb.Center(), thumb.W/2, shaded(accentInk(st, 1), s.Shade(dom.ThumbHover, dom.ThumbActive), alpha))
}

// rangeAt is n's range: its machine's, else as its attributes set it.
func (p *painter) rangeAt(n *dom.Node) *control.Range {
	if r, ok := p.machine(n).(*control.Range); ok {
		return r
	}
	return rangeOf(n)
}

// rangeTrack and rangeThumb are a range's track height and thumb size.
const (
	rangeTrack = 6
	rangeThumb = 14
)

// bar draws a progress or meter bar: its track, then f of it filled.
func (p *painter) bar(c geom.Rect, f float32, track, fill color.Color) {
	p.s.Rect(c, track)
	if f > 0 {
		v := c
		v.W *= min(f, 1)
		p.s.Rect(v, fill)
	}
}

// tracked reports whether b is a range, a progress or a meter, whose
// background-color is its track, painted with its marks, not behind its
// box.
func tracked(b *box.Box) bool {
	if b.Node == nil || b.Style != nil && !b.Style.Appearance.Native() {
		return false
	}
	return dom.TagOf(b.Node) == dom.Meter || dom.DrawnAsRange(b.Node, b.Style) || dom.DrawnAsProgress(b.Node, b.Style)
}

// trackInk is a track's colour: the background-color, else the ink
// faint.
func trackInk(st *computed.Computed, alpha float32) color.Color {
	if st.Background.A > 0 {
		return fade(st.Background, alpha)
	}
	return fade(fade(st.Color, faint), alpha)
}

// accentInk is accent-color, the element's colour when auto.
func accentInk(st *computed.Computed, alpha float32) color.Color {
	if st.AccentAuto {
		return fade(st.Color, alpha)
	}
	return fade(st.AccentColor, alpha)
}

// markerShown is the style the marker box b draws in: a ::marker a rule styles in its own as
// it stands, else its item's. The one b was laid out in may be older, as a change of
// its colour lays nothing out. A summary's marker is drawn in the summary's.
func markerShown(b *box.Box) *computed.Computed {
	if b.Node != nil && dom.TagOf(b.Node) != dom.Summary {
		if own := dom.MarkerShown(b.Node); own != nil {
			return own
		}
	}

	return shown(b)
}

// probeMarker has the marker take the pointer as its item's, with its own cursor, over
// its box or its Area.
func (p *painter) probeMarker(e entry, st *computed.Computed) {
	r := geom.Rect{X: e.at.X, Y: e.at.Y, W: e.b.Size.X, H: e.b.Size.Y}
	if a := e.b.Area; a.W > 0 {
		r = geom.Rect{X: e.at.X + a.X, Y: e.at.Y + a.Y, W: a.W, H: a.H}
	}
	if st.Visible && !p.culled(e, union(inkOf(e, st), r)) {
		p.probed(e.b, p.snap(r))
	}
}

// marker draws a list item's bullet or number in its box, or a summary's
// disclosure triangle as Chrome paints its
// ::marker: Blink's canonical triangle in a square 0.657em wide whose
// top is 0.670em above the baseline, from the marker's start, pointing
// right while closed and down while open, in the summary's colour.
func (p *painter) marker(e entry, alpha float32) {
	st := markerShown(e.b)
	if p.probing {
		p.probeMarker(e, st)
		return
	}
	if !st.Visible || p.culled(e, inkOf(e, st)) {
		return
	}
	r := geom.Rect{X: e.at.X, Y: e.at.Y, W: e.b.Size.X, H: e.b.Size.Y}
	if e.b.Picture != "" {
		if tex := p.find(computed.Image{Source: e.b.Picture}, st); tex != nil {
			p.drew(e.b.Picture, tex, st, geom.V2(r.W, r.H))
			p.s.Image(p.snap(r), tex, texels(tex), fade(color.White, alpha))
		}
		return
	}
	if e.b.Gradient != nil {
		p.gradient(r, radii{}, e.b.Gradient, alpha)
		return
	}
	ink := fade(st.Color, alpha)
	if ink.A <= 0 {
		return
	}
	disclosure := st.ListStyle == computed.ListDisclosureClosed || st.ListStyle == computed.ListDisclosureOpen
	switch {
	case disclosure:
	case len(e.b.Lines) > 0 && (e.b.Node == nil || dom.TagOf(e.b.Node) != dom.Summary):
		// a list item's number, or its ::marker's content
		for _, f := range e.b.Lines {
			p.shadows(e, st, p.faceOf(st.Font), f, st.TextShadows, st.Color, alpha)
			opts := p.textOptions(p.faceOf(st.Font), st.Font.Size, st.LetterGap(), ink, smoothingOf(st))
			p.fragment(geom.V2(e.at.X+f.Rect.X, e.at.Y+f.Baseline), &f, st, opts)
		}
		return
	case st.ListStyle == computed.ListDisc:
		p.s.Circle(r.Center(), r.W/2, ink)
		return
	case st.ListStyle == computed.ListCircle:
		p.s.Border(r, r.W/2, 1, ink)
		return
	case st.ListStyle == computed.ListSquare:
		p.s.Rect(r, ink)
		return
	default:
		return
	}
	if len(e.b.Lines) == 0 {
		return
	}
	size := markerSize * st.Font.Size
	at := geom.V2(e.at.X, e.at.Y+e.b.Lines[0].Baseline-markerRise*st.Font.Size)
	shape := closedMarker
	if st.ListStyle == computed.ListDisclosureOpen {
		shape = openMarker
	}
	pts := make([]geom.Vec2, len(shape))
	for i, q := range shape {
		pts[i] = at.Add(q.Scale(size))
	}
	p.s.Triangles(pts, []int{0, 1, 2}, ink)
}

// markerSize and markerRise are the marker's square and how far its top
// is above the baseline, in ems, as Chrome draws it.
const (
	markerSize = 0.657
	markerRise = 0.670
)

//nolint:gochecknoglobals // fixed values every paint reads; Go has no constant colours, tables or shapes
var (
	closedMarker = []geom.Vec2{{X: 0, Y: 0}, {X: 0.86, Y: 0.5}, {X: 0, Y: 1}}
	openMarker   = []geom.Vec2{{X: 0, Y: 0.07}, {X: 0.5, Y: 0.93}, {X: 1, Y: 0.07}}
)

// editing is a focused text field's machine, laid out, nil otherwise.
func (p *painter) editing(b *box.Box) *control.Text {
	if !marked(b) || !dom.StateOf(b.Node).Has(dom.Focus) {
		return nil
	}
	var t *control.Text
	switch m := p.machine(b.Node).(type) {
	case *control.Text:
		t = m
	case *control.Number:
		t = &m.Text
	}
	if t == nil || t.Layout == nil {
		return nil
	}
	return t
}

// rowed is a text layout that knows each line's rectangle in its text
// run's space, a textarea's, whose empty lines have no fragment.
type rowed interface{ Row(line int) geom.Rect }

// lineBox is where line i of b's text lies, in the root's space: the
// layout's row or its text run's fragment, else the content box.
func lineBox(e entry, l textedit.Layout, i int) geom.Rect {
	b := e.b
	origin := e.at.Sub(b.Scroll)
	for _, c := range b.Children {
		if c.Kind != box.TextRun {
			continue
		}
		if r, ok := l.(rowed); ok {
			f := r.Row(i)
			return geom.Rect{X: origin.X + c.Pos.X + f.X, Y: origin.Y + c.Pos.Y + f.Y, W: f.W, H: f.H}
		}
		if i < len(c.Lines) {
			// a one-line field's fragments, as bidi ordered them, from the leftmost
			f := c.Lines[i].Rect
			for _, g := range c.Lines {
				f.X = min(f.X, g.Rect.X)
			}
			return geom.Rect{X: origin.X + c.Pos.X + f.X, Y: origin.Y + c.Pos.Y + f.Y, W: f.W, H: f.H}
		}
	}
	r := content(e)
	r.X -= b.Scroll.X
	return r
}

// selection draws a focused text field's selection, behind its text, in
// its ::selection background-color, else the default.
func (p *painter) selection(e entry, alpha float32) {
	t := p.editing(e.b)
	if t == nil {
		return
	}
	if t.Composes() {
		p.composed(e, t, alpha)
	}
	from, to := t.Selection()
	if from == to {
		return
	}
	c := selectionColor
	if st := shown(e.b); st.HasSelection {
		c = st.SelectionColor
	}
	l := t.Layout
	p.s.PushClip(padding(e.b, e.at))
	for line := l.Line(from); line <= l.Line(to); line++ {
		lb := lineBox(e, l, line)
		for _, r := range fieldRanges(l, line, from, to) {
			p.s.Rect(geom.Rect{X: lb.X + r[0], Y: lb.Y, W: r[1] - r[0], H: lb.H}, fade(c, alpha))
		}
	}
	p.s.PopClip()
}

// composed underlines what an input method has not finished in a focused text field as
// Chrome does: a point thick, at the bottom of the letters, a point short of each end.
func (p *painter) composed(e entry, t *control.Text, alpha float32) {
	style := shown(e.b)
	ink := fade(style.Color, alpha)
	descent := p.fonts.Metrics(style.Font).Descent
	l := t.Layout
	from, to := t.Composed()

	p.s.PushClip(padding(e.b, e.at))
	for line := l.Line(from); line <= l.Line(to); line++ {
		row := lineBox(e, l, line)
		bottom := baselineIn(e, row) + descent
		for _, stretch := range fieldRanges(l, line, from, to) {
			p.s.Rect(p.snap(geom.Rect{
				X: row.X + stretch[0] + 1,
				Y: bottom - 1,
				W: stretch[1] - stretch[0] - 2,
				H: 1,
			}), ink)
		}
	}
	p.s.PopClip()
}

// baselineIn is the baseline of e's text on the line row holds, row's bottom without text.
func baselineIn(e entry, row geom.Rect) float32 {
	origin := e.at.Sub(e.b.Scroll)
	for _, c := range e.b.Children {
		for _, f := range c.Lines {
			baseline := origin.Y + c.Pos.Y + f.Baseline
			if c.Kind == box.TextRun && baseline >= row.Y && baseline <= row.Y+row.H {
				return baseline
			}
		}
	}

	return row.Y + row.H
}

// ranged is a text layout that knows the stretches of a line a selection
// is shown in, several where its text runs in both directions.
type ranged interface {
	Ranges(line, from, to int) [][2]float32
}

// fieldRanges are the stretches of line the selection from up to to
// covers, from its left, each wider than nothing.
func fieldRanges(l textedit.Layout, line, from, to int) [][2]float32 {
	if r, ok := l.(ranged); ok {
		return r.Ranges(line, from, to)
	}
	start, end := l.Span(line)
	x0, x1 := l.X(max(from, start)), l.X(min(to, end))
	if x1 <= x0 {
		return nil
	}
	return [][2]float32{{x0, x1}}
}

// lineBreak draws the selection's mark on the line a br holds alone.
func (p *painter) lineBreak(e entry, alpha float32) {
	parts := p.sel.Parts(e.b)
	if len(parts) == 0 || !shown(e.b).Visible {
		return
	}
	back, _ := p.selectionColors(shown(e.b), color.Color{}, alpha)
	for _, s := range parts {
		r := p.snap(geom.Rect{X: e.at.X + s.Rect.X, Y: e.at.Y + s.Rect.Y, W: s.Rect.W, H: s.Rect.H})
		if back.A > 0 && !p.culled(e, r) {
			p.s.Rect(r, back)
		}
	}
}

// fieldParts are the parts of a focused text field's text run e its
// selection covers, in the run's space as its fragments' are.
func (p *painter) fieldParts(e entry) []Selected {
	if e.b.Parent == nil {
		return nil
	}
	t := p.editing(e.b.Parent)
	if t == nil {
		return nil
	}
	from, to := t.Selection()
	if from == to {
		return nil
	}
	l := t.Layout
	var out []Selected
	for line := l.Line(from); line <= l.Line(to); line++ {
		row := geom.Rect{}
		if r, ok := l.(rowed); ok {
			row = r.Row(line)
		} else if line < len(e.b.Lines) {
			row = e.b.Lines[line].Rect
		}
		for k, f := range e.b.Lines {
			if f.Rect.Y < row.Y+row.H && row.Y < f.Rect.Y+f.Rect.H {
				for _, r := range fieldRanges(l, line, from, to) {
					out = append(out, Selected{Line: k, Rect: geom.Rect{X: row.X + r[0], Y: f.Rect.Y, W: r[1] - r[0], H: f.Rect.H}})
				}
				break
			}
		}
	}
	return out
}

// caretInk is caret-color, the text's colour when auto.
func caretInk(st *computed.Computed, alpha float32) color.Color {
	if st.CaretAuto {
		return fade(st.Color, alpha)
	}
	return fade(st.CaretColor, alpha)
}

// caret draws a focused, editable text field's caret, a live part.
func (p *painter) caret(e entry, ink color.Color) {
	t := p.editing(e.b)
	if t == nil || t.Editor.ReadOnly {
		return
	}
	if from, to := t.Selection(); from != to {
		// Chrome shows no caret beside selected characters
		return
	}
	if p.record(livePart{kind: liveCaret, e: e, ink: ink}, intersect(p.caretRect(e, t).Inset(-1), padding(e.b, e.at))) {
		p.drawCaret(e, ink)
		p.endGap()
	}
}

// caretRect is the caret's bar, where the editor's caret is: a point wide, as tall as the
// letters of its line, as Chrome's.
func (p *painter) caretRect(e entry, t *control.Text) geom.Rect {
	i := t.Caret()
	letters := p.lettersIn(e, lineBox(e, t.Layout, t.Layout.Line(i)))

	return p.snap(geom.Rect{
		X: letters.X + t.Layout.X(i),
		Y: letters.Y,
		W: 1,
		H: letters.H,
	})
}

// lettersIn is the room of the letters in row, a line of field e's text; the row itself
// without fonts, as in a hit test.
func (p *painter) lettersIn(e entry, row geom.Rect) geom.Rect {
	if p.fonts == nil {
		return row
	}

	origin := e.at.Sub(e.b.Scroll)
	for _, run := range e.b.Children {
		if run.Kind != box.TextRun {
			continue
		}

		start := origin.Add(run.Pos)
		row.X, row.Y = row.X-start.X, row.Y-start.Y
		letters := run.Letters(row, p.fonts.Metrics(e.b.Style.Font))
		letters.X, letters.Y = letters.X+start.X, letters.Y+start.Y

		return letters
	}

	return row
}

// drawCaret draws the caret in its blink's lit half-second.
func (p *painter) drawCaret(e entry, ink color.Color) {
	t := p.editing(e.b)
	if t == nil || int(p.time*2)%2 != 0 {
		return
	}
	p.s.PushClip(padding(e.b, e.at))
	p.s.Rect(p.caretRect(e, t), ink)
	p.s.PopClip()
}

func attr(n *dom.Node, name string) (float64, bool) {
	s, ok := n.Attr(name)
	if !ok {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

// rangeOf is a range as its attributes set it, at the middle of its
// range without a value, as HTML does.
func rangeOf(n *dom.Node) *control.Range {
	r := control.NewRange()
	if v, ok := attr(n, "min"); ok {
		r.Min = v
	}
	if v, ok := attr(n, "max"); ok {
		r.Max = v
	}
	if v, ok := attr(n, "step"); ok {
		r.Step = v
	}
	v, ok := attr(n, "value")
	if !ok {
		v = r.Min + (r.Max-r.Min)/2
	}
	r.SetValue(v)
	return r
}

// progressOf is how full a progress is, and false when it is
// indeterminate.
func progressOf(m any, n *dom.Node) (float32, bool) {
	if pr, ok := m.(*control.Progress); ok {
		return float32(pr.Fraction()), !pr.Indeterminate
	}
	v, ok := attr(n, "value")
	if !ok {
		return 0, false
	}
	pr := &control.Progress{Value: v}
	pr.Max, _ = attr(n, "max")
	return float32(pr.Fraction()), true
}

// slide draws an indeterminate progress's segment, a third of its bar,
// crossing it every progressPeriod.
func (p *painter) slide(c geom.Rect, ink color.Color) {
	seg := c.W / 3
	phase := p.time/progressPeriod - float32(int(p.time/progressPeriod))
	p.s.PushClip(c)
	p.s.Rect(geom.Rect{X: c.X + phase*(c.W+seg) - seg, Y: c.Y, W: seg, H: c.H}, ink)
	p.s.PopClip()
}

func meterOf(m any, n *dom.Node) *control.Meter {
	if mt, ok := m.(*control.Meter); ok {
		return mt
	}
	v, _ := attr(n, "value")
	mt := control.NewMeter(v)
	if x, ok := attr(n, "min"); ok {
		mt.Min = x
	}
	if x, ok := attr(n, "max"); ok {
		mt.Max = x
	}
	mt.Low, mt.High, mt.Optimum = mt.Min, mt.Max, mt.Min+(mt.Max-mt.Min)/2
	if x, ok := attr(n, "low"); ok {
		mt.Low = x
	}
	if x, ok := attr(n, "high"); ok {
		mt.High = x
	}
	if x, ok := attr(n, "optimum"); ok {
		mt.Optimum = x
	}
	return mt
}

// canvasElement has a canvas element's machine draw in its content box c,
// on a twod.Canvas: c's top-left its origin, c's size its Size, clipped to
// it. Its last drawing is replayed while its version, place, transform
// and scale hold. Live, it is a part drawn apart over a replay. A hit
// test's walk draws none.
func (p *painter) canvasElement(e entry, c geom.Rect) {
	m, ok := p.machine(e.b.Node).(*control.Canvas)
	if !ok || m.Draw == nil || p.probing || c.W <= 0 || c.H <= 0 {
		return
	}
	if p.record(livePart{kind: liveCanvas, e: e, rect: c, timed: m.Live}, c) {
		p.canvasAt(e, m, c)
		p.endGap()
	}
}

// canvasAt draws m, the machine of e, a canvas or an iframe of content box c. What an
// iframe shows is drawn under no clip where it can be (frameCut), and cut after: it moves
// what it drew as it scrolls, and a clip it was drawn under would move with it.
func (p *painter) canvasAt(e entry, m *control.Canvas, c geom.Rect) {
	if dom.TagOf(e.b.Node) != dom.Iframe {
		p.drawCanvas(m, e, p.canvasPlacement(e, c))
		return
	}

	cut, ok := p.frameCut(e, c)
	dom.Data(e.b.Node).SetClipped(!ok)
	if !ok {
		p.drawCanvas(m, e, p.canvasPlacement(e, c))
		return
	}
	p.drawFrame(m, c, cut)
}

// frameCut is what shows of c, the content box of the iframe e, in the surface's pixels: its
// part in every clip round it. False where the page e shows is to be drawn under those clips:
//   - its own corners are round;
//   - one is no rectangle there, turned, rounded or of a shape, or not the painter's own;
//   - they are in a picture;
//   - c is scaled: a scroll is no whole number of pixels there, and text is placed on them;
//   - c reaches past the window: a picture of the page would be cut there (inPicture), and
//     the page can't tell.
func (p *painter) frameCut(e entry, c geom.Rect) (geom.Rect, bool) {
	rounded := !cornersInside(e.b).zero()
	if rounded || p.pictures > 0 || p.floor != nil || dom.Data(rootOf(e.b)).Clipped() {
		return geom.Rect{}, false
	}

	xf := p.s.Transform()
	if !straight(xf) || xf.X != p.base.X || xf.Y != p.base.Y {
		return geom.Rect{}, false
	}
	cut := draw.Bounds(xf, c)
	if !within(cut, draw.Bounds(p.base, p.window)) {
		return geom.Rect{}, false
	}
	for k := p.clip; k != nil; k = k.parent {
		under := p.shifted(k)
		if k.shape != nil || k.radii != (radii{}) || !straight(under) {
			return geom.Rect{}, false
		}
		cut = draw.Intersect(cut, draw.Bounds(under, k.rect))
	}

	return cut, true
}

// rootOf is the root element of the page b is in.
func rootOf(b *box.Box) *dom.Node {
	n := b.Node
	for p := n; p != nil; p = dom.ParentOf(p) {
		n = p
	}

	return n
}

// drawFrame has m draw what an iframe shows over c, its content box, and cuts it to cut.
func (p *painter) drawFrame(m *control.Canvas, c, cut geom.Rect) {
	tc, onto := p.s.(*twod.Canvas)
	if !onto {
		return
	}
	xf, size, clip := tc.Transform(), tc.Size(), p.clip

	p.use(nil)
	mark := tc.Mark()
	tc.SetTransform(xf.Mul(geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: geom.V2(c.X, c.Y)}))
	tc.SetSize(geom.V2(c.W, c.H))
	m.Draw(tc)
	tc.CutSince(mark, cut)

	tc.SetSize(size)
	tc.SetTransform(xf)
	p.use(clip)
}

// canvasPlacement is where the drawing of e, a canvas or an iframe of
// content box c, goes: over c, but where a canvas's object-fit or
// object-view-box place it elsewhere, cut to its place; an iframe fills
// its box whatever they say, as Chrome's.
func (p *painter) canvasPlacement(e entry, c geom.Rect) placement {
	st := shown(e.b)
	placedByStyle := st.ObjectFit != computed.FitFill || st.ObjectViewBox.Kind != computed.ViewBoxNone
	if dom.TagOf(e.b.Node) != dom.Canvas || !placedByStyle {
		return placement{whole: c, clip: c}
	}
	place := p.placed(c, canvasSize(e.b.Node), st)
	if !place.clipped {
		place.clip = c
	}

	return place
}

// canvasSize is the natural size of the canvas n, its width and height
// attributes, 300 by 150 where one isn't a number of 0 or more, as
// layout sizes it.
func canvasSize(n *dom.Node) geom.Vec2 {
	side := func(name string, or float32) float32 {
		s, _ := n.Attr(name)
		v, err := strconv.ParseFloat(s, 32)
		if err != nil || v < 0 {
			return or
		}
		return float32(v)
	}

	return geom.V2(side("width", defaultWidth), side("height", defaultHeight))
}

// drawCanvas has m draw over place.whole, its origin there and its size
// that, clipped to place.clip: the content box but where object-fit or
// object-view-box place the drawing elsewhere, and to the round corners of e, its element.
func (p *painter) drawCanvas(m *control.Canvas, e entry, place placement) {
	tc, onto := p.s.(*twod.Canvas)
	if !onto {
		return
	}
	if p.cutToCorners(e) {
		defer tc.PopClip()
	}
	c := place.whole
	xf, size := tc.Transform(), tc.Size()
	tc.PushClip(place.clip)
	tc.SetTransform(xf.Mul(geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: geom.V2(c.X, c.Y)}))
	k := &m.Kept
	moved := k.Version != m.Version || k.At != c || k.Transform != xf || k.Scale != p.scale
	switch {
	case m.Live:
		tc.SetSize(geom.V2(c.W, c.H))
		m.Draw(tc)
		tc.SetSize(size)
	case !k.Ok || moved || !tc.Replay(&k.Recording):
		tc.SetSize(geom.V2(c.W, c.H))
		mark := tc.Mark()
		m.Draw(tc)
		k.Ok = tc.Keep(mark, &k.Recording)
		k.Version, k.At, k.Transform, k.Scale = m.Version, c, xf, p.scale
		tc.SetSize(size)
	}
	tc.SetTransform(xf)
	tc.PopClip()
}
