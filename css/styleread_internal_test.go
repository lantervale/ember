package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// styleReadPage is a box holding a paragraph, between two others, and the box.
func styleReadPage(style *string) (*dom.Node, *dom.Node) {
	box := with(el(dom.Div, "box"), el(dom.P, "inside"))
	if style != nil {
		box.SetAttr("style", *style)
	}
	root := page(el(dom.P, "before"), box, el(dom.P, "after"), el(dom.P, "last"))

	return root, box
}

func TestASelectorThatReadsStyleFollowsTheAttribute(t *testing.T) {
	red, blue := "color: red", "color: blue"
	steps := []struct {
		name  string
		style *string
	}{
		{"set", &red},
		{"changed", &blue},
		{"taken away", nil},
		{"set to nothing", new(string)},
		{"taken away again", nil},
	}
	selectors := []string{
		"[style] + p",
		"[style] ~ p",
		"[style] p",
		"[style*=blue] + p",
		"[style*=blue] p",
		"div:not([style]) + p",
		"div:not([style]) > p",
		"p:has(+ [style])",
		"body:has(> [style*=blue]) p",
		"[style]",
	}

	for _, selector := range selectors {
		t.Run(selector, func(t *testing.T) {
			sheet, warns := Parse("test.css", selector+" { width: 50px }")
			assert.Empty(t, warns)
			sheets := []*rules.Sheet{sheet}
			root, box := styleReadPage(nil)
			moving := cascade.NewTransitions()
			moving.Compute(root, sheets)

			for _, step := range steps {
				if step.style == nil {
					box.RemoveAttr("style")
				} else {
					box.SetAttr("style", *step.style)
				}
				moving.Compute(root, sheets)

				fresh, _ := styleReadPage(step.style)
				cascade.NewTransitions().Compute(fresh, sheets)
				got, names := everyStyle(root)
				want, _ := everyStyle(fresh)
				for i := range want {
					assert.Empty(t, differing(want[i], got[i]), "%s, %s", step.name, names[i])
				}
			}
		})
	}
}

// A page that sets a style each frame has the one element styled again, as long as no
// selector reads [style] on another element than its subject.
func TestAStyleSetStylesItsElementAlone(t *testing.T) {
	for _, text := range []string{"p { width: 50px }", "[style] { width: 50px }", "[title] + p { width: 50px }"} {
		sheet, _ := Parse("test.css", text)
		sheets := []*rules.Sheet{sheet}
		root, box := styleReadPage(nil)
		moving := cascade.NewTransitions()
		moving.Compute(root, sheets)

		allocated := testing.AllocsPerRun(100, func() {
			box.SetAttr("style", "height: 10px")
			box.SetAttr("style", "height: 20px")
		})
		assert.Zero(t, dom.Data(box).Dirty&dom.DirtyTree, text)
		moving.Compute(root, sheets)

		styled := moving.Restyles()
		assert.Zero(t, allocated, text)
		assert.Equal(t, 1, styled.Own, text)
		assert.Zero(t, styled.Deep+styled.Inherited, text)
	}
}
