// Fetching pictures: a Document whose pictures no file holds, and a fetcher of the program's own
// that is asked for each one. Three boxes, three requests: two the fetcher has a picture for, and
// one it has not, which lands as a warning and leaves its box as it was.
//
//	go run ./examples/65-fetching-pictures
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"
	"strings"
	"sync"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

func main() {
	win := platform.NewWindow(
		platform.Title("ember · fetching pictures"),
		platform.Size(480, 300),
		platform.FixedSize(),
	)
	screen := newScreen()
	win.Add(screen.doc)

	ember.New().
		AddEntities(win).
		AddSystems(screen).
		MustRun()
}

// tile is a small picture of checks, the one picture this program has to give.
func tile() []byte {
	picture := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			shade := color.RGBA{R: 0x8c, G: 0xc7, B: 0xf2, A: 0xff}
			if (x/4+y/4)%2 == 0 {
				shade = color.RGBA{R: 0x2a, G: 0x4a, B: 0x7a, A: 0xff}
			}
			picture.Set(x, y, shade)
		}
	}

	var written bytes.Buffer
	if err := png.Encode(&written, picture); err != nil {
		panic(err)
	}

	return written.Bytes()
}

// asked is what the fetcher was asked for, one line each, in the order the requests came.
type asked struct {
	mutex sync.Mutex
	lines []string
}

func (a *asked) add(line string) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.lines = append(a.lines, line)
}

func (a *asked) all() []string {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	return slices.Clone(a.lines)
}

func (a *asked) text() string {
	return strings.Join(a.all(), "\n")
}

// fetch is the ui.ImageFetcher. It runs off the frame, a few at a time, so it may take as long
// as it needs. It says what it was asked for. Beside the address it is told how a url() of a CSS
// sheet asks for the picture (modifiers): a program that fetches over a network heeds them, and one
// that reads its own files, as this one does, may pass over them. A url() written in Go says
// nothing of it, so for these boxes they are always empty.
func (a *asked) fetch(url string, modifiers ui.RequestModifiers) ([]byte, error) {
	line := url
	if modifiers.CrossOrigin == ui.CrossOriginAnonymous {
		line += " cross-origin(anonymous)"
	}
	a.add(line)

	held := map[string]bool{"tile.png": true, "wall.png": true}
	if !held[url] {
		return nil, fmt.Errorf("no picture %q", url)
	}

	return tile(), nil
}

// screen is the Document, the fetcher's record, and the label that shows it.
type screen struct {
	doc  *ui.Document
	seen *asked
	log  *ui.Node
}

func newScreen() *screen {
	seen := &asked{}
	doc := kit.NewDocument(
		ui.FetchImages(seen.fetch),
	)

	s := &screen{doc: doc, seen: seen, log: kit.Label("")}
	boxes := kit.Row(
		kit.Gap(12),
		box("plain", "tile.png"),
		box("wall", "wall.png"),
		box("missing", "missing.png"),
	)
	column := kit.Column(kit.Gap(16), boxes, kit.Label("Asked for:"), s.log)
	doc.Body().Append(kit.Panel(kit.Padding(24), column))

	return s
}

// Update shows what the fetcher has been asked, on the frame: the fetcher runs on other goroutines.
func (s *screen) Update(world.Frame) {
	s.log.SetText(s.seen.text())
}

// box is a square on a plain colour that shows the picture of address once it lands.
func box(id, address string) *ui.Node {
	return html.Div(
		ui.ID(id),
		ui.Styled(
			style.Width(style.Px(96)),
			style.Height(style.Px(96)),
			style.BackgroundColor(style.Hex("#3a3f4b")),
			style.BackgroundImage(style.Picture(address)),
			style.BackgroundSize(style.SizeOf(style.Px(24), style.Px(24))),
			style.ImageRendering(style.ImageRenderingPixelated),
		),
	)
}
