package css

import (
	"fmt"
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
	_, err := areaWords(v)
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
	_, err := fallbacksOf(v)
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

// areaWordOf is the keyword w of a position-area.
//
//nolint:goconst // the area keywords
func areaWordOf(w string) (areaWord, bool) {
	w = strings.ToLower(w)
	switch w {
	case "center":
		return areaWord{Span: centerTrack, Axis: anyAxis}, true
	case "span-all":
		return areaWord{Span: spanAll, Axis: anyAxis}, true
	case "left":
		return areaWord{Span: startTrack, Axis: xAxis}, true
	case "right":
		return areaWord{Span: endTrack, Axis: xAxis}, true
	case "span-left":
		return areaWord{Span: spanStart, Axis: xAxis}, true
	case "span-right":
		return areaWord{Span: spanEnd, Axis: xAxis}, true
	case "top":
		return areaWord{Span: startTrack, Axis: yAxis}, true
	case "bottom":
		return areaWord{Span: endTrack, Axis: yAxis}, true
	case "span-top":
		return areaWord{Span: spanStart, Axis: yAxis}, true
	case "span-bottom":
		return areaWord{Span: spanEnd, Axis: yAxis}, true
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
		return areaWord{Span: span, Axis: anyAxis, Logical: true}, true
	case "x-", "self-x-":
		return areaWord{Span: span, Axis: xAxis, Logical: true}, true
	case "y-", "self-y-":
		return areaWord{Span: span, Axis: yAxis, Logical: true}, true
	case "inline-", "self-inline-":
		return areaWord{Span: span, Axis: inlineArea, Logical: true}, true
	case "block-", "self-block-":
		return areaWord{Span: span, Axis: blockArea, Logical: true}, true
	}
	return areaWord{}, false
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

//nolint:goconst // the anchor properties' table
func anchorProps() map[string]prop {
	return map[string]prop{
		"anchor-name":            anchorNameProp(),
		"anchor-scope":           anchorScopeProp(),
		"position-anchor":        positionAnchorProp(),
		propPositionArea:         describedPositionArea().lateProp(reads(readPositionArea)),
		"position-try-fallbacks": describedTryFallbacks().lateProp(reads(readTryFallbacks)),
		"position-try-order":     describedTryOrder().lateProp(reads(one(readTryOrder))),
		"position-visibility":    describedPositionVisibility().lateProp(reads(readPositionVisibility)),
	}
}
