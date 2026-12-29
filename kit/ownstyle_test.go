package kit_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

func TestTheKitsOptionsAreTheElementsOwnStyle(t *testing.T) {
	pictures := os.DirFS("../examples/26-nine-patch")
	cases := map[string]struct {
		n    *ui.Node
		want map[string]string
	}{
		"gap and padding": {
			n: kit.Row(kit.Gap(7), kit.Padding(2.5)),
			want: map[string]string{
				"row-gap":      "7px",
				"column-gap":   "7px",
				"padding-left": "2.5px",
				"padding-top":  "2.5px",
			},
		},
		"rows": {
			n:    kit.TextArea("", kit.Rows(3)),
			want: map[string]string{"height": "66px"},
		},
		"a grid of no column has one": {
			n:    kit.Grid(0, kit.Label("a")),
			want: map[string]string{"display": "grid"},
		},
		"tile image": {
			n:    kit.TileImage("panel.png"),
			want: map[string]string{"background-image": `url("panel.png")`},
		},
		"nine-patch": {
			n: kit.NinePatch("panel.png", 1, 2, 3, 4),
			want: map[string]string{
				"border-left-width":   "1px",
				"border-top-width":    "2px",
				"border-right-width":  "3px",
				"border-bottom-width": "4px",
				"border-top-style":    "solid",
				"border-top-color":    "#00000000",
				"border-image-slice":  "2 3 4 1 fill",
				"border-image-width":  "1",
				"border-image-repeat": "stretch",
			},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			doc := usual.Document(kit.Theme(), ui.Images(pictures))
			doc.Body().Append(c.n)
			doc.Layout(geom.V2(400, 300))

			for property, want := range c.want {
				got, _ := css.ComputedValue(doc, c.n, property)
				assert.Equal(t, want, got, property)
			}
			assert.Empty(t, doc.Warnings())
		})
	}
}

// Writing the style attribute writes all of its text again (decision 0303), so the
// second css.Style brings back the first one's padding.
func TestOfTheKitsPaddingAndACSSStyleTheLaterWins(t *testing.T) {
	text := css.Style("padding: 1px")
	other := css.Style("color: red")

	cases := map[string]struct {
		args []ui.Arg
		want string
	}{
		"padding last":           {args: []ui.Arg{text, kit.Padding(4)}, want: "4px"},
		"text last":              {args: []ui.Arg{kit.Padding(4), text}, want: "1px"},
		"another text last":      {args: []ui.Arg{text, kit.Padding(4), other}, want: "1px"},
		"one text, of its color": {args: []ui.Arg{kit.Padding(4), other}, want: "4px"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			row := kit.Row(c.args...)
			s := show(t, row)

			assert.Equal(t, c.want, computed(s, row, "padding-top"))
		})
	}
}

func TestTheKitsPaddingStaysWhenTheStyleAttributeIsSetOrCleared(t *testing.T) {
	row := kit.Row(kit.Padding(24))
	s := show(t, row)

	for _, text := range []string{"color: red", ""} {
		css.SetStyle(row, text)
		s.frames(1)

		own, _ := row.Attr("style")
		assert.Equal(t, text, own)
		assert.Equal(t, "24px", computed(s, row, "padding-top"), "beside %q", text)
	}
}

func TestAFormsFieldsStretchAgainAfterAWidthOfTheirOwn(t *testing.T) {
	field := kit.TextInput("Ayla")
	form := kit.Form(kit.Field("Name", field))
	s := show(t, form)
	stretched := s.doc.BorderBox(field).W

	kit.SetFieldWidth(form, 120)
	s.frames(1)
	assert.Equal(t, float32(120), s.doc.BorderBox(field).W)

	kit.SetFieldWidth(form, 0)
	s.frames(1)
	assert.Equal(t, stretched, s.doc.BorderBox(field).W)
}
