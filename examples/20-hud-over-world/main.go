// A HUD over the world: three walkers wander a meadow, each with its name
// and a health bar that follow it on screen, while the score stays in the
// window's top-right corner. Click a walker to hurt it.
//
//	go run ./examples/20-hud-over-world
package main

import (
	"embed"
	"log"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

//go:embed walker.png tiles.png
var files embed.FS

// page draws each tag as its name over a 48 × 6 bar, and keeps the score
// in the window's top-right corner.
func page() style.Stylesheet {
	tag := style.Rule(
		selector.Class("tag"),
		style.Display(style.DisplayFlex),
		style.FlexDirection(style.FlexColumn),
		style.AlignItems(style.AlignCenter),
		style.Gap(style.Px(2)),
		style.FontSize(style.Px(12)),
	)

	bar := style.Rule(
		selector.Class("tag").Child(selector.Class("kit-progress")),
		style.Width(style.Px(48)),
		style.Height(style.Px(6)),
	)

	score := style.Rule(
		selector.ID("score"),
		style.Position(style.PositionFixed),
		style.Right(style.Px(16)),
		style.Top(style.Px(12)),
		style.FontSize(style.Px(20)),
	)

	return style.Sheet(
		"page",
		tag,
		bar,
		score,
	)
}

func main() {
	win := platform.NewWindow(
		platform.Title("ember · HUD over the world"),
		platform.Size(640, 384),
		platform.FixedSize(),
	)
	sheet, err := twod.LoadTexture(files, "walker.png", twod.Pixelated())
	if err != nil {
		log.Fatal(err)
	}
	tiles, err := twod.LoadTexture(files, "tiles.png", twod.Pixelated())
	if err != nil {
		log.Fatal(err)
	}
	walkers := newWalkers(sheet)
	hud, score := newHUD(walkers)

	win.Add(newMeadow(tiles))
	for _, w := range walkers {
		win.Add(w.sprite)
	}
	win.Add(hud)

	ember.New().
		AddEntities(win).
		AddSystems(&Wander{walkers: walkers}, &Hit{walkers: walkers, mouse: win.Input(), score: score}).
		MustRun()
}

// newHUD is the Document over the meadow: the walkers' tags and the score.
func newHUD(walkers []*walker) (*ui.Document, *ui.Node) {
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(page()),
	)
	score := kit.Label("Hits 0", ui.ID("score"))
	for _, w := range walkers {
		doc.Body().Append(w.tag)
	}
	doc.Body().Append(score)
	return doc, score
}
