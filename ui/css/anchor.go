package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	fnAnchor     = "anchor"
	fnAnchorSize = "anchor-size"
	kwOutside    = "outside"
)

//nolint:gochecknoglobals,goconst // lookup tables
var (
	anchorSides = map[string]computed.AnchorSide{
		"top": computed.AnchorTop, "right": computed.AnchorRight, "bottom": computed.AnchorBottom,
		"left":  computed.AnchorLeft,
		"start": computed.AnchorStart, "end": computed.AnchorEnd, "self-start": computed.AnchorSelfStart,
		"self-end": computed.AnchorSelfEnd, "inside": computed.AnchorInside, kwOutside: computed.AnchorOutside,
		"center": computed.AnchorCenter,
	}
	anchorSizes = map[string]computed.AnchorSide{
		"width": computed.AnchorWidth, "height": computed.AnchorHeight, "block": computed.AnchorBlock,
		"inline": computed.AnchorInline, "self-block": computed.AnchorSelfBlock, "self-inline": computed.AnchorSelfInline,
	}
)

// anchorFn reads what anchor() or anchor-size() name of anchor: its
// name and side or size, in either order.
func anchorFn(name string, size bool, v []Component) (computed.AnchorFn, error) {
	fn := computed.AnchorFn{Size: size, Side: computed.AnchorAxis}
	sided := false
	for _, c := range trim(v) {
		switch {
		case c.Kind == Whitespace:
		case dashed(c) && fn.Name == "":
			fn.Name = c.Text
		case !size && !sided && (c.Kind == Percentage || c.Kind == Function):
			d, err := dimOf(c)
			if err != nil || d.typ != typePercent {
				return fn, fmt.Errorf("anchor() takes a side, found %q", c.String())
			}
			// a math function of percentages alone is one against 100%
			fn.Side, fn.Percent, sided = computed.AnchorPercent, float32(d.Resolve(100)), true
		case c.Kind == Ident && !sided:
			side, ok := anchorSides[strings.ToLower(c.Text)]
			if size {
				side, ok = anchorSizes[strings.ToLower(c.Text)]
			}
			if !ok {
				return fn, fmt.Errorf("%s() has no %q", name, c.Text)
			}
			fn.Side, sided = side, true
		default:
			return fn, fmt.Errorf("%s(): unexpected %q", name, c.String())
		}
	}
	if !size && !sided {
		return fn, fmt.Errorf("anchor() needs a side")
	}
	return fn, nil
}

// parseAnchor reads anchor(), an anchor name and a side in either order,
// or anchor-size(), a name and a size, either or both, each with a
// length-percentage after a comma for when the anchor is missing.
func parseAnchor(size bool, args []Component) (Dim, error) {
	name := fnAnchor
	if size {
		name = fnAnchorSize
	}
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	if len(parts) > 2 {
		return Dim{}, fmt.Errorf("%s() takes an anchor and a fallback", name)
	}
	fn, err := anchorFn(name, size, parts[0])
	if err != nil {
		return Dim{}, err
	}
	t := mathTerm{factor: 1, op: computed.CalcAnchor, anchor: fn}
	if size {
		t.op = computed.CalcAnchorSize
	}
	out := Dim{typ: typeLength, pct: true}
	if len(parts) == 2 {
		fb, fbErr := parseCalc(parts[1])
		if fbErr != nil {
			return Dim{}, fmt.Errorf("%s(): %w", name, fbErr)
		}
		switch {
		case fb.typ == typeNumber && !fb.pct && len(fb.terms) == 0 && fb.Num == 0:
			fb.typ = typeLength
		case fb.typ != typeLength && fb.typ != typePercent:
			return Dim{}, fmt.Errorf("%s() falls back to a length-percentage, found %s", name, fb.typ)
		}
		t.args = []Dim{fb}
		out.rel = fb.rel
	}
	out.terms = []mathTerm{t}
	return out, nil
}
