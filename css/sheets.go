//ember:token-free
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

// PrepareSheet reads a stylesheet as AddSheet would, on the caller's goroutine. Its
// options are AddSheet's; ui.AsBrowser reads it as a Document under ui.BrowserSheets
// does, and a Document whose setting differs reads the text again when it takes the
// sheet.
func PrepareSheet(text string, opts ...ui.SheetOption) *PreparedSheet {
	return door.PrepareSheet(text, opts...)
}

// CSSPrepared is CSS for a sheet read ahead.
func CSSPrepared(p *PreparedSheet) ui.DocumentOption { //nolint:revive // its name in ui, kept by the rewrite
	return door.CSSPrepared(p)
}

// FetchSheets has fetch get the sheets a Document's @import rules name, as a browser
// follows them: each in its place, as if its rules stood where the @import is, under
// its media query list and, for a sheet read as a browser's, in its layer() and only
// where its supports() holds; an imported sheet's own imports from its address; an
// import of a sheet that imports it stopped, with a warning. A sheet is fetched once,
// however many imports name it, and until it lands the Document shows without it, then
// styles again: once a frame for all that landed. A Stylesheet's imports are read from
// its file system, at once, when it holds them. A fetch that fails is a warning naming
// the address, as is an @import without a fetcher. ui/web has a fetcher over HTTP.
func FetchSheets(fetch SheetFetcher) ui.DocumentOption {
	return door.FetchSheets(fetch)
}

// KeepParsedSheets sets how many bytes the read stylesheets kept for the next Document that
// asks for the same text may take in memory, ui.DefaultKeptSheets until it is called.
func KeepParsedSheets(limit int) {
	ui.KeepParsedSheets(limit)
}

// KeptSheets is the limit KeepParsedSheets set, and about how many bytes the kept
// stylesheets take now.
func KeptSheets() (int, int) {
	return ui.KeptSheets()
}

// AddSheet adds a stylesheet to d after those it has, and gives the Sheet to change
// it by.
func AddSheet(d *ui.Document, text string, opts ...ui.SheetOption) *ui.Sheet {
	return door.InsertSheet(d, nil, text, opts...)
}

// InsertSheet adds a stylesheet to d before its sheet before, so before wins where both
// say the same, as a style element put before another; after them all for nil or a sheet
// d has not.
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

// Replace gives s another text, read as the first was: what it gets wrong is added to
// the Document's Warnings.
func Replace(s *ui.Sheet, text string) {
	door.Text(s).Replace(text)
}

// InsertRule puts one rule in s before its rule i, after the last for i the number of
// its Rules. Only the new rule is read. A rule ui reads part of is taken, what it drops
// added to the Document's Warnings, as a browser takes a rule with a property it does
// not know; the error is for a text that is no one rule, and ui.ErrNoRule for an i out
// of range.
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
