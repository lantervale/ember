package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// What each says is Chrome 159's.
func TestOneRadioOfAGroupIsChosenHoweverTheyCome(t *testing.T) {
	given := ui.Checked(true)
	for name, tc := range map[string]struct {
		come func(doc *ui.Document) []*ui.Node
		want []bool
	}{
		"two checked in the markup": {
			func(doc *ui.Document) []*ui.Node {
				group := []*ui.Node{radio("g", "a", given), radio("g", "b", given), radio("g", "c")}
				doc.Body().Append(group...)

				return group
			},
			[]bool{false, true, false},
		},
		"two with an empty name, which is no group": {
			func(doc *ui.Document) []*ui.Node {
				loose := []*ui.Node{radio("", "a", given), radio("", "b", given)}
				doc.Body().Append(loose...)

				return loose
			},
			[]bool{true, true},
		},
		"one checked before the one chosen": {
			func(doc *ui.Document) []*ui.Node {
				late, first := radio("g", "a", given), radio("g", "b", given)
				doc.Body().Append(first)
				assert.True(t, doc.Checked(first))
				doc.Body().InsertBefore(late, first)

				return []*ui.Node{late, first}
			},
			[]bool{true, false},
		},
		"one named into the group": {
			func(doc *ui.Document) []*ui.Node {
				renamed, first := radio("h", "a", given), radio("g", "b", given)
				doc.Body().Append(renamed, first)
				assert.True(t, doc.Checked(first))
				renamed.SetAttr("name", "g")

				return []*ui.Node{renamed, first}
			},
			[]bool{true, false},
		},
		"one set out of the page, beside one chosen": {
			func(doc *ui.Document) []*ui.Node {
				first, late := radio("g", "a", given), radio("g", "b")
				doc.Body().Append(first)
				doc.SetChecked(late, true)
				assert.True(t, doc.Checked(first) && doc.Checked(late))
				doc.Body().Append(late)

				return []*ui.Node{first, late}
			},
			[]bool{false, true},
		},
		"two set in a box out of the page": {
			func(doc *ui.Document) []*ui.Node {
				group := []*ui.Node{radio("g", "a"), radio("g", "b")}
				html.Div(group[0], group[1])
				doc.SetChecked(group[0], true)
				assert.True(t, doc.Checked(group[0]))
				doc.SetChecked(group[1], true)

				return group
			},
			[]bool{false, true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			doc := usual.Document(css.CSS("input:checked { width: 50px }"))
			win := platform.NewWindow(platform.Size(300, 200))
			win.Add(doc)
			w := ember.New().AddEntities(win)
			w.RunFrames(2)

			group := tc.come(doc)
			read := func() []bool {
				var chosen []bool
				for _, n := range group {
					chosen = append(chosen, doc.Checked(n))
				}

				return chosen
			}

			assert.Equal(t, tc.want, read(), "at once")
			w.RunFrames(3)
			assert.Equal(t, tc.want, read(), "once drawn")
			for i, n := range group {
				if box := doc.BorderBox(n); box.W > 0 {
					assert.Equal(t, tc.want[i], box.W == 50, ":checked of %d", i)
				}
			}
		})
	}
}
