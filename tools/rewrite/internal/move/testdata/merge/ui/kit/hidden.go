package kit

import (
	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
	uicss "github.com/lantervale/ember/ui/css"
)

func styled(css string) *ui.Node {
	n := &ui.Node{}
	embercss.SetStyle(n, uicss.Parse(css))

	return n
}
