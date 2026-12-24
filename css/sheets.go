package css

import (
	"io/fs"

	"github.com/lantervale/ember/ui"
)

type (
	// PreparedSheet is a stylesheet read ahead of the Document that takes it.
	PreparedSheet = ui.PreparedSheet
	// SheetFetcher fetches the stylesheet an @import names.
	SheetFetcher = ui.SheetFetcher
)

// CSS gives a Document a stylesheet written in the code, after the sheets before it.
func CSS(text string, opts ...ui.SheetOption) ui.DocumentOption {
	return door.CSS(text, opts...)
}

// Stylesheet gives a Document the stylesheet name of fsys, its pictures and fonts
// read beside it.
func Stylesheet(fsys fs.FS, name string) ui.DocumentOption {
	return door.Stylesheet(fsys, name)
}

// InMedia has a sheet's rules apply only while the media query list holds.
func InMedia(query string) ui.SheetOption {
	return door.InMedia(query)
}

// PrepareSheet reads a stylesheet ahead, away from the frame that will take it.
func PrepareSheet(text string, opts ...ui.SheetOption) *PreparedSheet {
	return door.PrepareSheet(text, opts...)
}

// CSSPrepared is CSS for a sheet read ahead.
func CSSPrepared(p *PreparedSheet) ui.DocumentOption { //nolint:revive // its name in ui, kept by the rewrite
	return door.CSSPrepared(p)
}

// FetchSheets has a Document fetch the sheets its @import rules name with fetch.
func FetchSheets(fetch SheetFetcher) ui.DocumentOption {
	return door.FetchSheets(fetch)
}

// KeepParsedSheets sets how many bytes of read stylesheets are kept for the next
// Document that asks for the same text.
func KeepParsedSheets(limit int) {
	ui.KeepParsedSheets(limit)
}

// KeptSheets is how many read stylesheets are kept, and the bytes of their text.
func KeptSheets() (int, int) {
	return ui.KeptSheets()
}

// AddSheet adds a stylesheet to d after those it has, and gives the Sheet to change
// it by.
func AddSheet(d *ui.Document, text string, opts ...ui.SheetOption) *ui.Sheet {
	return door.InsertSheet(d, nil, text, opts...)
}

// InsertSheet adds a stylesheet to d before its sheet before, after them all for nil.
func InsertSheet(d *ui.Document, before *ui.Sheet, text string, opts ...ui.SheetOption) *ui.Sheet {
	return door.InsertSheet(d, before, text, opts...)
}

// AddPrepared is AddSheet for a sheet read ahead.
func AddPrepared(d *ui.Document, p *PreparedSheet) *ui.Sheet {
	return door.InsertPrepared(d, nil, p)
}

// InsertPrepared is InsertSheet for a sheet read ahead.
func InsertPrepared(d *ui.Document, before *ui.Sheet, p *PreparedSheet) *ui.Sheet {
	return door.InsertPrepared(d, before, p)
}

// Text is the text of s: as it was given, or its rules' once they were changed.
func Text(s *ui.Sheet) string {
	return door.Text(s).Text()
}

// Replace gives s another text.
func Replace(s *ui.Sheet, text string) {
	door.Text(s).Replace(text)
}

// InsertRule puts one rule in s before its rule i, after the last for i the number
// of its Rules.
func InsertRule(s *ui.Sheet, i int, text string) error {
	return door.Text(s).InsertRule(i, text)
}

// MediaText is the media query list the rules of s apply under, "" for none.
func MediaText(s *ui.Sheet) string {
	return door.Text(s).Media()
}

// SetMedia changes the media query list the rules of s apply under; "" has them
// apply always.
func SetMedia(s *ui.Sheet, query string) {
	door.Text(s).SetMedia(query)
}
