package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// inspected are a table's cell with two attributes that style, and a paragraph
// under a rule written in Go.
func inspected(t *testing.T) (*cascade.Transitions, *dom.Node, *dom.Node) {
	t.Helper()
	cell := attrs(el(dom.Td, ""), "width", "120", "bgcolor", "#ff0000")
	table := with(el(dom.Table, ""), cell)
	paragraph := el(dom.P, "")
	written := style.Rule(selector.Tag("p"),
		style.FontSize(style.Em(2)),
		style.FontFamily([]string{"Go Mono", "monospace"}),
		style.Color(style.Inherit),
		style.PaddingTop(&style.Late[style.Size]{
			For: func(style.Element) (style.Value[style.Size], bool) {
				return style.Value[style.Size]{Specified: style.Em(1)}, true
			},
		}),
	)
	inGo, warns := cascade.SheetOf("go.css", written)
	require.Empty(t, warns)

	tr := cascade.NewTransitions()
	tr.Compute(page(table, paragraph), []*Sheet{inGo})

	return tr, cell, paragraph
}

// A page's script reads the computed value of what was written in Go, an attribute
// or a rule, as it does of a sheet's text.
func TestAScriptReadsTheComputedValueOfWhatIsWrittenInGo(t *testing.T) {
	tr, cell, paragraph := inspected(t)

	tests := []struct {
		node *dom.Node
		name string
		want string
	}{
		{cell, "width", "120px"},
		{cell, "background-color", "#ff0000"},
		{paragraph, "font-size", "32px"},
		{paragraph, "font-family", `"Go Mono", monospace`},
		{paragraph, "color", "#000000"},
		{paragraph, "padding-top", "32px"},
	}
	for _, test := range tests {
		got, _ := Inspect(tr.Element(test.node)).ComputedValue(test.name)

		assert.Equal(t, test.want, got, test.name)
	}
}

// What a copy takes of an element's rules has the values written in Go.
func TestACopyTakesTheValuesOfARuleWrittenInGo(t *testing.T) {
	tr, _, paragraph := inspected(t)

	declared, _ := tr.Declared(paragraph)

	values := map[string]string{}
	for _, d := range DeclaredOf(declared) {
		values[d.Name] = d.Value
	}
	assert.Equal(t, "2em", values["font-size"])
	assert.Equal(t, "inherit", values["color"])
}

// The longhands of a declaration written in Go are given to a script with its value.
func TestADeclarationWrittenInGoHasASpecifiedValue(t *testing.T) {
	size := style.FontSize(style.Em(2))

	assert.Equal(t, "2em", SpecifiedOf(size))
	assert.Equal(t, []Longhand{{Name: "font-size", Value: "2em"}}, DeclaredLonghands(size))
}
