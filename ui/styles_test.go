package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The six places where the game's and the tile tool's rules, given by ui.Defaults,
// lost to a heavier rule of ember's look (lantervale#171), and a corner that must stay
// ember's: each rule from Go gives what the same rule gives as text.
func TestAProgramsRuleBeatsTheLookWhateverItsWeight(t *testing.T) {
	t.Parallel()
	named := selector.Class("mine")
	clay := style.RGB(180, 90, 60)

	for name, c := range map[string]struct {
		made func() *ui.Node
		rule style.Ruleset
		text string
		want map[string]string
	}{
		"a button's border and background": {
			made: func() *ui.Node { return ui.Button(ui.Class("mine")) },
			rule: style.Rule(named, style.Border(style.Px(4), style.BorderSolid, clay), style.BackgroundColor(clay)),
			text: ".mine { border: 4px solid rgb(180, 90, 60); background-color: rgb(180, 90, 60) }",
			want: map[string]string{
				"border-left-width": "4px",
				"border-left-color": "#b45a3c",
				"background-color":  "#b45a3c",
				// The rule says nothing of its corners.
				"border-top-left-radius": "3px",
			},
		},
		"an input's": {
			made: func() *ui.Node { return ui.Input(ui.Class("mine")) },
			rule: style.Rule(named, style.Border(style.Px(4), style.BorderSolid, clay), style.BackgroundColor(clay)),
			text: ".mine { border: 4px solid rgb(180, 90, 60); background-color: rgb(180, 90, 60) }",
			want: map[string]string{
				"border-left-width": "4px",
				"border-left-color": "#b45a3c",
				"background-color":  "#b45a3c",
			},
		},
		"a disabled button's background": {
			made: func() *ui.Node { return ui.Button(ui.Class("mine"), ui.Attr("disabled", "")) },
			rule: style.Rule(named, style.BackgroundColor(clay)),
			text: ".mine { background-color: rgb(180, 90, 60) }",
			want: map[string]string{"background-color": "#b45a3c"},
		},
		"a modal dialog's limits": {
			made: func() *ui.Node { return ui.Dialog(ui.Class("mine")) },
			rule: style.Rule(selector.Tag("dialog"), style.MaxWidth(style.NoLimit), style.MaxHeight(style.NoLimit)),
			text: "dialog { max-width: none; max-height: none }",
			want: map[string]string{
				"max-width":  "none",
				"max-height": "none",
			},
		},
		"a modal dialog's overflow": {
			made: func() *ui.Node { return ui.Dialog(ui.Class("mine")) },
			rule: style.Rule(named, style.Overflow(style.OverflowHidden)),
			text: ".mine { overflow: hidden }",
			want: map[string]string{
				"overflow-x": "hidden",
				"overflow-y": "hidden",
			},
		},
		"a select's padding": {
			made: func() *ui.Node { return ui.Select(ui.Class("mine")) },
			rule: style.Rule(named, style.PaddingXY(style.Px(12), style.Px(3))),
			text: ".mine { padding: 3px 12px }",
			want: map[string]string{
				"padding-left":  "12px",
				"padding-right": "12px",
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			inGo := ui.Styles(style.Sheet("mine", c.rule))
			asText := embercss.CSS(c.text)

			for form, option := range map[string]ui.DocumentOption{"in Go": inGo, "as text": asText} {
				node := c.made()
				doc := usual.Document(option)
				doc.Body().Append(node)
				if node.TagName() == "dialog" {
					doc.ShowModal(node)
				}
				doc.Layout(geom.V2(800, 600))

				require.Empty(t, doc.Warnings())
				for property, want := range c.want {
					got, _ := embercss.ComputedValue(doc, node, property)
					assert.Equal(t, want, got, "%s, %s", property, form)
				}
			}
		})
	}
}

func TestSheetsInGoAndInTextStandInTheOrderGiven(t *testing.T) {
	t.Parallel()
	item := selector.Class("item")
	ten, twenty := widthOf(item, 10), widthOf(item, 20)
	thirty := embercss.CSS(".item { width: 30px }")
	heavy := widthOf(selector.Tag("div").Class("item"), 40)

	for name, c := range map[string]struct {
		options []ui.DocumentOption
		want    float32
	}{
		"the later of two in one option":  {[]ui.DocumentOption{ui.Styles(ten, twenty)}, 20},
		"the other way round":             {[]ui.DocumentOption{ui.Styles(twenty, ten)}, 10},
		"the later of two options":        {[]ui.DocumentOption{ui.Styles(ten), ui.Styles(twenty)}, 20},
		"a text after":                    {[]ui.DocumentOption{ui.Styles(ten), thirty}, 30},
		"a text before":                   {[]ui.DocumentOption{thirty, ui.Styles(ten)}, 10},
		"a text between":                  {[]ui.DocumentOption{ui.Styles(ten), thirty, ui.Styles(twenty)}, 20},
		"the heavier, though it is first": {[]ui.DocumentOption{ui.Styles(heavy), thirty}, 40},
		"a default given after":           {[]ui.DocumentOption{ui.Styles(ten), ui.Defaults(heavy)}, 10},
		"none":                            {[]ui.DocumentOption{ui.Styles(), thirty}, 30},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.InDelta(t, c.want, itemWidth(t, c.options...), 0)
		})
	}
}

func TestASheetInGoIsAmongTheDocuments(t *testing.T) {
	t.Parallel()
	item := ui.Div(ui.Class("item"))
	doc := ui.NewDocument(
		ui.Defaults(html.Defaults()),
		embercss.CSS(".item { height: 5px }"),
		ui.Styles(widthOf(selector.Class("item"), 20)),
	)
	doc.Body().Append(item)
	doc.Layout(geom.V2(400, 300))

	sheets := doc.StyleSheets()
	matched := embercss.MatchedRules(doc, item)

	require.Len(t, sheets, 2)
	assert.Equal(t, ".item { width: 20px; }", embercss.Text(sheets[1]))
	assert.Equal(t, []string{".item { width: 20px; }"}, sheets[1].Rules())
	require.GreaterOrEqual(t, len(matched), 2)
	assert.Equal(t, css.Author, matched[0].Origin)
	assert.Equal(t, "set", matched[0].Sheet.Name)
}

// A page's tools change a sheet written in Go as they do any other.
func TestASheetInGoIsChangedAsAnyOther(t *testing.T) {
	t.Parallel()
	item := selector.Class("item")
	two := style.Sheet("two",
		style.Rule(item, style.Width(style.Px(10))),
		style.Rule(item, style.Width(style.Px(20))),
	)

	for name, c := range map[string]struct {
		change func(s *ui.Sheet)
		want   float32
	}{
		"read":        {func(s *ui.Sheet) { s.Rules() }, 20},
		"disabled":    {func(s *ui.Sheet) { s.SetDisabled(true) }, 400},
		"removed":     {func(s *ui.Sheet) { s.Remove() }, 400},
		"a rule less": {func(s *ui.Sheet) { _ = s.DeleteRule(1) }, 10},
		"a rule more": {func(s *ui.Sheet) { _ = embercss.InsertRule(s, 2, ".item { width: 30px }") }, 30},
		"another text": {func(s *ui.Sheet) {
			embercss.Replace(s, ".item { width: 40px }")
			s.Rules()
		}, 40},
		"a medium that holds": {func(s *ui.Sheet) { embercss.SetMedia(s, "(min-width: 1px)") }, 20},
		"one that does not":   {func(s *ui.Sheet) { embercss.SetMedia(s, "(max-width: 1px)") }, 400},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			node := ui.Div(ui.Class("item"))
			doc := ui.NewDocument(ui.Defaults(html.Defaults()), ui.Styles(two), embercss.CSS("body { margin: 0 }"))
			doc.Body().Append(node)
			doc.Layout(geom.V2(400, 300))

			c.change(doc.StyleSheets()[0])
			doc.Layout(geom.V2(400, 300))

			assert.InDelta(t, c.want, node.Box().W, 0)
			assert.Empty(t, doc.Warnings())
		})
	}
}

func TestOneSheetInGoStylesManyDocuments(t *testing.T) {
	t.Parallel()
	shared := widthOf(selector.Class("item"), 40)
	changed := ui.NewDocument(ui.Defaults(html.Defaults()), ui.Styles(shared))

	require.NoError(t, changed.StyleSheets()[0].DeleteRule(0))
	changed.Layout(geom.V2(400, 300))

	assert.InDelta(t, 40, itemWidth(t, ui.Styles(shared)), 0, "a Document's change is its own")
}

func TestWhatASheetInGoGetsWrongIsAWarning(t *testing.T) {
	t.Parallel()

	doc := ui.NewDocument(ui.Defaults(html.Defaults()), ui.Styles(widthOf(selector.Any().Placeholder(), 1)))

	require.Len(t, doc.Warnings(), 1)
	assert.ErrorContains(t, doc.Warnings()[0], "::placeholder does not take width")
}

func TestASheetInGoKeepsItsNameOnceChanged(t *testing.T) {
	t.Parallel()
	item := ui.Div(ui.Class("item"))
	doc := ui.NewDocument(ui.Defaults(html.Defaults()), ui.Styles(widthOf(selector.Class("item"), 20)))
	doc.Body().Append(item)

	embercss.SetMedia(doc.StyleSheets()[0], "(min-width: 1px)")
	doc.Layout(geom.V2(400, 300))

	matched := embercss.MatchedRules(doc, item)
	require.NotEmpty(t, matched)
	assert.Equal(t, "set", matched[0].Sheet.Name)
}

func TestASheetInGoGivenATextIsThatText(t *testing.T) {
	t.Parallel()
	doc := ui.NewDocument(ui.Defaults(html.Defaults()), ui.Styles(widthOf(selector.Class("item"), 20)))
	sheet := doc.StyleSheets()[0]

	embercss.Replace(sheet, "/* wide */ .item{width:40px}")

	assert.Equal(t, "/* wide */ .item{width:40px}", embercss.Text(sheet))
}
