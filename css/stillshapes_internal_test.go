package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// TestAShapeOfAnSvgLeavesNothingRunning has a page at rest whatever moves its shapes, as their
// picture is a still, and tells of the end of what ends.
func TestAShapeOfAnSvgLeavesNothingRunning(t *testing.T) {
	const svg = "http://www.w3.org/2000/svg"
	for rule, ends := range map[string]bool{
		"path { opacity: 0; animation: show 1s 2s forwards }":                 true,
		"path { fill: red; animation: show 1s infinite }":                     false,
		"path { fill: red; transition: all 1s } path.on { fill: blue }":       false,
		"path { fill: red; transition: font-size 1s } .on { font-size: 9px }": false,
	} {
		t.Run(rule, func(t *testing.T) {
			sheet, warns := Parse("", "@keyframes show { to { opacity: 1 } } "+rule, Browser())
			assert.Empty(t, warns)
			root, picture := dom.NewElement(dom.Div), dom.NewElementNS(svg, "svg")
			path := dom.NewElementNS(svg, "path")
			picture.Append(path)
			root.Append(picture)
			tr := cascade.NewTransitions()
			sheets := []*rules.Sheet{sheet}
			tr.Compute(root, sheets)

			path.AddClass("on")
			tr.Compute(root, sheets)

			assert.False(t, tr.Active())
			assert.False(t, tr.Step(0.1))
			var ended bool
			for _, e := range tr.Events() {
				ended = ended || e.Kind == cascade.AnimationEnd
			}
			assert.Equal(t, ends, ended)
		})
	}
}
