package ui

import "github.com/lantervale/ember/internal/errlog"

// mostSaid is how many of its warnings a Document prints.
const mostSaid = 20

// sayWarnings prints the warnings the Document has since it last did, for the developer
// who runs the program. A page read as a browser reads it is not theirs to mend.
func (d *Document) sayWarnings() {
	if d.browserSheets {
		return
	}

	for d.warnsSaid < len(d.warns) && d.warnsSaid <= mostSaid {
		if d.warnsSaid == mostSaid {
			errlog.Warn("ui: more warnings are in doc.Warnings()")
		} else {
			errlog.Warn(d.warns[d.warnsSaid].Error())
		}
		d.warnsSaid++
	}
}

// nameOf is what a warning calls n: its element's name.
func nameOf(n *Node) string {
	if n == nil {
		return "nil node"
	}
	if n.IsText() {
		return "text"
	}
	return n.TagName()
}
