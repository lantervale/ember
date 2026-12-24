package css

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/internal/agent"
)

func TestATypedHintDeclaresWhatItsAttributeSays(t *testing.T) {
	tests := map[string]struct {
		tag              dom.Tag
		attribute, value string
		want             []string
	}{
		"a cell's colour":              {dom.Td, "bgcolor", "RED", []string{"background-color: rgb(255, 0, 0)"}},
		"a colour of three digits":     {dom.Table, "bgcolor", "fff", []string{"background-color: rgb(15, 15, 15)"}},
		"no colour":                    {dom.Tr, "bgcolor", " ", nil},
		"a transparent one":            {dom.Tr, "bgcolor", "transparent", nil},
		"a picture":                    {dom.Body, "background", " a b.png ", []string{`background-image: url("a b.png")`}},
		"a picture of a quoted name":   {dom.Th, "background", `a".png`, []string{`background-image: url("a\".png")`}},
		"no picture":                   {dom.Th, "background", " ", nil},
		"the text of the page":         {dom.Body, "text", "navy", []string{"color: rgb(0, 0, 128)"}},
		"the text of a font":           {dom.Font, "color", "#0a0", []string{"color: rgb(0, 170, 0)"}},
		"a picture's width":            {dom.Img, "width", "0", []string{"width: 0px"}},
		"room beside a picture":        {dom.Img, "hspace", "4", []string{"margin-left: 4px", "margin-right: 4px"}},
		"room above and below it":      {dom.Img, "vspace", "10%", []string{"margin-top: 10%", "margin-bottom: 10%"}},
		"a frame's height":             {dom.Iframe, "height", "150px", []string{"height: 150px"}},
		"a drawing's width":            {dom.Svg, "width", "2em", []string{"width: 2em"}},
		"a cell's width":               {dom.Td, "width", "12.5%", []string{"width: 12.5%"}},
		"a cell's width of 0":          {dom.Td, "width", "0", nil},
		"a row's height":               {dom.Tr, "height", "20", []string{"height: 20px"}},
		"a row group's height":         {dom.Tbody, "height", "20", nil},
		"a line of no pixel":           {dom.Hr, "width", "0", []string{"width: 1px"}},
		"a block's lines":              {dom.P, "align", " Center ", []string{"text-align: -webkit-center"}},
		"a cell's lines":               {dom.Td, "align", "justify", []string{"text-align: justify"}},
		"an element ember has no name": {dom.Unknown, "align", "right", []string{"text-align: -webkit-right"}},
		"no alignment":                 {dom.Div, "align", "char", nil},
		"a cell's place":               {dom.Td, "valign", "TOP", []string{"vertical-align: top"}},
		"a cell that does not wrap": {dom.Th, "nowrap", "", []string{
			"white-space-collapse: collapse", "text-wrap-mode: nowrap", "white-space-trim: none",
		}},
		"a floated picture":             {dom.Img, "align", "left", []string{"float: left", "vertical-align: top"}},
		"a picture on its line":         {dom.Img, "align", "middle", []string{"vertical-align: -webkit-baseline-middle"}},
		"a floated frame":               {dom.Iframe, "align", "right", []string{"float: right", "vertical-align: top"}},
		"a centred table":               {dom.Table, "align", "center", []string{"margin-left: auto", "margin-right: auto"}},
		"a floated table":               {dom.Table, "align", "right", []string{"float: right"}},
		"a line at the left":            {dom.Hr, "align", "left", []string{"margin-left: 0px", "margin-right: auto"}},
		"a line of no side":             {dom.Hr, "align", "", []string{"margin-left: auto", "margin-right: auto"}},
		"a break below floats":          {dom.Br, "clear", "all", []string{"clear: both"}},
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

func TestAPictureIsHintedByTheSourceItChose(t *testing.T) {
	img := attrs(el(dom.Img, ""), "width", "10", "height", "20", "hspace", "3")
	source := attrs(el(dom.Source, ""), "width", "40", "hspace", "9")
	dom.Choose(img, "a.png", 1, source)

	got := map[string]string{}
	for _, d := range hints(img) {
		got[d.Name()] = declaredValue(d)
	}

	want := map[string]string{"width": "40px", "margin-left": "3px", "margin-right": "3px"}
	assert.Equal(t, want, got, "a source with a width gives both sizes, and nothing else")
}

func TestAPictureWithNoAttributeTakesItsSourcesSize(t *testing.T) {
	img := el(dom.Img, "")
	dom.Choose(img, "a.png", 1, attrs(el(dom.Source, ""), "height", "40"))

	declared := hints(img)

	require.Len(t, declared, 1)
	assert.Equal(t, "height: 40px", declarationText(declared[0]))
}

func TestEveryTypedHintNamesElementsThatExist(t *testing.T) {
	for _, hint := range agent.Hints() {
		assert.NotEmpty(t, hint.Elements, hint.Attributes)
		for _, name := range hint.Elements {
			_, known := dom.TagNamed(name)
			assert.True(t, known || name == rules.OtherElements, "%s on %s", hint.Attributes, name)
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
	require.Equal(t, []string{"bgcolor"}, hint.Attributes)

	var kept keptHints
	colour := func(value string) {
		cell := attrs(el(dom.Td, ""), "bgcolor", value)
		key, written := hint.readOn(cell)
		require.True(t, written)
		kept.of(hint, key)
	}
	for i := range inlineCap {
		colour(strconv.Itoa(i))
	}
	assert.Len(t, kept.declared, inlineCap)

	colour("red")

	assert.Len(t, kept.declared, 1)
}

func TestAKeptHintAllocatesNothing(t *testing.T) {
	cell := attrs(el(dom.Td, ""), "bgcolor", "red", "background", "a.png")
	table := attrs(el(dom.Table, ""), "border", "1", "bordercolor", "red", "rules", "rows")
	with(table, with(el(dom.Tr, ""), cell))
	var kept keptHints
	list := appendTypedHints(nil, cell, &kept)
	require.Len(t, list, 10, "a colour, a picture, two lines of two longhands and four colours")

	allocated := testing.AllocsPerRun(100, func() {
		list = appendTypedHints(list[:0], cell, &kept)
	})

	assert.Zero(t, allocated)
}
