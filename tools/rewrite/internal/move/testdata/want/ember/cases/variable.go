package cases

import (
	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
)

func variable(css string) ui.Arg {
	return embercss.Style(css)
}
