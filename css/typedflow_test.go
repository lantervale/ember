package css_test

import (
	"testing"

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
