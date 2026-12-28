// Animated pictures: a GIF of a dot going round, and three buttons that say how the
// Document plays it. The reader's setting is ui.AnimatedPictures, changed while the
// picture shows with doc.SetAnimatedPictures.
//
//	go run ./examples/64-animated-pictures
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"testing/fstest"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func main() {
	win := platform.NewWindow(
		platform.Title("ember · animated pictures"),
		platform.Size(480, 300),
		platform.FixedSize(),
	)
	screen := newScreen()
	win.Add(screen.doc)

	ember.New().
		AddEntities(win).
		MustRun()
}

// dot is a GIF of four frames, a white dot at each corner of a square in turn, that
// plays for ever.
func dot() []byte {
	palette := color.Palette{
		color.RGBA{R: 0x20, G: 0x20, B: 0x28, A: 0xff},
		color.White,
	}
	corners := []image.Point{{8, 8}, {40, 8}, {40, 40}, {8, 40}}

	movie := &gif.GIF{LoopCount: 0}
	for _, corner := range corners {
		frame := image.NewPaletted(image.Rect(0, 0, 56, 56), palette)
		for y := corner.Y; y < corner.Y+8; y++ {
			for x := corner.X; x < corner.X+8; x++ {
				frame.SetColorIndex(x, y, 1)
			}
		}
		movie.Image = append(movie.Image, frame)
		movie.Delay = append(movie.Delay, 25)
	}

	var written bytes.Buffer
	if err := gif.EncodeAll(&written, movie); err != nil {
		panic(err)
	}

	return written.Bytes()
}

func page() style.Stylesheet {
	whole := style.Rule(
		selector.Tag("html"),
		style.Height(style.Percent(100)),
	).Also(selector.Tag("body"))

	centred := style.Rule(
		selector.Tag("body"),
		style.CenterChildren(),
	)

	return style.Sheet(
		"page",
		whole,
		centred,
	)
}

// screen is the Document, and the label that says how it plays its pictures now.
type screen struct {
	doc    *ui.Document
	status *ui.Node
}

func newScreen() *screen {
	files := fstest.MapFS{"dot.gif": {Data: dot()}}
	doc := kit.NewDocument(
		ui.Images(files),
		ui.Styles(page()),
	)

	s := &screen{doc: doc}
	s.status = kit.Label("Playing normally")

	picture := html.Img(
		ui.Attr("src", "dot.gif"),
		ui.Attr("alt", "A dot going round a square"),
		ui.Styled(
			style.Width(style.Px(168)),
			style.ImageRendering(style.ImageRenderingPixelated),
		),
	)
	buttons := kit.Row(
		kit.Gap(8),
		kit.Button("Normally", ui.ID("normally"), ui.OnClick(s.play(ui.PlayNormally, "Playing normally"))),
		kit.Button("Once", ui.ID("once"), ui.OnClick(s.play(ui.PlayOnce, "Played once, resting on the last frame"))),
		kit.Button("Never", ui.ID("never"), ui.OnClick(s.play(ui.PlayNever, "Never moves: the first frame"))),
	)
	column := kit.Column(kit.Gap(16), picture, buttons, s.status)
	doc.Body().Append(kit.Panel(kit.Padding(24), column))

	return s
}

// play is what a button does: the Document plays its pictures as play says, from the next
// frame, those already shown included.
func (s *screen) play(play ui.PicturePlay, said string) func() {
	return func() {
		s.doc.SetAnimatedPictures(play)
		s.status.SetText(said)
	}
}
