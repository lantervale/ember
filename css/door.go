//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/documents"
	"github.com/lantervale/ember/ui"
)

// door is what this package reaches of a Document that no program does (decision
// 0302). ui sets it as it starts, before this package does.
//
//nolint:gochecknoglobals // the one door, opened once
var door = documents.Open[documents.Door[
	*ui.Document, *ui.Sheet, *ui.PreparedSheet, ui.DocumentOption, ui.SheetOption,
]]()
