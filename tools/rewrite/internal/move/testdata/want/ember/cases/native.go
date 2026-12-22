//go:build cgo

package cases

// static int one(void) { return 1; }
import "C"

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func native() (int, *ui.Node) { return int(C.one()), html.Div() }
