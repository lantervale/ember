package kit

import (
	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
)

func styled(css string) *ui.Node {
	n := &ui.Node{}
	embercss.SetStyle(n, embercss.Parse(css))

	return n
}
