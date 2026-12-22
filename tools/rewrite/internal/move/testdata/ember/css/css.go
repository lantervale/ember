// Package css is where the text goes.
package css

import (
	"github.com/lantervale/ember/css/words"
	"github.com/lantervale/ember/ui"
)

func Style(css string) ui.Arg { return ui.Style(css) }

func Narrow() ui.Arg { return words.Width() }
