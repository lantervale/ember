package ui

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/rules"
)

// ownBoxes is the look of the boxes ui draws itself, which every Document has.
//
//nolint:gochecknoglobals // built once and shared by every Document
var ownBoxes = sync.OnceValue(func() *rules.Sheet { return ownSheet(agent.Own()) })

// browserBoxes is ownBoxes for a Document read as a browser's.
//
//nolint:gochecknoglobals // built once and shared by every such Document
var browserBoxes = sync.OnceValue(func() *rules.Sheet { return ownSheet(agent.BrowserOwn()) })

func ownSheet(runs []rules.Run) *rules.Sheet {
	sheet, warnings := cascade.SheetOfRuns("user-agent.css", runs)
	if len(warnings) > 0 {
		panic(fmt.Sprint("ui: the look of its own boxes: ", warnings))
	}

	return sheet
}

// errNoLook is the warning of a Document whose program says nothing of its look.
var errNoLook = errors.New("ui: a Document with no look: every element is a line of text, those hidden too; " +
	"give it ui.Defaults(html.Defaults(), kit.Base(), html.Controls()), or ui.Defaults() if it needs none")

// checkLook says what is missing under the Document's rules. A Document of no look is
// one a program may want, so a warning; a set without the one it corrects is a mistake
// whatever the program wants.
func (d *Document) checkLook() {
	if !d.lookGiven {
		d.warn(errNoLook)
	}

	for i, set := range d.look {
		needed := rules.SetOf(set).Needs
		none := rules.Stylesheet{}
		if needed == none || slices.Contains(d.look[:i], needed) {
			continue
		}

		panic("ui: html.Controls needs html.Defaults before it: give the Document " +
			"ui.Defaults(html.Defaults(), kit.Base(), html.Controls())")
	}
}
