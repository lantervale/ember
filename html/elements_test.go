package html_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
)

func TestEachNameBuildsTheElementOfItsTag(t *testing.T) {
	constructors := map[string]func(...ui.Arg) *ui.Node{
		"a":          html.A,
		"abbr":       html.Abbr,
		"address":    html.Address,
		"article":    html.Article,
		"aside":      html.Aside,
		"b":          html.B,
		"bdi":        html.Bdi,
		"bdo":        html.Bdo,
		"big":        html.Big,
		"blockquote": html.Blockquote,
		"br":         html.Br,
		"button":     html.Button,
		"caption":    html.Caption,
		"center":     html.Center,
		"cite":       html.Cite,
		"code":       html.Code,
		"col":        html.Col,
		"colgroup":   html.Colgroup,
		"data":       html.Data,
		"dd":         html.Dd,
		"del":        html.Del,
		"details":    html.Details,
		"dfn":        html.Dfn,
		"dialog":     html.Dialog,
		"div":        html.Div,
		"dl":         html.Dl,
		"dt":         html.Dt,
		"em":         html.Em,
		"fieldset":   html.Fieldset,
		"figcaption": html.Figcaption,
		"figure":     html.Figure,
		"font":       html.Font,
		"footer":     html.Footer,
		"form":       html.Form,
		"h1":         html.H1,
		"h2":         html.H2,
		"h3":         html.H3,
		"h4":         html.H4,
		"h5":         html.H5,
		"h6":         html.H6,
		"header":     html.Header,
		"hgroup":     html.Hgroup,
		"hr":         html.Hr,
		"i":          html.I,
		"img":        html.Img,
		"input":      html.Input,
		"ins":        html.Ins,
		"kbd":        html.Kbd,
		"label":      html.Label,
		"legend":     html.Legend,
		"li":         html.Li,
		"main":       html.Main,
		"mark":       html.Mark,
		"menu":       html.Menu,
		"meter":      html.Meter,
		"nav":        html.Nav,
		"ol":         html.Ol,
		"option":     html.Option,
		"p":          html.P,
		"picture":    html.Picture,
		"pre":        html.Pre,
		"progress":   html.Progress,
		"q":          html.Q,
		"rb":         html.Rb,
		"rp":         html.Rp,
		"rt":         html.Rt,
		"rtc":        html.Rtc,
		"ruby":       html.Ruby,
		"s":          html.S,
		"samp":       html.Samp,
		"search":     html.Search,
		"section":    html.Section,
		"select":     html.Select,
		"small":      html.Small,
		"source":     html.Source,
		"span":       html.Span,
		"strong":     html.Strong,
		"sub":        html.Sub,
		"summary":    html.Summary,
		"sup":        html.Sup,
		"table":      html.Table,
		"tbody":      html.Tbody,
		"td":         html.Td,
		"textarea":   html.Textarea,
		"tfoot":      html.Tfoot,
		"th":         html.Th,
		"thead":      html.Thead,
		"time":       html.Time,
		"tr":         html.Tr,
		"u":          html.U,
		"ul":         html.Ul,
		"var":        html.Var,
	}

	for tag, build := range constructors {
		n := build(ui.ID("it"), ui.Class("one", "two"))

		assert.Equal(t, tag, n.TagName())
		assert.Equal(t, "it", n.ID())
		classes, _ := n.Attr("class")
		assert.Equal(t, "one two", classes)
	}
}

func TestAnOptgroupHasItsLabel(t *testing.T) {
	n := html.Optgroup("Magic", html.Option(ui.Text("Wand")))

	label, _ := n.Attr("label")
	assert.Equal(t, "optgroup", n.TagName())
	assert.Equal(t, "Magic", label)
	assert.Len(t, n.Children(), 1)
}

func TestAnSvgHoldsItsMarkup(t *testing.T) {
	n := html.Svg(`<circle r="4"/>`, ui.Class("dot"))

	picture, ok := ui.PictureOf(n)
	assert.Equal(t, "svg", n.TagName())
	assert.True(t, ok)
	assert.Contains(t, picture, "circle")
}

func TestACanvasIsDrawnByTheProgram(t *testing.T) {
	drawn := 0
	n := html.Canvas(func(*twod.Canvas) { drawn++ })
	doc := ui.NewDocument(ui.Defaults(html.Defaults()))
	doc.Body().Append(n)

	show(doc)

	assert.Equal(t, "canvas", n.TagName())
	assert.Equal(t, 1, drawn)
}

func TestAnIframeDrawsTheDocumentItIsGiven(t *testing.T) {
	drawn := 0
	child := ui.NewDocument(ui.Defaults(html.Defaults()))
	child.Body().Append(html.Canvas(func(*twod.Canvas) { drawn++ }))
	n := html.Iframe(child)
	doc := ui.NewDocument(ui.Defaults(html.Defaults()))
	doc.Body().Append(n)

	show(doc)

	require.Same(t, child, doc.Frame(n))
	assert.Equal(t, "iframe", n.TagName())
	assert.Equal(t, 1, drawn)
}

// show runs the first frame of a window that holds doc.
func show(doc *ui.Document) {
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)

	w.RunFrames(1)
}
