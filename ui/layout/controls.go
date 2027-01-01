package layout

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

type controlKind uint8

const (
	noControl controlKind = iota
	inputControl
	selectControl
	textareaControl
)

// maxCharFactor is Chrome's max-char width over the average, as it measures the Go faces;
// an input's width is ceil(size × average) + (max - average).
const maxCharFactor = 1.875

// emptyLine holds the line after a textarea's last line break, which Chrome counts as
// one: its caret stands there, and the textarea scrolls to it.
const emptyLine = "\u00a0"

// How thick Chrome draws the bars of a Mac: its classic ones, its overlay ones, and each of them thin.
const (
	classicBar     = 15
	classicThinBar = 11
	overlayBar     = 16
	overlayThinBar = 14
)

// barOf is how thick the system's bars are in a Document as st's, for a box that asks for them as st does.
func barOf(st *computed.Computed) float32 {
	switch {
	case st.ScrollbarNone:
		return 0
	case st.OverlayBars && st.ScrollbarThin:
		return overlayThinBar
	case st.OverlayBars:
		return overlayBar
	case st.ScrollbarThin:
		return classicThinBar
	}

	return classicBar
}

// textareaRoom is what a textarea's content has beside its columns and below its rows: room for the system's
// bars, the vertical one wherever it may scroll and the horizontal one where it always shows, as Chrome leaves,
// less the gutter its own bars take, which is not its content's.
func (n *node) textareaRoom() point {
	room := point{}
	if n.st.Overflow.Height != computed.Hidden && n.st.Overflow.Height != computed.Clip {
		room.x = barOf(n.st)
	}
	if n.st.Overflow.Width == computed.Scroll {
		room.y = barOf(n.st)
	}

	gutter := n.ownGutter()

	return point{
		x: room.x - gutter.x,
		y: room.y - gutter.y,
	}
}

func controlOf(e *dom.Node) controlKind {
	if dom.Data(e).Shadow() == nil || dom.ImageButton(e) {
		return noControl
	}
	switch dom.BehaviourOf(e) { //nolint:exhaustive // the others have no text of their own
	case dom.EditLine:
		return inputControl
	case dom.EditText:
		return textareaControl
	case dom.Choice:
		if dom.ListBox(e) {
			return noControl
		}

		return selectControl
	}
	switch dom.TagOf(e) {
	case dom.Input:
		return inputControl
	// no control
	case dom.TextTag, dom.HTML, dom.Body, dom.Div, dom.Section, dom.Header, dom.Footer, dom.Nav, dom.Main, dom.Aside,
		dom.Unknown,
		dom.Article, dom.P, dom.H1, dom.H2, dom.H3, dom.H4, dom.Span, dom.Strong, dom.Em, dom.Code, dom.Label, dom.Button,
		dom.Option, dom.Textarea, dom.Select,
		dom.Details, dom.Summary, dom.Dialog, dom.Table, dom.Thead, dom.Tbody, dom.Tr, dom.Th, dom.Td,
		dom.Progress, dom.Meter, dom.Img, dom.Svg, dom.Hr, dom.Canvas, dom.Kbd, dom.Samp, dom.Pre, dom.Caption, dom.Tfoot,
		dom.Ul, dom.Ol, dom.Li, dom.Dl, dom.Dt, dom.Dd, dom.H5, dom.H6, dom.Blockquote, dom.Figure, dom.Figcaption,
		dom.Form, dom.Address, dom.Hgroup, dom.Menu, dom.Search, dom.A, dom.B, dom.I, dom.U, dom.S, dom.Small,
		dom.Abbr, dom.Cite, dom.Mark, dom.Time, dom.Var, dom.Del, dom.Ins, dom.Dfn, dom.Bdi, dom.Bdo, dom.DataElement,
		dom.Ruby, dom.Rb, dom.Rt, dom.Rtc, dom.Rp,
		dom.Br,
		dom.Center, dom.Big, dom.Font, dom.Sub, dom.Sup, dom.Q, dom.Fieldset, dom.Legend, dom.Iframe,
		dom.Col, dom.Colgroup, dom.PictureElement, dom.Source, dom.Optgroup:
	}
	return noControl
}

// buildControl gives an input, select or textarea its shadow text as its only inline
// content: on one unwrapped line, except a textarea's, and never a select's options.
func (t *tree) buildControl(n *node, kind controlKind) {
	shadow := dom.Data(n.box.Node).Shadow()
	n.control = kind
	t.buildShadowText(n, shadow, kind)
}

// buildSelectParts lays out a select of appearance base-select that has a ::before or an
// ::after as Chrome's customizable select: its ::before, a box holding its label, its
// ::after, placed by the select's own display; its options stay in its list.
func (t *tree) buildSelectParts(n *node) {
	d := dom.Data(n.box.Node)

	var flow []item
	if d.Before != nil {
		flow = append(flow, t.flat(n, d.Before)...)
	}

	st := computed.Initial()
	st.Display = computed.Block
	label := &node{
		box:    &box.Box{Kind: box.AnonymousBlock, Style: st},
		st:     st,
		parent: n,
		fresh:  true,
	}
	t.buildShadowText(label, d.Shadow(), selectControl)
	flow = append(flow, item{part: label})

	if d.After != nil {
		flow = append(flow, t.flat(n, d.After)...)
	}
	t.buildItems(n, t.lift(n, flow))
}

// baseSelectParted reports a select of appearance base-select with a ::before or an
// ::after, laid out round its label by buildSelectParts.
func baseSelectParted(e *dom.Node, st *computed.Computed) bool {
	if dom.TagOf(e) != dom.Select || st.Appearance != computed.AppearanceBaseSelect {
		return false
	}
	d := dom.Data(e)
	return d.Before != nil || d.After != nil
}

// buildShadowText gives n the text of a control's shadow as its only inline content: on
// one unwrapped line, but text of several lines. Its spaces and breaks show whatever the
// element's white-space, but in a textarea, which collapses them where a page says so.
func (t *tree) buildShadowText(n *node, shadow *dom.Node, kind controlKind) {
	st := styleOf(shadow).Clone()
	switch {
	case kind != textareaControl:
		st.WhiteSpace = computed.Pre
	case dom.TagOf(n.box.Node) != dom.Textarea && !st.WhiteSpace.KeepsSpaces():
		st.WhiteSpace = computed.WhiteSpaceOf(computed.Preserve, st.WhiteSpace.Wraps())
	}
	text := Translated(shadow, t.translate)
	if kind == textareaControl && strings.HasSuffix(text, "\n") {
		text += emptyLine
	}
	b := &box.Box{Kind: box.TextRun, Node: shadow, Style: styleOf(shadow)}
	c := &inlineContent{owner: n, runs: []*textRun{{box: b, parent: n.box, st: st, span: -1, text: text}},
		unit: unitsPerPoint(t.fonts), height: none}
	if n.isField() && dropsLineHeight(n.box.Style) {
		c.field = withNormalLine(n.box.Style)
		if st.LineHeight == n.box.Style.LineHeight {
			st.LineHeight = c.field.LineHeight
		}
	}
	c.cut(t.fonts)
	n.inline = c
}

// isField reports an input whose text a person writes, on one line.
func (n *node) isField() bool {
	return n.control == inputControl && dom.TagOf(n.box.Node) == dom.Input && !isButtonInput(n.box.Node)
}

// dropsLineHeight reports the line-height a field does without, as Chrome's inner editor:
// one no taller than the font's size, which would cut the letters, and one shorter than
// the height the field is given, border and padding included. It drops any under a
// height in percent, and counts the line in whole pixels.
func dropsLineHeight(st *computed.Computed) bool {
	if st.LineHeight.Normal {
		return false
	}

	line := st.LineHeight.Px
	if st.LineHeight.Factor != 0 {
		line = st.LineHeight.Factor * st.Font.Size
	}
	line = float32(math.Trunc(float64(line)))
	if st.Font.Size >= line {
		return true
	}

	height := st.Size.Height
	if st.Mode.Vertical() {
		height = st.Size.Width
	}

	return height.Kind == computed.Fixed && (height.IsPercent || height.Px > line)
}

// withNormalLine is st with a normal line-height.
func withNormalLine(st *computed.Computed) *computed.Computed {
	normal := st.Clone()
	normal.LineHeight = computed.LineHeight{Normal: true}

	return normal
}

// caretWidth is the point a field's caret takes after its text.
const caretWidth = 1

// inputText is how wide an input's text runs as shown (a password's bullets), spaced
// by text-spacing-trim and text-autospace, its caret after it: what it scrolls along,
// as Chrome's inner editor does, though its text never widens it. A placeholder
// scrolls nothing.
func (t *tree) inputText(n *node) float32 {
	d := dom.Data(n.box.Node)
	if d.Placeholder() {
		return 0
	}
	st, text := styleOf(d.Shadow()), Translated(d.Shadow(), t.translate)
	w := t.fonts.Advance(st.Font, text) + caretWidth
	for _, s := range LineSpacing(t.fonts, st, text) {
		w += s.Space
	}
	return w
}

// centresContent reports a button, input, select or cell, which place their content in
// the height of their content box; a checkbox's or a radio's generated content starts at
// its top, as Chrome's.
func centresContent(n *node) bool {
	if n.cell {
		return true
	}
	if n.box.Node == nil {
		return false
	}
	e := n.box.Node
	if dom.TagOf(e) != dom.Input {
		return dom.TagOf(e) == dom.Button || dom.TagOf(e) == dom.Select && !dom.ListBox(e)
	}
	t, _ := e.Attr("type")
	t = strings.ToLower(strings.TrimSpace(t))
	return t != "checkbox" && t != "radio"
}

// contentAlign is where n's content stands in its height: in the middle of a field
// whatever its align-content, as Chrome's, else where its align-content says, else in the
// middle of a button, input or select, and where its vertical-align says in a cell (top,
// middle or bottom; baseline and the rest as top).
func contentAlign(n *node) computed.Align {
	if n.isField() {
		return computed.AlignCenter
	}
	if n.st.AlignContent != computed.AlignNormal || !centresContent(n) {
		return n.st.AlignContent
	}
	if !n.cell {
		return computed.AlignCenter
	}
	switch n.st.VerticalAlign {
	case computed.AlignMiddle:
		return computed.AlignCenter
	case computed.AlignBottom:
		return computed.AlignEnd
	case computed.AlignBaselineText, computed.AlignSub, computed.AlignSuper, computed.AlignTextTop,
		computed.AlignTextBottom,
		computed.AlignTop, computed.AlignLength, computed.AlignBaselineMiddle:
	}
	return computed.AlignStart
}

// onBaseline reports a cell whose first line stands on its row's baseline: one with a
// vertical-align that is not top, middle or bottom, and no align-content.
func onBaseline(n *node) bool {
	return n.cell && n.st.AlignContent == computed.AlignNormal && n.st.VerticalAlign != computed.AlignTop &&
		contentAlign(n) == computed.AlignStart
}

// lower sets how far a cell's content stands below its content box's top, its layouts
// with another forgotten.
func (n *node) lower(by float32) {
	if n.lowered != by {
		n.lowered = by
		n.cache.clear()
	}
}

// textTop is where the owner's first line box starts: the top of its content box, or the
// lines centred in it for a button, input or select, or where a cell's vertical-align
// puts them, unless its align-content says where, as any block's may.
func (t *tree) textTop(n *node, ls []line, top, contentHeight float32) float32 {
	trim, end := t.trims(n.inline, ls)
	share := contentShare(n)
	if share == 0 {
		return top + n.lowered - trim
	}
	h := -trim - end
	for _, l := range ls {
		lh, _ := t.lineBox(n.inline, l)
		h += l.push + lh
	}
	return top + roomAbove(n, contentHeight-h) - trim
}

// roomAbove is what the box leaves above its text of the free height round it: text
// taller than its box starts at the top, unless the align-content is unsafe, but in a
// field, which keeps its line's middle in its own.
func roomAbove(n *node, free float32) float32 {
	if free < 0 && !n.isField() && !n.st.AlignContent.Unsafe() {
		return 0
	}

	return free * contentShare(n)
}

// contentShare is the share of its free height a box leaves above its text: what its
// align-content says, else half for one that centres its content, or what a cell's
// vertical-align says. Text in columns has none: align-content places the columns.
func contentShare(n *node) float32 {
	inColumns := n.st.Multicol() && n.columnar()
	if !centresContent(n) && (inColumns || fromTheTop(n.st.AlignContent.Position())) {
		return 0
	}
	switch contentAlign(n).Position() {
	case computed.AlignStart, computed.AlignFlexStart, computed.AlignBaseline:
		return 0
	case computed.AlignEnd, computed.AlignFlexEnd, computed.AlignLastBaseline:
		return 1
	case computed.AlignNormal, computed.AlignAuto, computed.AlignStretch, computed.AlignCenter, computed.AlignAnchorCenter,
		computed.AlignSpaceBetween,
		computed.AlignSpaceAround, computed.AlignSpaceEvenly:
	}
	return 0.5
}

// fromTheTop reports an align-content that leaves a block's text, one item to it, at the
// top: none, or one that shares out the room between items or stretches them.
func fromTheTop(a computed.Align) bool {
	switch a { //nolint:exhaustive // the others place the text
	case computed.AlignNormal, computed.AlignAuto, computed.AlignStretch, computed.AlignSpaceBetween:
		return true
	}

	return false
}

// compressibleControl reports a form control whose percentage size counts as nothing at its
// narrowest in a flex line, as Chrome sizes CSS Sizing 3's compressible elements there: a
// select, a textarea, a range, and an input but a button, a checkbox or a radio. A picture keeps its
// percentage.
func compressibleControl(n *node) bool {
	e := n.box.Node
	if e == nil {
		return false
	}

	does := dom.BehaviourOf(e)
	if does.EditsText() || does == dom.Choice || n.ranged() {
		return true
	}
	if dom.TagOf(e) != dom.Input {
		return false
	}

	typ, _ := e.Attr("type")
	typ = strings.ToLower(strings.TrimSpace(typ))
	ticked := typ == "checkbox" || typ == "radio"
	return !isButtonInput(e) && !ticked
}

// isButtonInput reports an input that is a button, as wide as what it says.
func isButtonInput(e *dom.Node) bool {
	typ, _ := e.Attr("type")
	return typ == "button" || typ == "submit" || typ == "reset"
}

func intAttr(e *dom.Node, name string, fallback int) int {
	if v, ok := e.Attr(name); ok {
		if i, err := strconv.Atoi(v); err == nil && i > 0 {
			return i
		}
	}
	return fallback
}

// measureControl is a control's content size as Chrome sizes it: its text never widens
// it. An input is size (20) average characters, a textarea cols (20) by rows (2) with
// room for its scrollbars, a select its widest option,
// its placeholder counted while it shows it, as Chrome counts the hidden option that holds it.
func (t *tree) measureControl(n *node, known size) (size, float32, float32) {
	st := n.st
	e := n.box.Node
	lh, base := t.lineHeight(n.inline, n.inline.rootStyle())
	avg := t.fonts.Advance(st.Font, "x")
	rows := 1
	var w, below float32
	switch n.control {
	case inputControl:
		if isButtonInput(e) {
			w = t.fonts.Advance(st.Font, n.inline.runs[0].text)
			break
		}
		w = float32(math.Ceil(float64(avg*float32(intAttr(e, "size", 20))))) + (maxCharFactor-1)*avg
	case textareaControl:
		room := n.textareaRoom()
		columns := math.Ceil(float64(avg * float32(intAttr(e, "cols", 20))))
		w = max(float32(columns)+room.x, 0)
		below = room.y
		rows = intAttr(e, "rows", 2)
	case selectControl:
		for _, o := range dom.Options(e) {
			w = max(w, t.fonts.Advance(st.Font, GroupIndent(o)+o.Text()))
		}
		if dom.Data(e).Placeholder() && len(n.inline.runs) > 0 {
			w = max(w, t.fonts.Advance(st.Font, n.inline.runs[0].text))
		}
		w = float32(math.Ceil(float64(w)))
	case noControl:
	}
	s := size{or(known.w, w), or(known.h, max(float32(rows)*lh+below, 0))}
	return s, base, base + float32(rows-1)*lh
}

// GroupIndent is what Chrome sets before the text of an option in an
// optgroup to measure a select's width and to show it in the list.
func GroupIndent(o *dom.Node) string {
	if p := dom.ParentOf(o); p != nil && dom.TagOf(p) == dom.Optgroup {
		return "    "
	}
	return ""
}

// textareaText is a textarea's text wrapped in its used width, as its scrollable content
// (never less than its content box, which Chrome's inner editor fills), and its gutter: once the text overflows the
// block axis under overflow auto, Chrome
// reserves the scrollbar's room and wraps the text again beside it.
func (t *tree) textareaText(n *node, s size, pb rect, gutter point) (size, point) {
	wrap := func(g point) size {
		box := size{fmax(s.w-pb.horizontal()-g.x, 0), fmax(s.h-pb.vertical()-g.y, 0)}
		m, _, _, _ := t.measure(n.inline, size{none, none}, spaces{w: def(box.w), h: maxContentSpace}, size{box.w, none}, 0)
		return m.mMax(box)
	}
	m := wrap(gutter)
	if n.st.Overflow.Height == computed.OverflowAuto && gutter.x == 0 && m.h > s.h-pb.vertical()-gutter.y {
		gutter.x = n.st.ScrollbarWidth
		m = wrap(gutter)
	}
	return m, gutter
}
