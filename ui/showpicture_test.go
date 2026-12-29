package ui_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// neutralPicture is an element of no known tag that shows a picture.
func neutralPicture(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{ui.ShowPicture()},
		args...,
	)

	return ui.Element("x-picture", given...)
}

// onEachPicture runs check on an img and on a neutral element given what it
// does: what one does, the other does.
func onEachPicture(t *testing.T, check func(t *testing.T, build liner)) {
	t.Helper()
	t.Run("img", func(t *testing.T) { check(t, html.Img) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralPicture) })
}

func gallery() ui.DocumentOption {
	return ui.Images(fstest.MapFS{
		"bow.png":  {Data: pngOf(16, 12)},
		"wall.png": {Data: pngOf(40, 20)},
	})
}

func pictureSize(n *ui.Node) geom.Vec2 { return geom.V2(dom.BorderBoxOf(n).W, dom.BorderBoxOf(n).H) }

func TestAPictureTakesItsPicturesSizeAndKeepsItsRatio(t *testing.T) {
	onEachPicture(t, func(t *testing.T, build liner) {
		cases := map[string]struct {
			style string
			want  geom.Vec2
		}{
			"its own":       {want: geom.V2(40, 20)},
			"as a block":    {style: "display: block", want: geom.V2(40, 20)},
			"a width":       {style: "width: 80px", want: geom.V2(80, 40)},
			"a height":      {style: "height: 10px", want: geom.V2(20, 10)},
			"no wider than": {style: "max-width: 20px", want: geom.V2(20, 10)},
		}
		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				n := build(ui.Attr("src", "wall.png"), css.Style(c.style))
				l := liveDocWith(t, []ui.DocumentOption{gallery()}, html.Div(n))

				assert.Equal(t, c.want, pictureSize(n))
				assert.Empty(t, l.doc.Warnings())
			})
		}
	})
}

func TestAPictureFollowsItsSrc(t *testing.T) {
	onEachPicture(t, func(t *testing.T, build liner) {
		n := build(ui.Attr("src", "bow.png"))
		l := liveDocWith(t, []ui.DocumentOption{gallery()}, html.Div(n))
		assert.Equal(t, geom.V2(16, 12), pictureSize(n))

		n.SetAttr("src", "wall.png")
		l.frames(2)
		assert.Equal(t, geom.V2(40, 20), pictureSize(n))
	})
}

func TestAPictureChoosesFromItsSrcsetAndTheSourcesBeforeIt(t *testing.T) {
	onEachPicture(t, func(t *testing.T, build liner) {
		set := build(ui.Attr("srcset", "bow.png 1x"))
		sourced := build(ui.Attr("src", "bow.png"))
		narrow := build(ui.Attr("src", "bow.png"))
		liveDocWith(t, []ui.DocumentOption{gallery()},
			html.Div(set),
			html.Picture(html.Source(ui.Attr("srcset", "wall.png")), sourced),
			html.Picture(
				html.Source(ui.Attr("srcset", "wall.png"), ui.Attr("media", "(max-width: 10px)")),
				narrow,
			),
		)

		assert.Equal(t, geom.V2(16, 12), pictureSize(set))
		assert.Equal(t, geom.V2(40, 20), pictureSize(sourced))
		assert.Equal(t, geom.V2(16, 12), pictureSize(narrow), "a source whose media does not hold")
	})
}

func TestALazyPictureWaitsToBeNear(t *testing.T) {
	onEachPicture(t, func(t *testing.T, build liner) {
		near := build(ui.Attr("src", "wall.png"), ui.Attr("loading", "lazy"))
		far := build(ui.Attr("src", "bow.png"), ui.Attr("loading", "lazy"))
		liveDocWith(t, []ui.DocumentOption{gallery()},
			html.Div(near),
			html.Div(css.Style("height: 5000px")),
			html.Div(far),
		)

		assert.Equal(t, geom.V2(40, 20), pictureSize(near))
		assert.Equal(t, geom.V2(0, 0), pictureSize(far))
	})
}

func TestAPictureIsNamedByItsAlt(t *testing.T) {
	onEachPicture(t, func(t *testing.T, build liner) {
		named := build(ui.Attr("src", "bow.png"), ui.Attr("alt", "A bow"))
		known := build(ui.ID("wall"), ui.Attr("src", "wall.png"))
		silent := build(ui.Attr("src", "wall.png"), ui.Attr("alt", ""))
		l := liveDocWith(t, []ui.DocumentOption{gallery()}, named, known, silent)

		bow := recordedAs(t, l, "a-bow")
		assert.Equal(t, automation.RoleLabel, bow.Role)
		assert.Equal(t, "A bow", bow.Label)
		recordedAs(t, l, "wall")
		assert.Len(t, l.roles(automation.RoleLabel), 2, "one with neither alt nor id is not recorded")
	})
}

func TestAPictureNotFoundTakesTheSizeOfItsAlt(t *testing.T) {
	onEachPicture(t, func(t *testing.T, build liner) {
		bare := build(ui.Attr("src", "gone.png"))
		words := build(ui.Attr("src", "gone.png"), ui.Attr("alt", "The missing map"))
		empty := build(ui.Attr("src", "gone.png"), ui.Attr("alt", ""))
		l := liveDocWith(t, []ui.DocumentOption{gallery()}, html.Div(bare), html.Div(words), html.Div(empty))

		assert.Equal(t, geom.V2(16, 16), pictureSize(bare), "the icon alone")
		assert.Greater(t, l.doc.BorderBox(words).W, float32(60), "the icon and its words")
		assert.InDelta(t, 0, l.doc.BorderBox(empty).W, 0.01)
		assert.NotEmpty(t, l.doc.Warnings())
	})
}

func TestAPictureTakesNoFocusAndPassesItsClickOn(t *testing.T) {
	onEachPicture(t, func(t *testing.T, build liner) {
		n := build(ui.Attr("src", "wall.png"))
		button := html.Button(n)
		l := liveDocWith(t, []ui.DocumentOption{gallery()}, button)

		l.clickAt(n)
		assert.Equal(t, []*ui.Node{button}, l.clicks)

		l.doc.Focus(button)
		l.key(input.KeyTab)
		assert.False(t, l.doc.Focused(n))
	})
}

func TestShowPictureReadsBackAndHidesWhatIsInside(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(html.Img()), ui.BehaviourOf(neutralPicture()))
	assert.Equal(t, "picture", ui.BehaviourOf(neutralPicture()).String())

	block := html.Div(ui.Text("a block"))
	floated := html.Div(css.Style("float: left"), ui.Text("a float"))
	n := neutralPicture(ui.Attr("src", "wall.png"), ui.Text("behind the picture"), block, floated)
	words := n.Children()[0]
	l := liveDocWith(t, []ui.DocumentOption{gallery()}, html.Div(ui.Text("before "), n, ui.Text(" after")))

	assert.Equal(t, geom.V2(40, 20), pictureSize(n))
	assert.Empty(t, l.doc.TextRects(words, 0, 6))
	assert.Empty(t, l.doc.TextRects(block.Children()[0], 0, 5))
	assert.Empty(t, l.doc.TextRects(floated.Children()[0], 0, 5))
}

func TestTheWidthAndHeightAttributesSizeAnImgAlone(t *testing.T) {
	sides := []ui.Arg{ui.Attr("src", "wall.png"), ui.Attr("width", "80"), ui.Attr("height", "80")}
	img := html.Img(sides...)
	neutral := neutralPicture(sides...)
	liveDocWith(t, []ui.DocumentOption{gallery()}, html.Div(img), html.Div(neutral))

	assert.Equal(t, geom.V2(80, 80), pictureSize(img))
	assert.Equal(t, geom.V2(40, 20), pictureSize(neutral), "they are HTML's hints, the tag's look")
}

func TestAPictureInAWordEndsWhatADoubleClickTakes(t *testing.T) {
	onEachPicture(t, func(t *testing.T, build liner) {
		p := html.P(ui.Text("lan"), build(css.Style("display: inline")), ui.Text("tern"))
		l := selectableDoc(t, "", p)
		first := p.Children()[0]
		l.doc.Select(ui.Position{Node: first, Offset: 1}, ui.Position{Node: first, Offset: 2})
		letter := l.doc.SelectionRects()[0]
		l.doc.ClearSelection()
		at := geom.V2(letter.X+0.5, letter.Y+letter.H/2)

		for range 2 {
			l.down(at)
			l.up()
		}

		assert.Equal(t, "lan", l.doc.Selection().Text)
	})
}

func TestAnImgGivenAnotherBehaviourShowsNoPicture(t *testing.T) {
	bare := html.Img(ui.Press(), ui.Attr("src", "wall.png"))
	pressed := html.Img(ui.Press(), ui.Attr("src", "wall.png"), css.Style("width: 30px; height: 30px"))
	l := liveDocWith(t, []ui.DocumentOption{gallery()}, html.Div(bare), html.Div(pressed))

	assert.Equal(t, ui.BehaviourOf(html.Button()), ui.BehaviourOf(pressed))
	assert.Equal(t, geom.V2(0, 0), pictureSize(bare), "no picture gives it a size")

	l.doc.Focus(pressed)
	l.key(input.KeyEnter)
	assert.Equal(t, []*ui.Node{pressed}, l.clicks)
}

func TestAPictureOnePressesIsAnImgInAnElementGivenPress(t *testing.T) {
	onEachPicture(t, func(t *testing.T, build liner) {
		n := build(ui.Attr("src", "wall.png"), ui.Attr("alt", "The wall"))
		card := ui.Element("x-card", ui.Press(), n)
		l := liveDocWith(t, []ui.DocumentOption{gallery()}, html.Div(card))
		assert.Equal(t, geom.V2(40, 20), pictureSize(n))

		l.clickAt(n)
		l.key(input.KeyEnter)
		assert.Equal(t, []*ui.Node{card, card}, l.clicks, "the click on the picture, then Enter")
	})
}

func TestNoAttributeTakesAnImgsPictureFromIt(t *testing.T) {
	attributes := map[string]string{
		"type":            "checkbox",
		"usemap":          "#map",
		"ismap":           "",
		"contenteditable": "true",
		"role":            "button",
		"tabindex":        "0",
		"popovertarget":   "menu",
	}
	for name, value := range attributes {
		t.Run(name, func(t *testing.T) {
			n := html.Img(ui.Attr("src", "wall.png"), ui.Attr(name, value))
			liveDocWith(t, []ui.DocumentOption{gallery()}, html.Div(n))

			assert.Equal(t, ui.BehaviourOf(html.Img()), ui.BehaviourOf(n))
			assert.Equal(t, geom.V2(40, 20), pictureSize(n))
		})
	}
}
