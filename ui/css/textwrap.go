package css

import (
	"fmt"

	"github.com/lantervale/ember/internal/computed"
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

// textWrapProps are the longhands of white-space, text-wrap and text-box,
// and the text properties beside them.
//
//nolint:goconst // the longhands' table
func textWrapProps() map[string]engineProp {
	return map[string]engineProp{
		propCollapse:     describedCollapse().engine(),
		propTextWrapMode: describedWrapMode().engine(),
		"text-wrap-style": describedKeyword(
			func(c *computed.Computed) *computed.WrapStyle { return &c.WrapStyle },
		).engine(),
		"hyphens": describedKeyword(
			func(c *computed.Computed) *computed.Hyphens { return &c.Hyphens },
		).engine(),
		propRubyPosition: describedKeyword(
			func(c *computed.Computed) *computed.RubyPosition { return &c.RubyPosition },
		).engine(),
		"hyphenate-character": describedHyphenateCharacter().engine(),
		propBoxTrim: describedKeyword(
			func(c *computed.Computed) *computed.TextBoxTrim { return &c.TextBoxTrim },
		).engine(),
		propBoxEdge: describedPlain(
			func(c *computed.Computed) *computed.TextBoxEdge { return &c.TextBoxEdge },
			flips[computed.TextBoxEdge](),
		).engine(),
		"text-spacing-trim": describedKeyword(
			func(c *computed.Computed) *computed.SpacingTrim { return &c.SpacingTrim },
		).engine(),
		"text-autospace": describedKeyword(func(c *computed.Computed) *bool { return &c.Autospace }).engine(),
		"interpolate-size": describedKeyword(
			func(c *computed.Computed) *bool { return &c.KeywordSizes },
		).engine().still(),
	}
}
