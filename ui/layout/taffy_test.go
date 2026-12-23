package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// ahemFonts measures as Chrome draws the Ahem font: every glyph a square of the font size,
// ascent 0.8 em, descent 0.2 em, and zero-width spaces taking no room.
type ahemFonts struct{}

func (ahemFonts) Metrics(f computed.Font) box.Metrics {
	return box.Metrics{Ascent: 0.8 * f.Size, Descent: 0.2 * f.Size, XHeight: 0.8 * f.Size}
}

func (ahemFonts) Advance(f computed.Font, text string) float32 {
	n := utf8.RuneCountInString(strings.ReplaceAll(text, ahemBreak, ""))
	return float32(n) * f.Size
}

// unsupported are the fixture values ui's style can't say yet: alignment safety,
// self-start/self-end and stretch sizes.
func unsupported(f taffyFixture) string {
	reason := ""
	f.Root.walk(func(n *fixtureNode) {
		for k, v := range n.Style {
			switch {
			case strings.HasPrefix(v, "safe") || strings.HasPrefix(v, "unsafe"):
				reason = "alignment safety"
			case strings.HasPrefix(v, "self-"):
				reason = "self-start/self-end"
			case v == "stretch" && (k == "width" || k == "height" || k == "flex-basis"):
				reason = "stretch sizes"
			case k == "scrollbar-width" && strings.Contains(v, "px") == false && v != "0" && v != "15":
				reason = "scrollbar width " + v
			}
		}
	})
	return reason
}

func TestTaffy(t *testing.T) {
	only := os.Getenv("TAFFY")
	for _, suite := range taffySuites {
		fixtures, err := loadTaffySuite(suite)
		if err != nil {
			t.Fatal(err)
		}
		pass, total := 0, 0
		var failed []string
		for _, f := range fixtures {
			if only != "" && !strings.Contains(f.Name, only) {
				continue
			}
			if unsupported(f) != "" {
				continue
			}
			total++
			if msg := runFixture(f); msg != "" {
				failed = append(failed, f.Name+": "+msg)
				continue
			}
			pass++
		}
		t.Logf("%s: %d/%d pass (%d fixtures)", suite, pass, total, len(fixtures))
		if os.Getenv("TAFFY_VERBOSE") != "" {
			for _, m := range failed {
				t.Log("  " + m)
			}
		}
	}
}

func runFixture(f taffyFixture) (msg string) { //nolint:nonamedreturns // the deferred recover sets msg
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint("panic: ", r)
		}
	}()
	root, nodes, err := fixtureDOM(f.Root, true)
	if err != nil {
		return err.Error()
	}
	avail := spaces{viewportSpace(f.Viewport[0]), viewportSpace(f.Viewport[1])}
	if avail.w.kind != maxContent || avail.h.kind != maxContent {
		root = viewportDiv(root, avail)
		avail = maxContentSpaces
	}
	tr := layoutIn(root, avail, ahemFonts{}, f.Rounding)
	if os.Getenv("TAFFY_DUMP") != "" {
		dumpBoxes(tr.Root, "")
	}
	// Expected positions are offsetLeft/offsetTop: from the nearest positioned ancestor.
	var diffs []string
	var walk func(n *fixtureNode, path string, offsetParent *box.Box, hidden bool)
	walk = func(n *fixtureNode, path string, offsetParent *box.Box, hidden bool) {
		b := tr.Of[nodes[n]]
		if b == nil {
			diffs = append(diffs, path+": no box")
			return
		}
		hidden = hidden || n.Style["display"] == "none"
		got := fixtureBox{X: b.Pos.X, Y: b.Pos.Y, Width: b.Size.X, Height: b.Size.Y}
		if !hidden && offsetParent != nil {
			r, o := b.Rect(), offsetParent.Rect()
			got.X, got.Y = r.X-o.X, r.Y-o.Y
		}
		if !near(got.X, n.Want.X) || !near(got.Y, n.Want.Y) || !near(got.Width,
			n.Want.Width) || !near(got.Height, n.Want.Height) {
			diffs = append(diffs,
				fmt.Sprintf("%s: got %v,%v %vx%v want %v,%v %vx%v", path, got.X, got.Y,
					got.Width, got.Height, n.Want.X, n.Want.Y, n.Want.Width, n.Want.Height))
		}
		next := offsetParent
		if offsetParent == nil || nodes[n] == nil || dom.Data(nodes[n]).Style.Position != computed.Static {
			next = b
		}
		for i, c := range n.Children {
			walk(c, fmt.Sprintf("%s/%d", path, i), next, hidden)
		}
	}
	walk(f.Root, "root", nil, false)
	if len(diffs) > 0 {
		if len(diffs) > 3 {
			diffs = append(diffs[:3], fmt.Sprintf("… %d more", len(diffs)-3))
		}
		return strings.Join(diffs, "; ")
	}
	return ""
}

func near(a, b float32) bool { return a-b < 0.1 && b-a < 0.1 }

func dumpBoxes(b *box.Box, indent string) {
	fmt.Fprintf(os.Stderr, "%s%v %v,%v %vx%v %d\n", indent, b.Kind, b.Pos.X, b.Pos.Y, b.Size.X, b.Size.Y, len(b.Lines))
	for _, c := range b.Children {
		dumpBoxes(c, indent+"  ")
	}
}

// viewportDiv is gentest's .viewport around a test root with a viewport: an absolutely
// positioned flex container aligning its item at the start, sized by the viewport.
func viewportDiv(root *dom.Node, avail spaces) *dom.Node {
	v := dom.NewElement(dom.Div)
	st := computed.Initial()
	st.Display = computed.FlexDisplay
	st.Position = computed.Absolute
	st.AlignItems = computed.AlignStart
	st.JustifyContent = computed.AlignStart
	st.Size = computed.Size[computed.Length]{Width: computed.Length{Kind: computed.MaxContent},
		Height: computed.Length{Kind: computed.MaxContent}}
	if avail.w.definite() {
		st.Size.Width = computed.Px(avail.w.v)
	}
	if avail.h.definite() {
		st.Size.Height = computed.Px(avail.h.v)
	}
	dom.Data(v).Style = st
	v.Append(root)
	return v
}

func viewportSpace(v string) space {
	switch v {
	case "max-content", "":
		return maxContentSpace
	case "min-content":
		return minContentSpace
	}
	f, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 32)
	if err != nil {
		return maxContentSpace
	}
	return def(float32(f))
}

// fixtureDOM builds the fixture's tree as ui nodes with computed styles, under the
// gentest stylesheet: divs are flex, relative and border-box, text is 10px Ahem with a line
// height of 1, and the root is absolutely positioned.
func fixtureDOM(fn *fixtureNode, isRoot bool) (*dom.Node, map[*fixtureNode]*dom.Node, error) {
	nodes := map[*fixtureNode]*dom.Node{}
	var build func(fn *fixtureNode, isRoot bool, container computed.Display) (*dom.Node, error)
	build = func(fn *fixtureNode, isRoot bool, container computed.Display) (*dom.Node, error) {
		e := dom.NewElement(dom.Div)
		st := computed.Initial()
		st.Display = computed.FlexDisplay
		if isRoot {
			st.Position = computed.Absolute
		}
		st.Font = computed.Font{Family: []string{"ahem"}, Size: 10, Weight: 400}
		st.LineHeight = computed.LineHeight{Factor: 1}
		for k, v := range fn.Style {
			if err := applyFixtureStyle(st, k, v); err != nil {
				return nil, fmt.Errorf("%s=%q: %w", k, v, err)
			}
		}
		// As the cascade does: a float applies in a block container's flow, and is a block.
		if container == computed.FlexDisplay || container == computed.GridDisplay || outOfFlow(st.Position) {
			st.Float = computed.FloatNone
		}
		if st.Float != computed.FloatNone && st.Display == computed.Inline {
			st.Display = computed.Block
		}
		dom.Data(e).Style = st
		nodes[fn] = e
		if fn.IsText {
			txt := dom.NewText(fn.Text)
			ts := st
			dom.Data(txt).Style = ts
			e.Append(txt)
		}
		for _, c := range fn.Children {
			ce, err := build(c, false, st.Display)
			if err != nil {
				return nil, err
			}
			e.Append(ce)
		}
		return e, nil
	}
	root, err := build(fn, isRoot, computed.Block)
	return root, nodes, err
}

func parseLength(v string) (computed.Length, error) {
	v = strings.TrimSpace(v)
	switch v {
	case "auto":
		return computed.Length{}, nil
	case "min-content":
		return computed.Length{Kind: computed.MinContent}, nil
	case "max-content":
		return computed.Length{Kind: computed.MaxContent}, nil
	case "fit-content":
		return computed.Length{Kind: computed.FitContent}, nil
	case "content":
		return computed.Length{Kind: computed.MaxContent}, nil
	case "none":
		return computed.Length{Kind: computed.None}, nil
	}
	if inner, ok := strings.CutPrefix(v, "fit-content("); ok {
		l, err := parseLength(strings.TrimSuffix(inner, ")"))
		l.Kind = computed.FitContent
		return l, err
	}
	if s, ok := strings.CutSuffix(v, "fr"); ok {
		f, err := strconv.ParseFloat(s, 32)
		return computed.Length{Kind: computed.Fr, Px: float32(f)}, err
	}
	if s, ok := strings.CutSuffix(v, "%"); ok {
		f, err := strconv.ParseFloat(s, 32)
		l := computed.Percent(float32(f))
		l.IsPercent = true
		return l, err
	}
	f, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 32)
	return computed.Px(float32(f)), err
}

func parseNumber(v string) (float32, error) {
	f, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 32)
	return float32(f), err
}

var aligns = map[string]computed.Align{ //nolint:gochecknoglobals // a read-only test table
	"normal": computed.AlignNormal, "auto": computed.AlignAuto, "stretch": computed.AlignStretch,
	"start": computed.AlignStart, "end": computed.AlignEnd, "flex-start": computed.AlignFlexStart,
	"flex-end": computed.AlignFlexEnd, "center": computed.AlignCenter, "baseline": computed.AlignBaseline,
	"space-between": computed.AlignSpaceBetween, "space-around": computed.AlignSpaceAround,
	"space-evenly": computed.AlignSpaceEvenly, "left": computed.AlignStart, "right": computed.AlignEnd,
}

func parseAlign(v string) (computed.Align, error) {
	a, ok := aligns[v]
	if !ok {
		return 0, fmt.Errorf("unknown alignment")
	}
	return a, nil
}

//nolint:cyclop,gocyclo // one case per fixture attribute
func applyFixtureStyle(st *computed.Computed, k, v string) error {
	var err error
	length := func(dst *computed.Length) {
		*dst, err = parseLength(v)
	}
	number := func(dst *float32) {
		*dst, err = parseNumber(v)
	}
	alignment := func(dst *computed.Align) {
		*dst, err = parseAlign(v)
	}
	overflow := func(dst *computed.Overflow) {
		switch v {
		case "visible":
			*dst = computed.Visible
		case "hidden":
			*dst = computed.Hidden
		case "clip":
			*dst = computed.Clip
		case "scroll":
			*dst = computed.Scroll
		case "auto":
			*dst = computed.OverflowAuto
		default:
			err = fmt.Errorf("unknown overflow")
		}
	}
	switch k {
	case "display":
		switch v {
		case "flex":
			st.Display = computed.FlexDisplay
		case "grid":
			st.Display = computed.GridDisplay
		case "block":
			st.Display = computed.Block
		case "flow-root":
			st.Display, st.FlowRoot = computed.Block, true
		case "none":
			st.Display = computed.DisplayNone
		default:
			err = fmt.Errorf("unknown display")
		}
	case "position":
		switch v {
		case "absolute":
			st.Position = computed.Absolute
		case "relative":
			st.Position = computed.Relative
		case "static":
			st.Position = computed.Static
		case "fixed":
			st.Position = computed.FixedPosition
		case "sticky":
			st.Position = computed.Sticky
		}
	case "float":
		switch v {
		case "left":
			st.Float = computed.FloatLeft
		case "right":
			st.Float = computed.FloatRight
		default:
			err = fmt.Errorf("unknown float")
		}
	case "clear":
		switch v {
		case "left":
			st.Clear = computed.ClearLeft
		case "right":
			st.Clear = computed.ClearRight
		case "both":
			st.Clear = computed.ClearBoth
		default:
			err = fmt.Errorf("unknown clear")
		}
	case "box-sizing":
		if v == "content-box" {
			st.BoxSizing = computed.ContentBox
		}
	case "width":
		length(&st.Size.Width)
	case "height":
		length(&st.Size.Height)
	case "min-width":
		length(&st.MinSize.Width)
	case "min-height":
		length(&st.MinSize.Height)
	case "max-width":
		length(&st.MaxSize.Width)
	case "max-height":
		length(&st.MaxSize.Height)
	case "aspect-ratio":
		number(&st.AspectRatio.W)
		st.AspectRatio.H = 1
	case "top":
		length(&st.Inset.Top)
	case "right":
		length(&st.Inset.Right)
	case "bottom":
		length(&st.Inset.Bottom)
	case "left":
		length(&st.Inset.Left)
	case "margin-top":
		length(&st.Margin.Top)
	case "margin-right":
		length(&st.Margin.Right)
	case "margin-bottom":
		length(&st.Margin.Bottom)
	case "margin-left":
		length(&st.Margin.Left)
	case "padding-top":
		length(&st.Padding.Top)
	case "padding-right":
		length(&st.Padding.Right)
	case "padding-bottom":
		length(&st.Padding.Bottom)
	case "padding-left":
		length(&st.Padding.Left)
	case "border-top":
		number(&st.Border.Top)
	case "border-right":
		number(&st.Border.Right)
	case "border-bottom":
		number(&st.Border.Bottom)
	case "border-left":
		number(&st.Border.Left)
	case "flex-direction":
		switch v {
		case "row":
			st.Direction = computed.Row
		case "row-reverse":
			st.Direction = computed.RowReverse
		case "column":
			st.Direction = computed.Column
		case "column-reverse":
			st.Direction = computed.ColumnReverse
		}
	case "flex-wrap":
		switch v {
		case "wrap":
			st.Wrap = computed.Wrap
		case "wrap-reverse":
			st.Wrap = computed.WrapReverse
		case "nowrap":
			st.Wrap = computed.NoWrap
		}
	case "flex-grow":
		number(&st.Grow)
	case "flex-shrink":
		number(&st.Shrink)
	case "flex-basis":
		length(&st.Basis)
	case "column-gap":
		length(&st.Gap.Width)
	case "row-gap":
		length(&st.Gap.Height)
	case "align-items":
		alignment(&st.AlignItems)
	case "align-self":
		alignment(&st.AlignSelf)
	case "align-content":
		alignment(&st.AlignContent)
	case "justify-content":
		alignment(&st.JustifyContent)
	case "justify-items":
		alignment(&st.JustifyItems)
	case "justify-self":
		alignment(&st.JustifySelf)
	case "overflow-x":
		overflow(&st.Overflow.Width)
	case "overflow-y":
		overflow(&st.Overflow.Height)
	case "scrollbar-width":
		number(&st.ScrollbarWidth)
		st.ScrollbarHeight = st.ScrollbarWidth
	case "grid-template-columns":
		st.Columns, err = parseTrackList(v)
	case "grid-template-rows":
		st.Rows, err = parseTrackList(v)
	case "grid-auto-columns":
		st.AutoColumns, err = parseTracks(v)
	case "grid-auto-rows":
		st.AutoRows, err = parseTracks(v)
	case "grid-auto-flow":
		switch v {
		case "row":
			st.Flow = computed.FlowRow
		case "column":
			st.Flow = computed.FlowColumn
		case "row dense", "dense":
			st.Flow = computed.FlowRowDense
		case "column dense":
			st.Flow = computed.FlowColumnDense
		}
	case "grid-column-start":
		st.Column[0], err = parseGridLine(v)
	case "grid-column-end":
		st.Column[1], err = parseGridLine(v)
	case "grid-row-start":
		st.Row[0], err = parseGridLine(v)
	case "grid-row-end":
		st.Row[1], err = parseGridLine(v)
	default:
		err = fmt.Errorf("unmapped")
	}
	return err
}

func parseGridLine(v string) (computed.GridLine, error) {
	var g computed.GridLine
	span, n := false, 0
	for _, w := range strings.Fields(v) {
		switch {
		case w == "auto":
		case w == "span":
			span = true
		case w[0] == '-' || w[0] >= '0' && w[0] <= '9':
			var err error
			if n, err = strconv.Atoi(w); err != nil {
				return g, err
			}
		default:
			g.Name = w
		}
	}
	if span {
		g.Span = max(n, 1)
	} else {
		g.Line = n
	}
	return g, nil
}

// splitTopLevel splits on spaces outside parentheses and brackets.
func splitTopLevel(v string) []string {
	var out []string
	depth, start := 0, 0
	for i, r := range v {
		switch r {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ' ':
			if depth == 0 {
				if i > start {
					out = append(out, v[start:i])
				}
				start = i + 1
			}
		}
	}
	if start < len(v) {
		out = append(out, v[start:])
	}
	return out
}

func parseTrack(v string) (computed.Track, error) {
	if inner, ok := strings.CutPrefix(v, "minmax("); ok {
		parts := strings.SplitN(strings.TrimSuffix(inner, ")"), ",", 2)
		if len(parts) != 2 {
			return computed.Track{}, fmt.Errorf("bad minmax")
		}
		lo, err := parseLength(parts[0])
		if err != nil {
			return computed.Track{}, err
		}
		hi, err := parseLength(parts[1])
		return computed.Track{Min: lo, Max: hi}, err
	}
	l, err := parseLength(v)
	return computed.Track{Min: l, Max: l}, err
}

func parseTracks(v string) ([]computed.Track, error) {
	var out []computed.Track
	for _, p := range splitTopLevel(v) {
		tr, err := parseTrack(p)
		if err != nil {
			return nil, err
		}
		out = append(out, tr)
	}
	return out, nil
}

func parseTrackList(v string) ([]computed.TrackRepeat, error) {
	if v == "none" {
		return nil, nil
	}
	var out []computed.TrackRepeat
	var before []string
	for _, p := range splitTopLevel(v) {
		if names, ok := lineNamesOf(p); ok {
			before = names
			continue
		}
		if inner, ok := strings.CutPrefix(p, "repeat("); ok {
			inner = strings.TrimSuffix(inner, ")")
			count, rest, _ := strings.Cut(inner, ",")
			r := computed.TrackRepeat{Before: before}
			before = nil
			var names []string
			named := false
			for _, t := range splitTopLevel(strings.TrimSpace(rest)) {
				if n, isNames := lineNamesOf(t); isNames {
					names, named = n, true
					continue
				}
				tr, err := parseTrack(t)
				if err != nil {
					return nil, err
				}
				r.Names = append(r.Names, names)
				r.Tracks = append(r.Tracks, tr)
				names = nil
			}
			if r.Names = append(r.Names, names); !named {
				r.Names = nil
			}
			var err error
			switch strings.TrimSpace(count) {
			case "auto-fill":
				r.Count = computed.AutoFill
			case "auto-fit":
				r.Count = computed.AutoFit
			default:
				r.Count, err = strconv.Atoi(strings.TrimSpace(count))
				if err != nil {
					return nil, err
				}
			}
			out = append(out, r)
			continue
		}
		tr, err := parseTrack(p)
		if err != nil {
			return nil, err
		}
		out = append(out, computed.TrackRepeat{Count: 1, Tracks: []computed.Track{tr}, Before: before})
		before = nil
	}
	if len(out) > 0 {
		out[len(out)-1].After = before
	}
	return out, nil
}

func lineNamesOf(v string) ([]string, bool) {
	inner, ok := strings.CutPrefix(v, "[")
	if !ok {
		return nil, false
	}
	return strings.Fields(strings.TrimSuffix(inner, "]")), true
}
