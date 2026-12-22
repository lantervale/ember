package cases

import "github.com/lantervale/ember/ui"

type maker struct{}

func (maker) Div() int { return 1 }

func shadowed() (int, *ui.Node) {
	made := ui.Span()
	ui := maker{}

	return ui.Div(), made
}
