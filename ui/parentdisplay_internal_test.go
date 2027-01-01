package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

const parentDisplays = `
	.block { display: block; }
	.flex { display: flex; }
	.inline-flex { display: inline-flex; }
	.grid { display: grid; }
	.inline-grid { display: inline-grid; }
	.contents { display: contents; }
	.clamp { display: -webkit-box; }
	.ruby { display: ruby; }
	.none { display: none; }
	.cell { display: table-cell; }
	.float { float: left; }
`

// heldBy is a page of an element of the class given that holds one of each kind of child.
func heldBy(class string) (*Document, *Node) {
	d := usualDocument(sheetText(parentDisplays))
	holder := element(
		dom.Div,
		Class(class),
		Text("some "),
		Span(Text("span ")),
		element(dom.Button, Text("button")),
		Div(Class("float"), Text("float")),
		Div(Class("cell"), Text("cell")),
		Div(Class("contents"), Span(Text("under contents"))),
		Div(Class("contents"), Div(Class("contents"), element(dom.A, Text("a link "), Div(Text("of a block"))))),
		Div(Class("ruby"), Text("ruby")),
	)
	d.Body().Append(holder)
	d.Layout(geom.V2(400, 300))

	return d, holder
}

func TestAChildsDisplayFollowsItsParents(t *testing.T) {
	classes := []string{"block", "flex", "inline-flex", "grid", "inline-grid", "contents", "clamp", "ruby", "none"}
	for _, was := range classes {
		for _, now := range classes {
			d, kept := heldBy(was)
			kept.RemoveClass(was)
			kept.AddClass(now)
			d.Layout(geom.V2(400, 300))
			_, whole := heldBy(now)

			var want, got []*Node
			dom.Walk(whole, func(n *Node) bool {
				want = append(want, n)
				return true
			})
			dom.Walk(kept, func(n *Node) bool {
				got = append(got, n)
				return true
			})
			for i, n := range got {
				at := was + " to " + now + ": " + n.Text()
				style, wanted := dom.Data(n).Style, dom.Data(want[i]).Style
				if n.IsText() || wanted == nil {
					assert.Equal(t, wanted == nil, style == nil, at)

					continue
				}
				assert.Equal(t, wanted.Display, style.Display, at)
				assert.Equal(t, wanted.Float, style.Float, at)
				assert.Equal(t, wanted.TablePart, style.TablePart, at)
				assert.Equal(t, dom.BorderBoxOf(want[i]), dom.BorderBoxOf(n), at)
			}
		}
	}
}

func TestADisplayThatChangesNoChildsRestylesNone(t *testing.T) {
	for _, change := range [][2]string{
		{"block", "none"},
		{"none", "contents"},
		{"flex", "grid"},
		{"inline-grid", "inline-flex"},
	} {
		d, holder := heldBy(change[0])
		holder.RemoveClass(change[0])
		holder.AddClass(change[1])
		d.Layout(geom.V2(400, 300))

		assert.Zero(t, d.trans.Restyles().Inherited, change)
	}

	d, holder := heldBy("block")
	holder.RemoveClass("block")
	holder.AddClass("flex")
	d.Layout(geom.V2(400, 300))
	children, underContents := len(holder.Children())-1, 3
	assert.Equal(t, children+underContents, d.trans.Restyles().Inherited, "its items, and none under them")
}
