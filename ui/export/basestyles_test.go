package export_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/export"
	"github.com/lantervale/ember/ui/style"
)

// The page holds a control's base style once for all alike, its states with it, between the
// default look and the program's sheets.
func TestBaseStylesTravelBetweenTheDefaultLookAndTheSheets(t *testing.T) {
	t.Parallel()
	button := style.New(
		style.Width(style.Px(41)),
		style.When(
			style.Hovered,
			style.Width(style.Px(43)),
		),
	)
	hovered := html.Button(ui.BaseStyle(button))
	doc := usual.Document(css.CSS(".mine { width: 47px }"))
	doc.Body().Append(html.Button(ui.BaseStyle(button)), html.Button(ui.BaseStyle(button)), hovered)
	dom.SetState(hovered, dom.Hover, true)

	var page strings.Builder
	require.NoError(t, export.Write(&page, doc))
	written := page.String()

	assert.Equal(t, 1, strings.Count(written, "{ width: 41px }"))
	assert.Equal(t, 1, strings.Count(written, ":where(:is(:hover, [data-ember-hover])) { width: 43px }"))
	assert.Equal(t, 3, strings.Count(written, "<button data-ember-base=")+
		strings.Count(written, `<button data-ember-hover="" data-ember-base=`))
	look := strings.Index(written, "@layer ember-user-agent")
	defaults := strings.Index(written, "@layer ember-base-style")
	sheet := strings.Index(written, ".mine")
	assert.Less(t, look, defaults)
	assert.Less(t, defaults, sheet)
}

func TestTheConditionsOfABaseStyleTravelInTheirOrder(t *testing.T) {
	t.Parallel()
	cell := style.New(
		style.Width(style.Px(1)),
		style.When(
			style.FocusShown,
			style.Width(style.Px(2)),
		),
		style.When(
			style.Attribute("a:b", "c"),
			style.When(
				style.Even,
				style.Width(style.Px(3)),
			),
		),
	)
	doc := usual.Document()
	doc.Body().Append(html.Div(ui.BaseStyle(cell)))

	var page strings.Builder
	require.NoError(t, export.Write(&page, doc))

	_, rules, _ := strings.Cut(page.String(), "@layer ember-base-style {\n")
	rules, _, _ = strings.Cut(rules, "\n}\n")
	name := regexp.MustCompile(`\[data-ember-base="\w+"\]`)
	want := `N { width: 1px }
N:where(:is(:focus-visible, [data-ember-focus-visible])) { width: 2px }
N:where([a\:b="c"]):where(:nth-child(2n)) { width: 3px }`
	assert.Equal(t, want, name.ReplaceAllString(rules, "N"))
}

// A state the export does not know would be left out, and its part hold always.
func TestEveryStateABaseStyleAsksTravels(t *testing.T) {
	t.Parallel()
	for state, asked := range map[style.State]string{
		style.Hovered:    ":is(:hover, [data-ember-hover])",
		style.Pressed:    ":is(:active, [data-ember-active])",
		style.FocusShown: ":is(:focus-visible, [data-ember-focus-visible])",
		style.Focused:    ":is(:focus, [data-ember-focus])",
		style.Disabled:   ":is(:disabled, [data-ember-disabled])",
		style.Checked:    ":is(:checked, [data-ember-checked])",
	} {
		t.Run(asked, func(t *testing.T) {
			t.Parallel()
			asking := style.New(style.When(state, style.Width(style.Px(2))))
			doc := usual.Document()
			doc.Body().Append(html.Div(ui.BaseStyle(asking)))

			var page strings.Builder
			require.NoError(t, export.Write(&page, doc))

			assert.Contains(t, page.String(), "]:where("+asked+") { width: 2px }")
		})
	}
}

func TestAnElementOfHTMLGivenACheckIsWrittenAsItIsNow(t *testing.T) {
	t.Parallel()
	on, off := html.Div(ui.Check()), html.Div(ui.Check(), ui.Checked(true))
	doc := usual.Document()
	doc.Body().Append(on, off, html.Input(ui.Type("checkbox"), ui.Checked(true)))
	doc.SetChecked(on, true)
	doc.SetChecked(off, false)
	doc.Layout(geom.V2(200, 100))

	var page strings.Builder
	require.NoError(t, export.Write(&page, doc))

	assert.Equal(t, 1, strings.Count(page.String(), "data-ember-checked"), "the first alone")
}

func TestAVariableThatFollowsAnotherTravelsWithIt(t *testing.T) {
	t.Parallel()
	all := style.Custom("test-export-all", style.Hex("#0000ff"))
	mine := style.CustomFrom("test-export-mine", all)
	doc := usual.Document()
	doc.Body().Append(html.Div(ui.Styled(style.Color(style.Var(mine)))))

	var page strings.Builder
	require.NoError(t, export.Write(&page, doc))

	assert.Contains(t, page.String(), "color: var(--test-export-mine, var(--test-export-all))")
	assert.Contains(t, page.String(), `"name":"--test-export-mine","syntax":"*"`)
	assert.Contains(t, page.String(), `"name":"--test-export-all","syntax":"\u003ccolor\u003e"`)
}

func TestWhatABaseStyleAsksOfTheParentTravelsAsAChild(t *testing.T) {
	t.Parallel()
	cell := style.New(
		style.When(
			style.Parent(style.Attribute("a", "b")),
			style.When(
				style.First,
				style.Width(style.Px(1)),
			),
		),
		style.When(
			style.Parent(style.Parent(style.Hovered)),
			style.Width(style.Px(2)),
		),
	)
	doc := usual.Document()
	doc.Body().Append(html.Div(ui.BaseStyle(cell)))

	var page strings.Builder
	require.NoError(t, export.Write(&page, doc))

	_, rules, _ := strings.Cut(page.String(), "@layer ember-base-style {\n")
	rules, _, _ = strings.Cut(rules, "\n}\n")
	name := regexp.MustCompile(`\[data-ember-base="\w+"\]`)
	want := `N:where(:first-child):where(*:where([a="b"]) > *) { width: 1px }
N:where(*:where(*:where(:is(:hover, [data-ember-hover])) > *) > *) { width: 2px }`
	assert.Equal(t, want, name.ReplaceAllString(rules, "N"))
}

// A placeholder's settings travel as a rule: a base style's under the program's sheets, a
// field's own over them, as no style attribute can say them.
func TestAPlaceholdersStyleTravels(t *testing.T) {
	t.Parallel()
	faint := style.New(
		style.Placeholder(style.Color(style.Hex("#ff0000"))),
		style.When(
			style.Hovered,
			style.Placeholder(style.Color(style.Hex("#0000ff"))),
		),
	)
	doc := usual.Document()
	doc.Body().Append(
		html.Input(ui.Placeholder("Name"), ui.BaseStyle(faint)),
		html.Input(ui.Placeholder("Name"), ui.Styled(faint)),
	)

	var page strings.Builder
	require.NoError(t, export.Write(&page, doc))

	name := regexp.MustCompile(`"\w+"\]`)
	var travelled []string
	for line := range strings.Lines(page.String()) {
		if strings.HasPrefix(line, "[data-ember-") && strings.Contains(line, "::placeholder") {
			travelled = append(travelled, strings.TrimSpace(name.ReplaceAllString(line, "N]")))
		}
	}
	want := []string{
		`[data-ember-base=N]::placeholder { color: rgb(255, 0, 0) }`,
		`[data-ember-base=N]:where(:is(:hover, [data-ember-hover]))::placeholder { color: rgb(0, 0, 255) }`,
		`[data-ember-own-parts=N]::placeholder { color: rgb(255, 0, 0) !important }`,
		`[data-ember-own-parts=N]:where(:is(:hover, [data-ember-hover]))::placeholder { color: rgb(0, 0, 255) !important }`,
	}
	assert.Equal(t, want, travelled)
	_, body, _ := strings.Cut(page.String(), "<body")
	assert.NotContains(t, body, "style=", "the field itself is given nothing")
}
