package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// An element given inherit for itself, on a property that is not inherited, follows its
// parent as it does when a sheet says it.
func TestAnElementsOwnInheritFollowsItsParent(t *testing.T) {
	t.Parallel()
	for name, inherits := range map[string]ui.Arg{
		"in its style attribute":      css.Style("background-color: inherit"),
		"by a shorthand":              css.Style("background: inherit"),
		"where a variable is not set": css.Style("background-color: var(--none, inherit)"),
		"in Go":                       ui.Styled(style.BackgroundColor(style.Inherit)),
		"in a style in Go":            ui.Styled(style.New(style.BackgroundColor(style.Inherit))),
		"in its base style":           ui.BaseStyle(style.New(style.BackgroundColor(style.Inherit))),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			grandchild := html.Div(inherits)
			child := html.Div(inherits, grandchild)
			parent := html.Div(ui.Class("blue"), child)
			doc := usual.Document(css.CSS(".blue { background-color: #0000ff } .gold { background-color: #ffd700 }"))
			doc.Body().Append(parent)
			shown := func(n *ui.Node) string {
				doc.Layout(geom.V2(640, 400))

				return dom.Data(n).Style.Background.Hex()
			}
			assert.Equal(t, blueShown, shown(grandchild))

			for _, step := range []struct{ was, now, want string }{
				{"blue", "gold", goldShown},
				{"gold", "blue", blueShown},
			} {
				parent.RemoveClass(step.was)
				parent.AddClass(step.now)

				assert.Equal(t, step.want, shown(child))
				assert.Equal(t, step.want, shown(grandchild))
			}
		})
	}
}

func TestAnInheritAVariableFallsBackToFollowsTheParent(t *testing.T) {
	t.Parallel()
	child := html.Div(ui.Class("reader"))
	parent := html.Div(child)
	doc := usual.Document(css.CSS(".reader { background-color: var(--none, inherit) }"))
	doc.Body().Append(parent)
	doc.Layout(geom.V2(640, 400))

	ui.SetStyled(parent, style.BackgroundColor(keyGold))
	doc.Layout(geom.V2(640, 400))

	assert.Equal(t, goldShown, dom.Data(child).Style.Background.Hex())
}

func TestAnElementMovedInheritsFromItsNewParent(t *testing.T) {
	t.Parallel()
	child := html.Div(css.Style("background-color: inherit"))
	from, to := html.Div(child), html.Div()
	doc := usual.Document()
	doc.Body().Append(from, to)
	doc.Layout(geom.V2(640, 400))

	to.Append(child)
	doc.Layout(geom.V2(640, 400))
	ui.SetStyled(to, style.BackgroundColor(keyGold))
	doc.Layout(geom.V2(640, 400))

	assert.Equal(t, goldShown, dom.Data(child).Style.Background.Hex())
}

// What a child reads off its parent costs the others nothing.
func TestAnOwnInheritRestylesTheChildrenOfItsParentAlone(t *testing.T) {
	t.Parallel()
	const kids = 10
	list := func(first ui.Arg) *ui.Node {
		n := html.Div(html.Div(first))
		for range kids - 1 {
			n.Append(html.Div())
		}

		return n
	}
	read, unread := list(css.Style("background-color: inherit")), list(ui.Class("plain"))
	doc := usual.Document()
	doc.Body().Append(read, unread)
	win := platform.NewWindow(platform.Size(640, 400))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)

	ui.SetStyled(unread, style.BackgroundColor(keyGold))
	w.RunFrames(1)
	assert.Equal(t, 1, doc.Costs().Restyled, "none of its children reads it")

	ui.SetStyled(read, style.Width(style.Px(50)))
	w.RunFrames(1)
	assert.Equal(t, 1, doc.Costs().Restyled, "another property")

	ui.SetStyled(read, style.BackgroundColor(keyGold))
	w.RunFrames(1)
	assert.Equal(t, 1+kids, doc.Costs().Restyled)
}
