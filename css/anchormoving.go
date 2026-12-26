package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

const (
	kwMostWidth  = "most-width"
	kwMostHeight = "most-height"
)

// namesText is a list of anchor names a comma apart, none for none.
func namesText(names []string) string {
	if len(names) == 0 {
		return kwNone
	}
	return strings.Join(names, ", ")
}

func anchorNameText(s *computed.Computed) string { return namesText(s.Anchoring.Names) }

func anchorScopeText(s *computed.Computed) string {
	switch s.Anchoring.Scope {
	case computed.ScopeAll:
		return kwAll
	case computed.ScopeNames:
		return namesText(s.Anchoring.ScopeNames)
	case computed.ScopeNone:
	}
	return kwNone
}

func positionAnchorText(s *computed.Computed) string {
	switch s.Anchoring.Anchor {
	case computed.AnchorNone:
		return kwNone
	case computed.AnchorAuto:
		return kwAuto
	case computed.AnchorNamed:
		return s.Anchoring.AnchorName
	case computed.AnchorNormal:
	}
	return kwNormal
}

func tryOrderText(s *computed.Computed) string {
	switch s.Anchoring.Order {
	case computed.TryMostWidth:
		return kwMostWidth
	case computed.TryMostHeight:
		return kwMostHeight
	case computed.TryNormal:
	}
	return kwNormal
}

// kwAlways is position-visibility's always.
const kwAlways = "always"

var _ = specifiedForm("position-visibility", positionVisibilitySpecified)

// positionVisibilitySpecified is position-visibility as the CSSOM writes
// its specified value, its keywords in Chrome's order.
func positionVisibilitySpecified(v []Component) string {
	if len(v) == 1 && isWord(v[0], kwAlways) {
		return kwAlways
	}
	var words []string
	for _, w := range []string{"anchor-valid", "anchor-visible", "no-overflow"} {
		if slices.ContainsFunc(v, func(c Component) bool { return isWord(c, w) }) {
			words = append(words, w)
		}
	}
	return strings.Join(words, " ")
}

func positionVisibilityText(s *computed.Computed) string {
	visibility := s.Anchoring.Visibility
	var words []string
	if visibility&computed.AnchorValid != 0 {
		words = append(words, "anchor-valid")
	}
	if visibility&computed.AnchorsVisible != 0 {
		words = append(words, "anchor-visible")
	}
	if visibility&computed.NoOverflow != 0 {
		words = append(words, "no-overflow")
	}
	if len(words) == 0 {
		return kwAlways
	}
	return strings.Join(words, " ")
}

//nolint:gochecknoglobals // the try tactics' words
var tacticWords = map[computed.Flip]string{
	computed.FlipBlock: "flip-block", computed.FlipInline: "flip-inline", computed.FlipStart: "flip-start",
}

// tryFallbacksText is position-try-fallbacks, "" where a fallback is a
// position-area, which it cannot write back.
func tryFallbacksText(s *computed.Computed) string {
	fallbacks := s.Anchoring.Fallbacks
	if len(fallbacks) == 0 {
		return kwNone
	}
	parts := make([]string, len(fallbacks))
	for i, try := range fallbacks {
		if try.Area.Set {
			return ""
		}
		var words []string
		if try.Name != "" {
			words = append(words, try.Name)
		}
		for _, flip := range try.Flips {
			words = append(words, tacticWords[flip])
		}
		parts[i] = strings.Join(words, " ")
	}
	return strings.Join(parts, ", ")
}

var (
	_ = writes("anchor-name", anchorNameText, whileMoving)
	_ = writes("anchor-scope", anchorScopeText, whileMoving)
	_ = writes("position-anchor", positionAnchorText, whileMoving)
	_ = writes("position-try-order", tryOrderText, whileMoving)
	_ = writes("position-visibility", positionVisibilityText, always)
	_ = writes("position-try-fallbacks", tryFallbacksText, whileMoving)
)

// spanWords are the keywords of an axis's spans, as position-area writes a
// physical value.
//
//nolint:gochecknoglobals // a fixed table
var spanWords = map[computed.AreaSpan][2]string{
	computed.StartTrack:  {kwLeft, kwTop},
	computed.CenterTrack: {kwCenter, kwCenter},
	computed.EndTrack:    {kwRight, kwBottom},
	computed.SpanStart:   {"span-left", "span-top"},
	computed.SpanEnd:     {"span-right", "span-bottom"},
	computed.SpanAll:     {kwSpanAll, kwSpanAll},
}

// positionAreaText is position-area as getComputedStyle writes the value
// a transition or an animation gives it: physical keywords, which is what
// the style keeps, horizontal first, written short as Chrome writes them.
func positionAreaText(s *computed.Computed) string {
	area := s.Anchoring.Area
	if !area.Set {
		return kwNone
	}
	x := spanWords[area.X][0]
	y := spanWords[area.Y][1]
	switch {
	case x == y:
		return x
	case y == kwSpanAll:
		return x
	case x == kwSpanAll:
		return y
	}
	return x + " " + y
}

var _ = writes(computed.PropPositionArea, positionAreaText, whileMoving)
