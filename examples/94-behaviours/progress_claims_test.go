package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

func loadBar(args ...ui.Arg) *ui.Node {
	all := []ui.Arg{ui.ShowProgress(), css.Style("display: block; width: 100px; height: 10px"), ui.Text(" ")}

	return ui.Element("load-bar", append(all, args...)...)
}

func TestAProgressTakesNoFocusAndNoPress(t *testing.T) {
	var pressed counter
	bar := loadBar(ui.Value("40"), ui.OnClick(pressed.call))
	first := html.Input(ui.Type("text"))
	s := stageOf(first, bar)
	s.click(first)

	s.key(input.KeyTab)

	assert.False(t, s.doc.Focused(bar))
	assert.Zero(t, pressed.n)
}

func TestAProgressWithNoValueIsIndeterminateAndWithOneIsNot(t *testing.T) {
	unknown := loadBar()
	known := loadBar(ui.Value("40"))
	s := stageOf(unknown, known)

	assert.True(t, s.matches(selector.Any().Indeterminate(), unknown))
	assert.False(t, s.matches(selector.Any().Indeterminate(), known))
}

func TestAProgressFollowsItsAttributesAsTheyChange(t *testing.T) {
	bar := loadBar(ui.Value("40"), ui.Attr("max", "100"))
	s := stageOf(bar)

	bar.SetAttr("value", "75")
	s.frames(2)

	value, _ := bar.Attr("value")
	assert.Equal(t, "75", value)
	assert.Equal(t, "progress", ui.BehaviourOf(bar).String())
}
