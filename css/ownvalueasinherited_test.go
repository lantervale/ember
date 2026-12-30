package css_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAValueOfItsOwnStaysWhenTheParentNoLongerHasIt has an element set a custom property to what
// it inherits anyway, and the parent stop setting it (#2133).
func TestAValueOfItsOwnStaysWhenTheParentNoLongerHasIt(t *testing.T) {
	text := html.P(ui.Text("text"))
	inner := html.Section(text)
	outer := html.Div(inner)
	d := usual.Document(css.CSS(`
		.a {
			--ink: red;
		}

		p {
			color: var(--ink, pink);
		}
	`))
	d.Body().Append(outer)
	colour := func() string {
		d.Layout(geom.V2(200, 200))
		value, _ := css.ComputedValue(d, text, "color")

		return value
	}

	inner.AddClass("a")
	require.Equal(t, "#ff0000", colour())
	outer.AddClass("a")
	require.Equal(t, "#ff0000", colour())
	outer.RemoveClass("a")
	assert.Equal(t, "#ff0000", colour())
	inner.RemoveClass("a")
	assert.Equal(t, "#ffc0cb", colour())
}

// TestAValueOfAnAnimationStaysWhenTheParentNoLongerHasIt has an animation give a registered property
// what the element inherits anyway, and the parent stop setting it.
func TestAValueOfAnAnimationStaysWhenTheParentNoLongerHasIt(t *testing.T) {
	for _, timing := range []string{"10s linear -5s paused both", "1s linear -5s both", "10s linear 5s both"} {
		t.Run(timing, func(t *testing.T) {
			text := html.P(ui.Text("text"))
			inner := html.Section(text)
			outer := html.Div(ui.Class("a"), inner)
			d := usual.Document(css.CSS(`
				@property --ink {
					syntax: "<color>";
					inherits: true;
					initial-value: pink;
				}

				@keyframes red {
					from, to {
						--ink: red;
					}
				}

				.a {
					--ink: red;
				}

				.moving {
					animation: red ` + timing + `;
				}

				p {
					color: var(--ink);
				}
			`))
			d.Body().Append(outer)
			d.Layout(geom.V2(200, 200))

			inner.AddClass("moving")
			d.Layout(geom.V2(200, 200))
			outer.RemoveClass("a")
			d.Layout(geom.V2(200, 200))

			colour, _ := css.ComputedValue(d, text, "color")
			assert.Equal(t, "#ff0000", colour)
		})
	}
}

// TestCustomPropertiesAfterChangesAreThoseOfAFreshPage changes the themes of nested elements at
// random, each time held to a page built as it stands then.
func TestCustomPropertiesAfterChangesAreThoseOfAFreshPage(t *testing.T) {
	const pages, steps, deep = 60, 25, 5
	sheet := css.CSS(`
		@property --edge { syntax: "<length>"; inherits: true; initial-value: 1px; }
		@keyframes seven { from, to { --edge: 7px; --size: 7px; } }
		.a { --ink: red; }
		.b { --ink: blue; --size: 7px; }
		.c { --size: var(--other, 9px); }
		.d { --other: 7px; --ink: red; }
		.e { --edge: 7px; }
		.f { animation: seven 9s -4s paused; }
		p { color: var(--ink, pink); width: var(--size, 3px); height: var(--edge); }
	`)
	page := func(classes []map[string]bool) (*ui.Document, []*ui.Node, []*ui.Node) {
		d := usual.Document(sheet)
		held := d.Body()
		var boxes, texts []*ui.Node
		for _, own := range classes {
			box, text := html.Div(), html.P()
			for class := range own {
				box.AddClass(class)
			}
			box.Append(text)
			held.Append(box)
			boxes, texts, held = append(boxes, box), append(texts, text), box
		}

		return d, boxes, texts
	}
	shown := func(d *ui.Document, texts []*ui.Node) string {
		d.Layout(geom.V2(200, 200))
		out := ""
		for _, text := range texts {
			colour, _ := css.ComputedValue(d, text, "color")
			width, _ := css.ComputedValue(d, text, "width")
			height, _ := css.ComputedValue(d, text, "height")
			out += colour + " " + width + " " + height + "; "
		}

		return out
	}

	for seed := range uint64(pages) {
		random := rand.New(rand.NewPCG(seed, 2133))
		classes := make([]map[string]bool, deep)
		for i := range classes {
			classes[i] = map[string]bool{}
		}
		d, boxes, texts := page(classes)
		for step := range steps {
			at, class := random.IntN(deep), string(rune('a'+random.IntN(6)))
			if classes[at][class] {
				delete(classes[at], class)
				boxes[at].RemoveClass(class)
			} else {
				classes[at][class] = true
				boxes[at].AddClass(class)
			}

			fresh, _, others := page(classes)
			require.Equal(t, shown(fresh, others), shown(d, texts), fmt.Sprintf("page %d, step %d", seed, step))
		}
	}
}
