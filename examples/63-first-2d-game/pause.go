package main

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

type pauseMenu struct {
	doc    *ui.Document
	resume *ui.Node
}

func newPauseMenu(g *game) *pauseMenu {
	whole := style.Rule(
		selector.Tag("html"),
		style.Height(style.Percent(100)),
	).Also(selector.Tag("body"))
	centred := style.Rule(selector.Tag("body"), style.CenterChildren())

	m := &pauseMenu{
		doc: ui.NewDocument(
			ui.Defaults(html.Defaults(), kit.Base(), html.Controls()),
			kit.Theme(),
			ui.Styles(style.Sheet("pause", whole, centred)),
		),
	}
	m.resume = kit.Button("Resume", ui.OnClick(func() { g.setPaused(false) }))
	quit := kit.Button("Quit", ui.OnClick(func() { g.win.RequestClose() }))
	m.doc.Body().Append(kit.Panel(
		ui.ID("pause"),
		kit.Padding(20),
		ui.OnBack(func() { g.setPaused(false) }),
		kit.Column(kit.Gap(12), kit.Label("Paused"), m.resume, quit),
	))
	m.doc.SetHidden(true)

	return m
}

func (g *game) paused() bool { return !g.menu.doc.Hidden() }

func (g *game) setPaused(on bool) {
	g.menu.doc.SetHidden(!on)
	if on {
		g.world.Time().Scale = 0
		g.menu.doc.Focus(g.menu.resume)
	} else {
		g.world.Time().Scale = 1
	}
}

// pause opens the menu and closes it.
type pause struct{ g *game }

func (p *pause) Update(world.Frame) {
	if p.g.controls.Pressed(p.g.win.Input(), Pause) {
		p.g.setPaused(!p.g.paused())
	}
}
