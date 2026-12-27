package main

import (
	"embed"
	"fmt"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/audio"
	_ "github.com/lantervale/ember/audio/wav"
	"github.com/lantervale/ember/collide"
	"github.com/lantervale/ember/collide/tiles"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/twod/light"
	"github.com/lantervale/ember/world"
)

//go:embed data
var data embed.FS

type game struct {
	win      *platform.Window
	world    *world.World
	hero     *twod.Sprite
	coins    []*twod.Sprite
	taken    int
	space    *collide.Space
	mixer    *audio.Mixer
	ping     *audio.Clip
	controls *input.Actions[Act]
	menu     *pauseMenu
}

func newGame() (*game, error) {
	g := &game{
		win:      platform.NewWindow(platform.Title("Lantern"), platform.Size(640, 384)),
		space:    collide.NewSpace(),
		mixer:    audio.NewMixer(),
		controls: newControls(),
	}

	var err error
	if g.ping, err = audio.Load(data, "data/coin.wav"); err != nil {
		return nil, err
	}

	level, err := twod.LoadTiled(data, "data/level.tmj", twod.PixelScale(2), tiles.Properties())
	if err != nil {
		return nil, err
	}

	floor := twod.NewLayer(0, light.Lit())
	things := twod.NewLayer(1, light.Lit())
	for _, layer := range level.Layers() {
		switch layer.Kind {
		case twod.TiledTiles:
			floor.Add(layer.TileMap())
			g.space.AddSolid(tiles.Of(layer.TileMap()))
		case twod.TiledObjects:
			if err = g.spawn(level, layer.Objects(), things); err != nil {
				return nil, err
			}
		case twod.TiledImage, twod.TiledGroup, twod.TiledMask:
			continue
		}
	}

	tileWidth, tileHeight := level.TilePixels()
	edges := geom.Rect{
		W: float32(level.Columns()*tileWidth) * level.Scale(),
		H: float32(level.Rows()*tileHeight) * level.Scale(),
	}
	eye := twod.NewCamera(
		twod.Follow(g.hero),
		twod.Bounds(edges),
		light.Ambient(color.RGB(0.08, 0.09, 0.16)),
		light.OccludersFrom(g.space),
	)
	g.win.Add(floor, things, eye)
	g.menu = newPauseMenu(g)
	g.win.Add(g.menu.doc)

	g.world = ember.New().
		AddEntities(g.win, g.mixer).
		AddSystems(collide.NewTracker(g.space), &walk{g}, &pause{g})

	return g, nil
}

func (g *game) spawn(level *twod.Tiled, objects []twod.TiledObject, things *twod.Layer) error {
	for _, o := range objects {
		switch o.Type {
		case "start":
			hero, err := newHero(geom.V2(o.Rect.X, o.Rect.Y).Scale(level.Scale()))
			if err != nil {
				return err
			}
			hero.Add(light.NewPoint(150, color.RGB(1, 0.75, 0.45), light.At(0, -4)))
			g.hero = hero
			things.Add(hero)
		case "coin":
			coin := level.Sprite(o)
			g.coins = append(g.coins, coin)
			things.Add(coin)
		}
	}
	if g.hero == nil {
		return fmt.Errorf("the level has no start")
	}

	return nil
}

func newHero(at geom.Vec2) (*twod.Sprite, error) {
	sheet, err := twod.LoadTexture(data, "data/hero.png", twod.Pixelated())
	if err != nil {
		return nil, err
	}
	frames := twod.Strip(sheet, twod.Cell(16, 16))
	hero := twod.NewSprite(sheet,
		twod.Animate(twod.NewAnimations().Add("walk", 8, frames, twod.Loop())),
		twod.At(at.X, at.Y),
		twod.Scale(2, 2),
	)
	hero.Add(collide.NewBody(collide.Box(16, 16)))

	return hero, nil
}

// walk moves the hero and picks up the coins he touches.
type walk struct{ g *game }

func (w *walk) Update(f world.Frame) {
	g := w.g
	dir := g.controls.Direction(g.win.Input(), Left, Right, Up, Down)
	if dir == (geom.Vec2{}) {
		g.hero.Stop()
		return
	}
	g.hero.Play("walk")
	g.space.Move(g.hero, dir.Scale(160*f.DT))

	for _, coin := range g.coins {
		if coin.Hidden() || coin.Position().Sub(g.hero.Position()).Len() > 24 {
			continue
		}
		coin.SetHidden(true)
		g.taken++
		g.mixer.Play(g.ping)
	}
}
