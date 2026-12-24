package css

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/agent"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestATypedHintDeclaresWhatItsAttributeSays(t *testing.T) {
	tests := map[string]struct {
		tag              dom.Tag
		attribute, value string
		want             []string
	}{
		"a cell's colour":               {dom.Td, "bgcolor", "RED", []string{"background-color: rgb(255, 0, 0)"}},
		"a colour of three digits":      {dom.Table, "bgcolor", "fff", []string{"background-color: rgb(15, 15, 15)"}},
		"no colour":                     {dom.Tr, "bgcolor", " ", nil},
		"a transparent one":             {dom.Tr, "bgcolor", "transparent", nil},
		"a picture":                     {dom.Body, "background", " a b.png ", []string{`background-image: url("a b.png")`}},
		"a picture of a quoted name":    {dom.Th, "background", `a".png`, []string{`background-image: url("a\".png")`}},
		"no picture":                    {dom.Th, "background", " ", nil},
		"the text of the page":          {dom.Body, "text", "navy", []string{"color: rgb(0, 0, 128)"}},
		"the text of a font":            {dom.Font, "color", "#0a0", []string{"color: rgb(0, 170, 0)"}},
		"on an element that has none":   {dom.Div, "bgcolor", "red", nil},
		"the text of another than body": {dom.Td, "text", "red", nil},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			n := dom.NewElement(test.tag)
			n.SetAttr(test.attribute, test.value)

			var got []string
			for _, d := range hints(n) {
				assert.Nil(t, d.Source(), "no text was read for it")
				got = append(got, declarationText(d))
			}

			assert.Equal(t, test.want, got)
		})
	}
}

func TestEveryTypedHintNamesElementsThatExist(t *testing.T) {
	for _, hint := range agent.Hints() {
		assert.NotEmpty(t, hint.Elements, hint.Attribute)
		for _, name := range hint.Elements {
			_, known := dom.TagNamed(name)
			assert.True(t, known, "%s on %s", hint.Attribute, name)
		}
	}
}

// The typed hints come before those still in text whatever the order they had:
// it counts only for a property both set.
func TestNoPropertyIsHintedBothTypedAndInText(t *testing.T) {
	written := map[string]string{
		"align": "center", "border": "1", "bordercolor": "red", "cellspacing": "1", "clear": "all", "color": "red",
		"face": "Go", "frame": "box", "height": "1", "hspace": "1", "noshade": "", "nowrap": "", "rules": "all",
		"size": "4", "type": "a", "valign": "top", "vspace": "1", "width": "1",
		"background": "a.png", "bgcolor": "red", "text": "red",
	}

	for tag := dom.TextTag + 1; tag < dom.Unknown; tag++ {
		n := dom.NewElement(tag)
		for name, value := range written {
			n.SetAttr(name, value)
		}

		typed := map[string]bool{}
		for _, d := range appendTypedHints(nil, n, nil) {
			typed[d.Name()] = true
		}

		inText := writtenHints(n, nil)
		for i := range inText {
			for _, name := range sets(&inText[i]) {
				assert.False(t, typed[name], "%s of %v", name, tag)
			}
		}
	}
}

func TestElementsOfOneTypedHintHoldOneStyle(t *testing.T) {
	first, second := attrs(el(dom.Td, ""), "bgcolor", "red"), attrs(el(dom.Td, ""), "bgcolor", "red")
	other := attrs(el(dom.Td, ""), "bgcolor", "blue")
	row := with(el(dom.Tr, ""), first, second, other)
	cachedPage(t, ``, with(el(dom.Table, ""), with(el(dom.Tbody, ""), row)))

	assert.Same(t, styleOf(first), styleOf(second))
	assert.NotSame(t, styleOf(first), styleOf(other))
	assert.Equal(t, hex("#f00"), styleOf(first).Background)
	assert.Equal(t, hex("#00f"), styleOf(other).Background)
}

func TestTheKeptHintsStartOverPastTheirCap(t *testing.T) {
	hint := hintsByTag()[dom.Td][0]
	require.Equal(t, "bgcolor", hint.Attribute)

	var kept keptHints
	for i := range inlineCap {
		kept.of(hint, strconv.Itoa(i))
	}
	assert.Len(t, kept.declared, inlineCap)

	kept.of(hint, "red")

	assert.Len(t, kept.declared, 1)
}

func TestAKeptHintAllocatesNothing(t *testing.T) {
	cell := attrs(el(dom.Td, ""), "bgcolor", "red", "background", "a.png")
	var kept keptHints
	list := appendTypedHints(nil, cell, &kept)
	require.Len(t, list, 2)

	allocated := testing.AllocsPerRun(100, func() {
		list = appendTypedHints(list[:0], cell, &kept)
	})

	assert.Zero(t, allocated)
}
