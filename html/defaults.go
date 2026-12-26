// Package html is what HTML adds to ember's interface: the names of its elements, and
// how they look before a program says anything. html.Div builds a div, as
// ui.Element("card") builds an element with no look of its own. A program gives its
// Documents the looks it wants with ui.Defaults (decision 0305).
package html

import (
	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/ui/style"
)

// Defaults is what the standard says elements look like: what is a block, the margins
// of a paragraph, the size of a heading, the boxes of a table, what hidden hides. It
// reads the attributes that style too, such as align and bgcolor, and writes the page
// in the Go font, unless the Document has a family of its own (ui.GenericFamilies).
//
// Without it every element is a line of text, those a page hides among them.
func Defaults() style.Stylesheet { return agent.Defaults() }

// Controls is the look of buttons, inputs, selects, text areas, progress bars and
// meters that no other sheet styles, as Chrome draws them. A screen that styles its own
// controls, as one of the kit does, still starts from it.
//
// It stands after kit.Base, which gives a control no edge and no background at the
// same weight. Under ui.BrowserSheets a control is also written and sized as on a page.
func Controls() style.Stylesheet { return agent.Controls() }
