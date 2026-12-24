package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/internal/agent"
)

// hintedText is what the hints of n declare, by longhand.
func hintedText(n *dom.Node) map[string]string {
	text := map[string]string{}
	for _, d := range hints(n) {
		text[d.Name] = d.Value
	}

	return text
}

// fourSides is value for a longhand of each side, such as border-top-width.
func fourSides(what, value string) map[string]string {
	text := map[string]string{}
	for _, side := range []string{"top", "right", "bottom", "left"} {
		text["border-"+side+"-"+what] = value
	}

	return text
}

func together(texts ...map[string]string) map[string]string {
	all := map[string]string{}
	for _, text := range texts {
		for name, value := range text {
			all[name] = value
		}
	}

	return all
}

func TestATableSaysItsOwnBorder(t *testing.T) {
	t.Parallel()

	above := map[string]string{
		"border-top-style": "solid", "border-right-style": "hidden",
		"border-bottom-style": "hidden", "border-left-style": "hidden",
	}
	collapsed := map[string]string{"border-collapse": "collapse"}
	red := fourSides("color", "rgb(255, 0, 0)")
	outset := fourSides("style", "outset")
	solid := fourSides("style", "solid")
	hidden := fourSides("style", "hidden")

	tests := map[string]struct {
		attributes []string
		want       map[string]string
	}{
		"no border":              {nil, map[string]string{}},
		"a border with no width": {[]string{"border", ""}, together(fourSides("width", "1px"), outset)},
		"a border of 0":          {[]string{"border", "0"}, fourSides("width", "0px")},
		"a wide one":             {[]string{"border", "12px"}, together(fourSides("width", "12px"), outset)},
		"a coloured one": {
			[]string{"border", "2", "bordercolor", "red"},
			together(fourSides("width", "2px"), solid, red),
		},
		"one of no colour":         {[]string{"border", "2", "bordercolor", ""}, together(fourSides("width", "2px"), solid)},
		"a frame":                  {[]string{"frame", "ABOVE"}, together(fourSides("width", "1px"), above)},
		"a frame of no word":       {[]string{"frame", "round"}, map[string]string{}},
		"a frame after its border": {[]string{"border", "5", "frame", "above"}, together(fourSides("width", "1px"), above)},
		"a border after its frame": {[]string{"frame", "above", "border", "5"}, together(fourSides("width", "5px"), above)},
		"rules":                    {[]string{"rules", "rows"}, together(hidden, collapsed)},
		"rules with a colour":      {[]string{"rules", "all", "bordercolor", "red"}, together(red, collapsed)},
		"rules of no word":         {[]string{"rules", "some"}, map[string]string{}},
		"room between its cells":   {[]string{"cellspacing", " 4 "}, map[string]string{"border-spacing": "4px"}},
		"room of no whole number":  {[]string{"cellspacing", "4px"}, map[string]string{}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			table := attrs(el(dom.Table, ""), test.attributes...)

			assert.Equal(t, test.want, hintedText(table))
		})
	}
}

func TestATableSaysTheBordersOfItsCells(t *testing.T) {
	t.Parallel()

	inherited := fourSides("color", "inherit")
	thin := fourSides("width", "1px")
	rows := map[string]string{
		"border-top-width": "1px", "border-top-style": "solid",
		"border-bottom-width": "1px", "border-bottom-style": "solid",
	}
	columns := map[string]string{
		"border-left-width": "1px", "border-left-style": "solid",
		"border-right-width": "1px", "border-right-style": "solid",
	}
	padded := map[string]string{
		"padding-top": "3px", "padding-right": "3px", "padding-bottom": "3px", "padding-left": "3px",
	}

	tests := map[string]struct {
		attributes []string
		want       map[string]string
	}{
		"no border":     {nil, map[string]string{}},
		"a border":      {[]string{"border", ""}, together(thin, fourSides("style", "inset"), inherited)},
		"a border of 0": {[]string{"border", "0"}, map[string]string{}},
		"a coloured one": {
			[]string{"border", "9", "bordercolor", "x"},
			together(thin, fourSides("style", "solid"), inherited),
		},
		"rules everywhere":      {[]string{"rules", "all"}, together(thin, fourSides("style", "solid"), inherited)},
		"rules between rows":    {[]string{"rules", "rows", "border", "1"}, together(rows, inherited)},
		"rules between columns": {[]string{"rules", "cols"}, together(columns, inherited)},
		"rules between groups":  {[]string{"rules", "groups", "border", "1"}, map[string]string{}},
		"no rules":              {[]string{"rules", "none", "border", "1"}, map[string]string{}},
		"a frame":               {[]string{"frame", "box"}, map[string]string{}},
		"room in its cells":     {[]string{"cellpadding", "3"}, padded},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cell := el(dom.Td, "")
			table := attrs(el(dom.Table, ""), test.attributes...)
			with(table, with(el(dom.Tbody, ""), with(el(dom.Tr, ""), cell)))

			assert.Equal(t, test.want, hintedText(cell))
		})
	}
}

func TestRulesBetweenGroupsAreTheirBorders(t *testing.T) {
	t.Parallel()

	rows, columns := el(dom.Tbody, ""), el(dom.Colgroup, "")
	with(attrs(el(dom.Table, ""), "rules", "groups"), columns, rows)

	assert.Equal(t, map[string]string{
		"border-top-width": "1px", "border-top-style": "solid", "border-top-color": "currentcolor",
		"border-bottom-width": "1px", "border-bottom-style": "solid", "border-bottom-color": "currentcolor",
	}, hintedText(rows))
	assert.Equal(t, map[string]string{
		"border-left-width": "1px", "border-left-style": "solid", "border-left-color": "currentcolor",
		"border-right-width": "1px", "border-right-style": "solid", "border-right-color": "currentcolor",
	}, hintedText(columns))
}

func TestACellIsHintedByTheNearestTable(t *testing.T) {
	inner, outer := el(dom.Td, ""), el(dom.Td, "")
	nested := attrs(el(dom.Table, ""), "border", "1", "rules", "cols")
	with(nested, with(el(dom.Tbody, ""), with(el(dom.Tr, ""), inner)))
	with(outer, nested)
	table := attrs(el(dom.Table, ""), "border", "1", "cellpadding", "7")
	root := page(with(table, with(el(dom.Tbody, ""), with(el(dom.Tr, ""), outer))))
	styles := NewTransitions()
	styles.Compute(root, nil)

	assert.Equal(t, computed.BorderInset, styleOf(outer).BorderStyle.Top)
	assert.Equal(t, computed.BorderNone, styleOf(inner).BorderStyle.Top)
	assert.Equal(t, computed.BorderSolid, styleOf(inner).BorderStyle.Left)

	table.SetAttr("rules", "rows")
	styles.Compute(root, nil)

	assert.Equal(t, computed.BorderSolid, styleOf(outer).BorderStyle.Top)
	assert.Equal(t, computed.BorderNone, styleOf(outer).BorderStyle.Left)
	assert.Equal(t, computed.BorderNone, styleOf(inner).BorderStyle.Top, "the nested table's cells keep its own rules")
}

func TestNoHintReadsMoreThanItsKeyHolds(t *testing.T) {
	for _, hint := range agent.Hints() {
		assert.NotEmpty(t, hint.Attributes, hint.Elements)
		assert.LessOrEqual(t, len(hint.Attributes), rules.HintAttributes, hint.Attributes)
	}
}

func TestTheTablesAttributesThatHintWhatIsInside(t *testing.T) {
	read := map[string]bool{}
	for _, hint := range agent.Hints() {
		if hint.From != rules.TableAttributes {
			continue
		}
		for _, attribute := range hint.Attributes {
			read[attribute] = true
		}
	}

	want := map[string]bool{"border": true, "bordercolor": true, "cellpadding": true, "rules": true}
	assert.Equal(t, want, read)
}
