package css_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/style"
)

func TestAFloatWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"float: none":         style.Float(style.FloatNone),
		"float: left":         style.Float(style.FloatLeft),
		"float: right":        style.Float(style.FloatRight),
		"float: inline-start": style.Float(style.FloatStart),
		"float: inline-end":   style.Float(style.FloatEnd),
		"float: inherit":      style.Float(style.Inherit),
		"clear: none":         style.Clear(style.ClearNone),
		"clear: left":         style.Clear(style.ClearLeft),
		"clear: right":        style.Clear(style.ClearRight),
		"clear: both":         style.Clear(style.ClearBoth),
		"clear: inline-start": style.Clear(style.ClearStart),
		"clear: inline-end":   style.Clear(style.ClearEnd),
		"clear: unset":        style.Clear(style.Unset),
	})
}

func TestAVerticalAlignWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"vertical-align: baseline":    style.VerticalAlign(style.VerticalBaseline),
		"vertical-align: sub":         style.VerticalAlign(style.VerticalSub),
		"vertical-align: super":       style.VerticalAlign(style.VerticalSuper),
		"vertical-align: text-top":    style.VerticalAlign(style.VerticalTextTop),
		"vertical-align: text-bottom": style.VerticalAlign(style.VerticalTextBottom),
		"vertical-align: middle":      style.VerticalAlign(style.VerticalMiddle),
		"vertical-align: top":         style.VerticalAlign(style.VerticalTop),
		"vertical-align: bottom":      style.VerticalAlign(style.VerticalBottom),
		"vertical-align: 0.5em":       style.VerticalAlign(style.RaisedBy(style.Em(0.5))),
		"vertical-align: -10%":        style.VerticalAlign(style.RaisedBy(style.Percent(-10))),
		"vertical-align: inherit":     style.VerticalAlign(style.Inherit),
	})
}

func TestAWhiteSpaceWrittenInGoSaysWhatItsLonghandsDo(t *testing.T) {
	t.Parallel()

	kinds := []struct {
		group                style.Group
		collapse, wrap, trim string
	}{
		{style.WhiteSpace(style.WhiteSpaceNormal), "collapse", "wrap", "none"},
		{style.WhiteSpace(style.WhiteSpaceNoWrap), "collapse", "nowrap", "none"},
		{style.WhiteSpace(style.WhiteSpacePre), "preserve", "nowrap", "none"},
		{style.WhiteSpace(style.WhiteSpacePreWrap), "preserve", "wrap", "none"},
		{style.WhiteSpace(style.WhiteSpacePreLine), "preserve-breaks", "wrap", "none"},
		{style.WhiteSpace(style.WhiteSpaceBreakSpaces), "break-spaces", "wrap", "none"},
		{style.WhiteSpace(style.Inherit), "inherit", "inherit", "inherit"},
	}

	for _, kind := range kinds {
		require.Len(t, kind.group, 3)

		saysAsWritten(t, map[string]style.Declaration{
			"white-space-collapse: " + kind.collapse: kind.group[0],
			"text-wrap-mode: " + kind.wrap:           kind.group[1],
			"white-space-trim: " + kind.trim:         kind.group[2],
		})
	}
}
