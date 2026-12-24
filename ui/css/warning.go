//ember:token-free
package css

import (
	"fmt"

	"github.com/lantervale/ember/internal/rules"
)

// Warning is something a sheet says that ui drops: a syntax error, an
// unknown property, a value or selector outside the subset.
type Warning struct { //nolint:errname // a dropped declaration, reported, never returned as a failure
	File string
	Pos  rules.Pos
	Msg  string
}

func (w Warning) Error() string {
	file := w.File
	if file == "" {
		file = "style"
	}
	return fmt.Sprintf("%s:%d:%d: %s", file, w.Pos.Line, w.Pos.Col, w.Msg)
}
