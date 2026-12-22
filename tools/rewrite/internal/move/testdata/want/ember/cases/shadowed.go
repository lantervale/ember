package cases

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

type maker struct{}

func (maker) Div() int { return 1 }

func shadowed() (int, *ui.Node) {
	made := html.Span()
	ui := maker{}

	return ui.Div(), made
}
