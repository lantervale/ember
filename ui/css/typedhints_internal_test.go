package css

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/internal/agent"
	"github.com/lantervale/ember/ui/style"
)

// hints are what the attributes of n declare by the default look.
func hints(n *dom.Node) []*Declaration {
	return appendHints(nil, n, defaultHintings(), nil)
}

func defaultHintings() []*hinting {
	return hintingsOf([]*Sheet{userAgent()})
}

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
		"a floated picture":     {dom.Img, "align", "left", []string{"float: left", "vertical-align: top"}},
		"a picture on its line": {dom.Img, "align", "middle", []string{"vertical-align: -webkit-baseline-middle"}},
		"a floated frame":       {dom.Iframe, "align", "right", []string{"float: right", "vertical-align: top"}},
		"a centred table":       {dom.Table, "align", "center", []string{"margin-left: auto", "margin-right: auto"}},
		"a floated table":       {dom.Table, "align", "right", []string{"float: right"}},
		"a line at the left":    {dom.Hr, "align", "left", []string{"margin-left: 0px", "margin-right: auto"}},
		"a line of no side":     {dom.Hr, "align", "", []string{"margin-left: auto", "margin-right: auto"}},
		"a break below floats":  {dom.Br, "clear", "all", []string{"clear: both"}},
		"a line of a colour": {dom.Hr, "color", "red", []string{
			"border-top-style: solid", "border-right-style: solid", "border-bottom-style: solid", "border-left-style: solid",
			"border-top-color: rgb(255, 0, 0)", "border-right-color: rgb(255, 0, 0)",
			"border-bottom-color: rgb(255, 0, 0)", "border-left-color: rgb(255, 0, 0)",
			"background-color: rgb(255, 0, 0)",
		}},
		"a thick line":              {dom.Hr, "size", "6", []string{"height: 4px"}},
		"a line of one pixel":       {dom.Hr, "size", "1", []string{"border-bottom-width: 0px"}},
		"a line of no size":         {dom.Hr, "size", "x", []string{"border-bottom-width: 0px"}},
		"a font's size":             {dom.Font, "size", "7", []string{"font-size: xxx-large"}},
		"a font's size out of them": {dom.Font, "size", "0", []string{"font-size: x-small"}},
		"a font one step larger":    {dom.Font, "size", " +1", []string{"font-size: large"}},
		"a font two steps smaller":  {dom.Font, "size", "-2", []string{"font-size: x-small"}},
		"a font of no size":         {dom.Font, "size", "+ 1", nil},
		"a font's faces":            {dom.Font, "face", "Go  Mono,,monospace", []string{`font-family: "Go Mono", monospace`}},
		"a face of its parent":      {dom.Font, "face", "Inherit", []string{"font-family: inherit"}},
		"a face no list takes":      {dom.Font, "face", "Go, inherit", nil},
		"a face that is a number":   {dom.Font, "face", "-1", nil},
		"no face":                   {dom.Font, "face", " , ", nil},
		"a list's letters":          {dom.Ol, "type", "A", []string{"list-style-type: upper-alpha"}},
		"a numbered list's bullet":  {dom.Ol, "type", "disc", nil},
		"a list's bullet":           {dom.Ul, "type", "SQUARE", []string{"list-style-type: square"}},
		"a list's number":           {dom.Ul, "type", "1", nil},
		"an item's number":          {dom.Li, "type", "i", []string{"list-style-type: lower-roman"}},
		"an item's bullet":          {dom.Li, "type", "None", []string{"list-style-type: none"}},
		"a picture's border": {dom.Img, "border", "2", []string{
			"border-top-width: 2px", "border-right-width: 2px", "border-bottom-width: 2px", "border-left-width: 2px",
			"border-top-style: solid", "border-right-style: solid", "border-bottom-style: solid", "border-left-style: solid",
		}},
		"a picture of no border":        {dom.Img, "border", "", nil},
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

// A colour of the line wins over its noshade, whichever is written first.
func TestALinesColourWinsOverItsNoshade(t *testing.T) {
	shaded := attrs(el(dom.Hr, ""), "noshade", "")
	coloured := attrs(el(dom.Hr, ""), "noshade", "", "color", "red")
	unreadable := attrs(el(dom.Hr, ""), "noshade", "", "color", "transparent")
	Compute(page(shaded, coloured, unreadable), nil)

	assert.Equal(t, hex("#808080"), styleOf(shaded).Background)
	assert.Equal(t, hex("#f00"), styleOf(coloured).Background)
	assert.Equal(t, hex("#808080"), styleOf(unreadable).Background)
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
	hint := defaultHintings()[0].byTag[dom.Td][0]
	require.Equal(t, []string{"bgcolor"}, hint.Attributes)

	var kept keptHints
	colour := func(value string) {
		cell := attrs(el(dom.Td, ""), "bgcolor", value)
		key, written := readOn(cell, hint)
		require.True(t, written)
		kept.of(key)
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
	hintings := defaultHintings()
	var kept keptHints
	list := appendHints(nil, cell, hintings, &kept)
	require.Len(t, list, 10, "a colour, a picture, two lines of two longhands and four colours")

	allocated := testing.AllocsPerRun(100, func() {
		list = appendHints(list[:0], cell, hintings, &kept)
	})

	assert.Zero(t, allocated)
}

func TestTheHintsOfALaterSheetComeAfter(t *testing.T) {
	width := func(pixels float64) rules.Hint {
		return rules.Hint{
			Elements:   []string{"td"},
			Attributes: []string{"wide"},
			Declares: func([]rules.Attribute) []Declaration {
				return []Declaration{style.Width(style.Px(pixels))}
			},
		}
	}
	first, _ := Prepare(rules.Hinted(style.Sheet("first"), width(10)))
	second, _ := Prepare(rules.Hinted(style.Sheet("second"), width(20)))
	hintings := hintingsOf([]*Sheet{first, {}, second})
	cell := attrs(el(dom.Td, ""), "wide", "")

	var kept keptHints
	var got []string
	for _, d := range appendHints(nil, cell, hintings, &kept) {
		got = append(got, declarationText(d))
	}

	assert.Len(t, hintings, 2, "a sheet of no hint is left out")
	assert.Equal(t, []string{"width: 10px", "width: 20px"}, got, "one attribute read by two hints, each kept as its own")
}

// A keyframe is worked out with the element's hints.
func TestAKeyframesEmIsTheFontSizeTheElementsAttributeHints(t *testing.T) {
	font := attrs(el(dom.Font, "", "d"), "size", "7")
	root := page(font)
	sheets := []*Sheet{sheet(t, `
.d { display: block; animation: grow 1s linear paused; animation-delay: -0.5s; }
@keyframes grow { from { text-indent: 2em; } to { text-indent: 2em; } }`)}
	NewTransitions().Compute(root, sheets)

	size := shown(font).Font.Size
	assert.Greater(t, size, float32(40), "size=7 is xxx-large")
	assert.InDelta(t, 2*size, shown(font).TextIndent.Px, 0.01)
}
