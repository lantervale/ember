package kit

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// The names of the kit's own elements, which a type selector matches.
const (
	boxName   = "kit-box"
	textName  = "kit-text"
	pressName = "kit-press"

	lineName    = "kit-line"
	areaName    = "kit-area"
	checkName   = "kit-tick"
	labelName   = "kit-caption"
	choiceName  = "kit-choice"
	offerName   = "kit-option"
	pictureName = "kit-picture"
	dialogName  = "kit-dialog"
	foldName    = "kit-fold"
	foldBarName = "kit-fold-bar"

	gridName   = "kit-table-grid"
	titlesName = "kit-table-titles"
	rowsName   = "kit-table-rows"
	rowName    = "kit-table-row"
	cellName   = "kit-table-cell"
	titleName  = "kit-table-title"
)

// newBox is a kit-box, a block that holds others.
func newBox(args ...ui.Arg) *ui.Node { return ui.Element(boxName, args...) }

// newText is a kit-text, a run of a line.
func newText(args ...ui.Arg) *ui.Node { return ui.Element(textName, args...) }

// newPress is a kit-press, a box in a line that does what a button does. Its look is the
// whole style of its control, built on pressStyle: an element of one base style costs less
// than one of two.
func newPress(look *style.Style, args ...ui.Arg) *ui.Node {
	press := ui.Element(
		pressName,
		ui.Press(),
		ui.BaseStyle(look),
	)
	for _, arg := range args {
		arg.Apply(press)
	}

	return press
}

// newLine is a kit-line, a box in a line that holds a line of text to edit. Its look is the
// whole style of its control, built on lineStyle.
func newLine(look *style.Style, args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.BaseStyle(look)}

	return doing(lineName, ui.EditLine(), append(own, args...))
}

// newArea is a kit-area, a box in a line that holds text to edit.
func newArea(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.BaseStyle(textAreaStyle)}

	return doing(areaName, ui.EditText(), append(own, args...))
}

// newTick is a kit-tick, a box in a line that is checked and unchecked, its mark drawn by
// the engine. Its look is the whole style of its control, built on tickStyle.
func newTick(look *style.Style, args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.BaseStyle(look)}

	return doing(checkName, ui.Check(), append(own, args...))
}

// newLabel is a kit-caption, a text that names a control and passes it its click.
func newLabel(args ...ui.Arg) *ui.Node { return doing(labelName, ui.Labels(), args) }

// newChoice is a kit-choice, a box in a line that offers the kit-options in it.
func newChoice(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.BaseStyle(popUpStyle)}

	return doing(choiceName, ui.Choose(), append(own, args...))
}

// newOffer is a kit-option, what a kit-choice offers.
func newOffer(args ...ui.Arg) *ui.Node { return doing(offerName, ui.Option(), args) }

// newPicture is a kit-picture, a box in a line that shows a picture.
func newPicture(args ...ui.Arg) *ui.Node { return doing(pictureName, ui.ShowPicture(), args) }

// newDialog is a kit-dialog, a box the program opens over the page.
func newDialog(args ...ui.Arg) *ui.Node { return doing(dialogName, ui.Modal(), args) }

// newFold is a kit-fold, a box that its kit-fold-bar opens and closes.
func newFold(args ...ui.Arg) *ui.Node { return doing(foldName, ui.Disclose(), args) }

func newFoldBar(args ...ui.Arg) *ui.Node { return doing(foldBarName, ui.Discloser(), args) }

// newRow is a kit-table-row of no look: the row of the titles. One of cells is a newDataRow.
func newRow(args ...ui.Arg) *ui.Node { return playing(rowName, "row", args) }

// newDataRow is a row under the titles, of kit-table-cells.
func newDataRow(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.BaseStyle(rowStyle)}

	return newRow(append(own, args...)...)
}

// newCell is a cell of such a row.
func newCell(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.BaseStyle(cellStyle)}

	return playing(cellName, "gridcell", append(own, args...))
}

func newTitle(args ...ui.Arg) *ui.Node { return playing(titleName, "columnheader", args) }

// doing is an element called name given a behaviour, before args, which may give another.
func doing(name string, behaviour ui.Arg, args []ui.Arg) *ui.Node {
	n := ui.Element(name, behaviour)
	for _, arg := range args {
		arg.Apply(n)
	}

	return n
}

// playing is an element called name of an ARIA role, before args.
func playing(name, role string, args []ui.Arg) *ui.Node {
	return doing(name, ui.Attr("role", role), args)
}
