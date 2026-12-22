package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	shortWhiteSpace  = "white-space"
	propCollapse     = "white-space-collapse"
	propTextWrapMode = "text-wrap-mode"
	propBoxTrim      = "text-box-trim"
	propBoxEdge      = "text-box-edge"
	kwText           = "text"
	kwAlphabetic     = "alphabetic"
	kwWrap           = "wrap"
	// kwCollapseSpaces is white-space-collapse's collapse.
	kwCollapseSpaces = "collapse"
	kwBreakSpaces    = "break-spaces"
)

// quoted is a string.
func quoted(c Component) error {
	if c.Kind == String {
		return nil
	}
	return fmt.Errorf("expected a string, found %q", c.String())
}

//nolint:gochecknoglobals,goconst // lookup tables
var (
	whiteSpaces = map[string]computed.WhiteSpace{"normal": computed.Normal, "nowrap": computed.NoWrapSpace,
		"pre":      computed.Pre,
		"pre-wrap": computed.PreWrap, "pre-line": computed.PreLine, kwBreakSpaces: computed.BreakSpaces}
	collapses = map[string]computed.Collapse{kwCollapseSpaces: computed.CollapseSpaces, "preserve": computed.Preserve,
		"preserve-breaks": computed.PreserveBreaks, kwBreakSpaces: computed.CollapseBreakSpaces}
	overEdges  = map[string]computed.TextEdge{kwText: computed.EdgeText, "cap": computed.EdgeCap, "ex": computed.EdgeEx}
	underEdges = map[string]computed.TextEdge{kwText: computed.EdgeText, kwAlphabetic: computed.EdgeAlphabetic}
)

// checkTextBoxEdge takes auto, text, or an edge over the text (text, cap,
// ex) and one under it (text, alphabetic), as Chrome 157 reads it.
func checkTextBoxEdge(v []Component) error {
	switch {
	case len(v) == 1 && isWord(v[0], kwAuto, kwText):
		return nil
	case len(v) == 2 && isWord(v[0], kwText, "cap", "ex") && isWord(v[1], kwText, kwAlphabetic):
		return nil
	}
	return fmt.Errorf("expected auto, text, or an edge over the text and one under it")
}

func collapseWord(c computed.Collapse) string {
	for w, k := range collapses {
		if k == c {
			return w
		}
	}
	return kwCollapseSpaces
}

// expandTextBox reads text-box: normal, or a text-box-trim and a
// text-box-edge in either order, an edge alone trimming both ends.
func expandTextBox(v []Component, out map[string][]Component) error {
	if len(v) == 1 && isWord(v[0], "normal") {
		return nil
	}
	trim := -1
	for i, c := range v {
		if checks[propBoxTrim]([]Component{c}) == nil {
			trim = i
			break
		}
	}
	var edge []Component
	switch trim {
	case -1:
		edge = v
		out[propBoxTrim] = []Component{word("trim-both")}
	case 0:
		edge = v[1:]
		out[propBoxTrim] = v[:1]
	case len(v) - 1:
		edge = v[:trim]
		out[propBoxTrim] = v[trim:]
	default:
		return fmt.Errorf("text-box takes its trim before or after its edges")
	}
	if len(edge) > 0 {
		if err := checkTextBoxEdge(edge); err != nil {
			return err
		}
		out[propBoxEdge] = edge
	}
	return nil
}

// textEdgeOf is text-box-edge's value.
func textEdgeOf(_ *ctx, v []Component) computed.TextBoxEdge {
	v = items(v)
	if isWord(v[0], kwAuto) {
		return computed.TextBoxEdge{}
	}
	if len(v) == 1 {
		return computed.TextBoxEdge{Named: true}
	}
	return computed.TextBoxEdge{Over: overEdges[strings.ToLower(v[0].Text)],
		Under: underEdges[strings.ToLower(v[1].Text)], Named: true}
}

// textWrapProps are the longhands of white-space, text-wrap and text-box,
// and the text properties beside them.
//
//nolint:goconst // the longhands' table
func textWrapProps() map[string]prop {
	wraps := map[string]bool{kwWrap: true, "nowrap": false}
	return map[string]prop{
		propCollapse: {
			set: func(x *ctx, v []Component) {
				x.c.WhiteSpace = computed.WhiteSpaceOf(collapses[strings.ToLower(v[0].Text)], x.c.WhiteSpace.Wraps())
			},
			inherit: func(dst, src *computed.Computed) {
				dst.WhiteSpace = computed.WhiteSpaceOf(src.WhiteSpace.Collapse(), dst.WhiteSpace.Wraps())
			},
			anim: anim{kind: discrete},
		},
		propTextWrapMode: {
			set: func(x *ctx, v []Component) {
				x.c.WhiteSpace = computed.WhiteSpaceOf(x.c.WhiteSpace.Collapse(), wraps[strings.ToLower(v[0].Text)])
			},
			inherit: func(dst, src *computed.Computed) {
				dst.WhiteSpace = computed.WhiteSpaceOf(dst.WhiteSpace.Collapse(), src.WhiteSpace.Wraps())
			},
			anim: anim{kind: discrete},
		},
		"text-wrap-style": keyword(func(c *computed.Computed) *computed.WrapStyle { return &c.WrapStyle },
			map[string]computed.WrapStyle{"auto": computed.WrapAuto, "balance": computed.WrapBalance,
				"pretty": computed.WrapPretty, "stable": computed.WrapStable}),
		"hyphens": keyword(func(c *computed.Computed) *computed.Hyphens { return &c.Hyphens },
			map[string]computed.Hyphens{"manual": computed.HyphensManual, "none": computed.HyphensNone,
				"auto": computed.HyphensAuto}),
		propRubyPosition: keyword(
			func(c *computed.Computed) *computed.RubyPosition { return &c.RubyPosition },
			map[string]computed.RubyPosition{
				"over":  computed.RubyOver,
				"under": computed.RubyUnder,
			},
		),
		"hyphenate-character": {
			set: func(x *ctx, v []Component) {
				x.c.HyphenChosen = v[0].Kind == String
				x.c.HyphenChar = ""
				if x.c.HyphenChosen {
					x.c.HyphenChar = v[0].Text
				}
			},
			inherit: func(dst, src *computed.Computed) { dst.HyphenChar, dst.HyphenChosen = src.HyphenChar, src.HyphenChosen },
			anim:    anim{kind: discrete},
		},
		propBoxTrim: keyword(func(c *computed.Computed) *computed.TextBoxTrim { return &c.TextBoxTrim },
			map[string]computed.TextBoxTrim{"none": computed.TrimNone, "trim-start": computed.TrimStart,
				"trim-end": computed.TrimEnd, "trim-both": computed.TrimBoth}),
		propBoxEdge: field(func(c *computed.Computed) *computed.TextBoxEdge { return &c.TextBoxEdge }, textEdgeOf,
			flips[computed.TextBoxEdge]()),
		"text-spacing-trim": keyword(func(c *computed.Computed) *computed.SpacingTrim { return &c.SpacingTrim },
			map[string]computed.SpacingTrim{"normal": computed.SpacingTrimNormal, "space-all": computed.SpaceAll,
				"space-first": computed.SpaceFirst, "trim-start": computed.TrimStartSpacing}),
		"text-autospace": keyword(func(c *computed.Computed) *bool { return &c.Autospace },
			map[string]bool{"normal": true, "no-autospace": false}),
		"interpolate-size": unanimated(keyword(func(c *computed.Computed) *bool { return &c.KeywordSizes },
			map[string]bool{"numeric-only": false, "allow-keywords": true})),
	}
}

// unanimated is p taking no part in transitions and animations, as a
// property CSS calls not animatable.
func unanimated(p prop) prop {
	p.anim = anim{kind: still}

	return p
}
