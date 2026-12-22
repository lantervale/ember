package css

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// dashed reports whether c is a dashed ident, an anchor or try name.
func dashed(c Component) bool {
	return c.Kind == Ident && strings.HasPrefix(c.Text, "--") && len(c.Text) > 2
}

// checkDashedList takes none (or all, with all), or dashed idents
// between commas.
func checkDashedList(all bool) check {
	return func(v []Component) error {
		if len(v) == 1 && (isWord(v[0], kwNone) || all && isWord(v[0], "all")) {
			return nil
		}
		for _, part := range splitOn(v, func(c Component) bool { return c.Kind == Comma }) {
			if len(part) != 1 || !dashed(part[0]) {
				return fmt.Errorf("expected none or --names between commas, found %q", join(v))
			}
		}
		return nil
	}
}

func checkPositionAnchor(v []Component) error {
	if len(v) == 1 && (isWord(v[0], "normal", kwNone, "auto") || dashed(v[0])) {
		return nil
	}
	return fmt.Errorf("position-anchor takes normal, none, auto or an --anchor-name, found %q", join(v))
}

func checkPositionArea(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	_, err := positionArea(v, flow{})
	return err
}

func checkTryOrder(v []Component) error {
	if len(v) == 1 && isWord(v[0], tryOrders...) {
		return nil
	}
	return fmt.Errorf("position-try-order takes one of %s, found %q", strings.Join(tryOrders, ", "), join(v))
}

func checkTryFallbacks(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	_, err := tryFallbacks(v, flow{})
	return err
}

func checkPositionVisibility(v []Component) error {
	if len(v) == 1 && isWord(v[0], "always") {
		return nil
	}
	seen := map[string]bool{}
	for _, c := range v {
		w := strings.ToLower(c.Text)
		if c.Kind != Ident || seen[w] || !isWord(c, "anchor-valid", "anchor-visible", "no-overflow") {
			return fmt.Errorf("position-visibility takes always, or anchor-valid, anchor-visible and "+
				"no-overflow, found %q", join(v))
		}
		seen[w] = true
	}
	return nil
}

// expandPositionTry splits position-try into a position-try-order, if it
// starts with one, and the fallbacks after it.
func expandPositionTry(v []Component, out map[string][]Component) error {
	if len(v) > 1 && isWord(v[0], tryOrders...) {
		out["position-try-order"], v = v[:1], v[1:]
	}
	if len(v) == 0 || checkTryFallbacks(v) != nil {
		return fmt.Errorf("position-try takes an order and fallbacks, found %q", join(v))
	}
	out["position-try-fallbacks"] = v
	return nil
}

const propPositionTry = "position-try"

//nolint:gochecknoglobals // position-try-order's keywords
var tryOrders = []string{kwNormal, kwMostWidth, kwMostHeight, "most-block-size", "most-inline-size"}

// areaWord is one keyword of a position-area: the span it gives its axis,
// which axis that is, and whether it counts from the start of that axis in
// the element's writing mode and direction rather than from its left or top.
type areaWord struct {
	span    computed.AreaSpan
	axis    areaAxis
	logical bool
}

type areaAxis uint8

const (
	// anyAxis is center, span-all, and start and end alone: the axis
	// their place in the value gives them.
	anyAxis areaAxis = iota
	xAxis
	yAxis
	inlineArea
	blockArea
)

//nolint:gochecknoglobals // the span each track keyword stands for
var (
	startTrack  = computed.AreaSpan{From: 0, To: 0}
	centerTrack = computed.AreaSpan{From: 1, To: 1}
	endTrack    = computed.AreaSpan{From: 2, To: 2}
	spanStart   = computed.AreaSpan{From: 0, To: 1}
	spanEnd     = computed.AreaSpan{From: 1, To: 2}
	spanAll     = computed.AreaSpan{From: 0, To: 2}
)

func mirror(s computed.AreaSpan) computed.AreaSpan {
	return computed.AreaSpan{From: 2 - s.To, To: 2 - s.From}
}

// areaWordOf is the keyword w of a position-area.
//
//nolint:goconst // the area keywords
func areaWordOf(w string) (areaWord, bool) {
	w = strings.ToLower(w)
	switch w {
	case "center":
		return areaWord{span: centerTrack, axis: anyAxis}, true
	case "span-all":
		return areaWord{span: spanAll, axis: anyAxis}, true
	case "left":
		return areaWord{span: startTrack, axis: xAxis}, true
	case "right":
		return areaWord{span: endTrack, axis: xAxis}, true
	case "span-left":
		return areaWord{span: spanStart, axis: xAxis}, true
	case "span-right":
		return areaWord{span: spanEnd, axis: xAxis}, true
	case "top":
		return areaWord{span: startTrack, axis: yAxis}, true
	case "bottom":
		return areaWord{span: endTrack, axis: yAxis}, true
	case "span-top":
		return areaWord{span: spanStart, axis: yAxis}, true
	case "span-bottom":
		return areaWord{span: spanEnd, axis: yAxis}, true
	}
	span := startTrack
	var rest string
	plain, spans := strings.CutPrefix(w, "span-")
	plain = strings.TrimPrefix(plain, "self-")
	switch {
	case strings.HasSuffix(plain, "start"):
		rest = strings.TrimSuffix(plain, "start")
		if spans {
			span = spanStart
		}
	case strings.HasSuffix(plain, "end"):
		rest, span = strings.TrimSuffix(plain, "end"), endTrack
		if spans {
			span = spanEnd
		}
	default:
		return areaWord{}, false
	}
	switch rest {
	case "":
		return areaWord{span: span, axis: anyAxis, logical: true}, true
	case "x-", "self-x-":
		return areaWord{span: span, axis: xAxis, logical: true}, true
	case "y-", "self-y-":
		return areaWord{span: span, axis: yAxis, logical: true}, true
	case "inline-", "self-inline-":
		return areaWord{span: span, axis: inlineArea, logical: true}, true
	case "block-", "self-block-":
		return areaWord{span: span, axis: blockArea, logical: true}, true
	}
	return areaWord{}, false
}

// onPage is w with its inline or block axis the physical one f gives it.
func (w areaWord) onPage(f flow) areaWord {
	switch {
	case w.axis == inlineArea && !f.mode.Vertical(), w.axis == blockArea && f.mode.Vertical():
		w.axis = xAxis
	case w.axis == inlineArea, w.axis == blockArea:
		w.axis = yAxis
	}
	return w
}

// placed is the span w gives physical axis a, counted from a's start in f
// when w is logical: the right under rtl or in vertical-rl, the bottom in
// sideways-lr or under rtl in vertical lines.
func (w areaWord) placed(a areaAxis, f flow) computed.AreaSpan {
	if !w.logical {
		return w.span
	}
	reversed := f.rtl
	switch {
	case a == xAxis && f.mode.Vertical():
		reversed = f.mode.BlockFromRight()
	case a == yAxis && !f.mode.Vertical():
		reversed = false
	case a == yAxis:
		reversed = f.rtl != f.mode.Upward()
	}
	if reversed {
		return mirror(w.span)
	}
	return w.span
}

// positionArea reads a position-area of one or two keywords for an element
// of flow f: one of an axis alone spans the whole other axis, one of either
// axis stands for both, and two of either axis are the block axis's then the
// inline axis's.
func positionArea(v []Component, f flow) (computed.PositionArea, error) {
	words, _, err := areaKeywords(v)
	if err != nil {
		return computed.PositionArea{}, err
	}
	var ws []areaWord
	for _, word := range words {
		w, _ := areaWordOf(word)
		ws = append(ws, w.onPage(f))
	}
	inlineX := !f.mode.Vertical()
	a := computed.PositionArea{Set: true}
	set := func(axis areaAxis, w areaWord) {
		if axis == xAxis {
			a.X = w.placed(xAxis, f)
		} else {
			a.Y = w.placed(yAxis, f)
		}
	}
	other := func(axis areaAxis) areaAxis {
		if axis == xAxis {
			return yAxis
		}
		return xAxis
	}
	block, inline := yAxis, xAxis
	if !inlineX {
		block, inline = xAxis, yAxis
	}
	if len(ws) == 1 {
		w := ws[0]
		if w.axis == anyAxis {
			set(xAxis, w)
			set(yAxis, w)
			return a, nil
		}
		set(w.axis, w)
		set(other(w.axis), areaWord{span: spanAll})
		return a, nil
	}
	first, second := ws[0], ws[1]
	switch {
	case first.axis == anyAxis && second.axis == anyAxis:
		set(block, first)
		set(inline, second)
	case first.axis == anyAxis:
		set(second.axis, second)
		set(other(second.axis), first)
	case second.axis == anyAxis:
		set(first.axis, first)
		set(other(first.axis), second)
	default:
		set(first.axis, first)
		set(second.axis, second)
	}
	return a, nil
}

// tryFallbacks reads position-try-fallbacks: between commas, an
// @position-try name and flips in any order, or a position-area.
func tryFallbacks(v []Component, f flow) ([]computed.PositionTry, error) {
	var out []computed.PositionTry
	for _, part := range splitOn(v, func(c Component) bool { return c.Kind == Comma }) {
		if len(part) == 0 {
			return nil, fmt.Errorf("position-try-fallbacks has an empty fallback")
		}
		var t computed.PositionTry
		tactics := true
		for _, c := range part {
			f, flip := tryFlips[strings.ToLower(c.Text)]
			switch {
			case c.Kind == Ident && flip && !slices.Contains(t.Flips, f):
				t.Flips = append(t.Flips, f)
			case dashed(c) && t.Name == "":
				t.Name = c.Text
			default:
				tactics = false
			}
		}
		if !tactics {
			a, err := positionArea(part, f)
			if err != nil {
				return nil, fmt.Errorf("position-try-fallbacks: %q is no fallback", join(part))
			}
			t = computed.PositionTry{Area: a}
		}
		out = append(out, t)
	}
	return out, nil
}

//nolint:gochecknoglobals // the try tactics
var tryFlips = map[string]computed.Flip{
	"flip-block": computed.FlipBlock, "flip-inline": computed.FlipInline, "flip-start": computed.FlipStart,
	"flip-x": computed.FlipInline, "flip-y": computed.FlipBlock,
}

func dashedNames(v []Component) []string {
	var names []string
	for _, c := range v {
		if dashed(c) {
			names = append(names, c.Text)
		}
	}
	return names
}

func anchorProp(set func(x *ctx, v []Component), copyOf func(dst, src *computed.Anchoring)) prop {
	return prop{
		set:     set,
		inherit: func(dst, src *computed.Computed) { copyOf(&dst.Anchoring, &src.Anchoring) },
		anim:    anim{kind: discrete},
	}
}

//nolint:goconst // the anchor properties' table
func anchorProps() map[string]prop {
	return map[string]prop{
		"anchor-name": anchorProp(func(x *ctx, v []Component) { x.c.Anchoring.Names = dashedNames(v) },
			func(dst, src *computed.Anchoring) { dst.Names = src.Names }),
		"anchor-scope": anchorProp(func(x *ctx, v []Component) {
			a := &x.c.Anchoring
			a.Scope, a.ScopeNames = computed.ScopeNone, nil
			switch {
			case isWord(v[0], "all"):
				a.Scope = computed.ScopeAll
			case !isWord(v[0], kwNone):
				a.Scope, a.ScopeNames = computed.ScopeNames, dashedNames(v)
			}
		}, func(dst, src *computed.Anchoring) { dst.Scope, dst.ScopeNames = src.Scope, src.ScopeNames }),
		"position-anchor": anchorProp(func(x *ctx, v []Component) {
			a := &x.c.Anchoring
			a.Anchor, a.AnchorName = computed.AnchorNormal, ""
			switch {
			case isWord(v[0], kwNone):
				a.Anchor = computed.AnchorNone
			case isWord(v[0], "auto"):
				a.Anchor = computed.AnchorAuto
			case dashed(v[0]):
				a.Anchor, a.AnchorName = computed.AnchorNamed, v[0].Text
			}
		}, func(dst, src *computed.Anchoring) { dst.Anchor, dst.AnchorName = src.Anchor, src.AnchorName }),
		propPositionArea: anchorProp(func(x *ctx, v []Component) {
			x.c.Anchoring.Area = computed.PositionArea{}
			if !isWord(v[0], kwNone) {
				x.c.Anchoring.Area, _ = positionArea(v, x.flow)
			}
		}, func(dst, src *computed.Anchoring) { dst.Area = src.Area }),
		"position-try-fallbacks": anchorProp(func(x *ctx, v []Component) {
			x.c.Anchoring.Fallbacks = nil
			if !isWord(v[0], kwNone) {
				x.c.Anchoring.Fallbacks, _ = tryFallbacks(v, x.flow)
			}
		}, func(dst, src *computed.Anchoring) { dst.Fallbacks = src.Fallbacks }),
		"position-try-order": anchorProp(func(x *ctx, v []Component) {
			switch strings.ToLower(v[0].Text) {
			case kwMostWidth, "most-inline-size":
				x.c.Anchoring.Order = computed.TryMostWidth
			case kwMostHeight, "most-block-size":
				x.c.Anchoring.Order = computed.TryMostHeight
			default:
				x.c.Anchoring.Order = computed.TryNormal
			}
		}, func(dst, src *computed.Anchoring) { dst.Order = src.Order }),
		"position-visibility": anchorProp(func(x *ctx, v []Component) {
			x.c.Anchoring.Visibility = computed.VisibleAlways
			for _, c := range v {
				switch {
				case isWord(c, "anchor-valid"):
					x.c.Anchoring.Visibility |= computed.AnchorValid
				case isWord(c, "anchor-visible"):
					x.c.Anchoring.Visibility |= computed.AnchorsVisible
				case isWord(c, "no-overflow"):
					x.c.Anchoring.Visibility |= computed.NoOverflow
				}
			}
		}, func(dst, src *computed.Anchoring) { dst.Visibility = src.Visibility }),
	}
}
