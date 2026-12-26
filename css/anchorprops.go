package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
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

//nolint:gochecknoglobals // position-try-order's keywords
var tryOrders = []string{kwNormal, kwMostWidth, kwMostHeight, "most-block-size", "most-inline-size"}

// areaWordOf is the keyword w of a position-area.
//
//nolint:goconst // the area keywords
func areaWordOf(w string) (values.AreaWord, bool) {
	w = strings.ToLower(w)
	switch w {
	case "center":
		return values.AreaWord{Span: computed.CenterTrack, Axis: values.AreaAnyAxis}, true
	case "span-all":
		return values.AreaWord{Span: computed.SpanAll, Axis: values.AreaAnyAxis}, true
	case "left":
		return values.AreaWord{Span: computed.StartTrack, Axis: values.AreaXAxis}, true
	case "right":
		return values.AreaWord{Span: computed.EndTrack, Axis: values.AreaXAxis}, true
	case "span-left":
		return values.AreaWord{Span: computed.SpanStart, Axis: values.AreaXAxis}, true
	case "span-right":
		return values.AreaWord{Span: computed.SpanEnd, Axis: values.AreaXAxis}, true
	case "top":
		return values.AreaWord{Span: computed.StartTrack, Axis: values.AreaYAxis}, true
	case "bottom":
		return values.AreaWord{Span: computed.EndTrack, Axis: values.AreaYAxis}, true
	case "span-top":
		return values.AreaWord{Span: computed.SpanStart, Axis: values.AreaYAxis}, true
	case "span-bottom":
		return values.AreaWord{Span: computed.SpanEnd, Axis: values.AreaYAxis}, true
	}
	span := computed.StartTrack
	var rest string
	plain, spans := strings.CutPrefix(w, "span-")
	plain, self := strings.CutPrefix(plain, "self-")
	switch {
	case strings.HasSuffix(plain, "start"):
		rest = strings.TrimSuffix(plain, "start")
		if spans {
			span = computed.SpanStart
		}
	case strings.HasSuffix(plain, "end"):
		rest, span = strings.TrimSuffix(plain, "end"), computed.EndTrack
		if spans {
			span = computed.SpanEnd
		}
	default:
		return values.AreaWord{}, false
	}
	switch rest {
	case "":
		return values.AreaWord{Span: span, Axis: values.AreaAnyAxis, Logical: true, Self: self}, true
	case "x-":
		return values.AreaWord{Span: span, Axis: values.AreaXAxis, Logical: true, Self: self}, true
	case "y-":
		return values.AreaWord{Span: span, Axis: values.AreaYAxis, Logical: true, Self: self}, true
	case "inline-":
		return values.AreaWord{Span: span, Axis: values.AreaInlineAxis, Logical: true, Self: self}, true
	case "block-":
		return values.AreaWord{Span: span, Axis: values.AreaBlockAxis, Logical: true, Self: self}, true
	}
	return values.AreaWord{}, false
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
