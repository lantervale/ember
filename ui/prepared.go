package ui

import (
	"github.com/lantervale/ember/internal/rules"
)

// PreparedSheet is a stylesheet read ahead of the Document that takes it:
// PrepareSheet parses on any goroutine, where the text arrives, and
// AddPrepared, InsertPrepared and the CSSPrepared option take it at the
// frame, parsing nothing there. A page's sheets are parsed as they are
// fetched, beside one another, instead of one after the other once the
// page is built; a text read lately, by any Document, is not parsed
// again (sheetcache.go).
type PreparedSheet struct {
	text  string
	src   sheetSource
	whole *rules.Sheet
	warns []rules.Warning
}

// PrepareSheet reads a stylesheet as AddSheet would, on the caller's
// goroutine. Its options are AddSheet's; AsBrowser reads it as a
// Document under BrowserSheets does, and a Document whose setting
// differs reads the text again when it takes the sheet.
func prepareSheet(text string, opts ...SheetOption) *PreparedSheet {
	var src sheetSource
	for _, o := range opts {
		o(&src)
	}
	p := &PreparedSheet{text: text, src: src}
	key := sheetKey{text: text, from: src.from, browser: src.browser}
	p.whole, p.warns = parsedSheets.read(key, func() (*rules.Sheet, []rules.Warning) {
		return rules.CurrentReader().Sheet(sheetName, text, p.reading())
	})

	return p
}

// AsBrowser reads a prepared sheet as a Document under BrowserSheets
// reads its sheets: its @supports, @layer and vendor prefixes a
// browser's.
func AsBrowser() SheetOption { return func(s *sheetSource) { s.browser = true } }

// reading is how the prepared sheet's text is read.
func (p *PreparedSheet) reading() rules.Reading {
	return rules.Reading{From: p.src.from, Browser: p.src.browser}
}

// Text is the text the sheet was read from.
func (p *PreparedSheet) Text() string { return p.text }

// fits reports whether the sheet was read as d reads its sheets.
func (p *PreparedSheet) fits(d *Document) bool {
	return p.src.browser == d.browserSheets
}

// AddPrepared adds a prepared stylesheet to the Document after those it
// has, as AddSheet adds a text.
func (d *Document) addPrepared(p *PreparedSheet) *Sheet {
	return d.insertPrepared(nil, p)
}

// InsertPrepared adds a prepared stylesheet before the Document's sheet
// before, as InsertSheet adds a text: nothing is parsed, unless the
// sheet was prepared for another setting of BrowserSheets than the
// Document's.
func (d *Document) insertPrepared(before *Sheet, p *PreparedSheet) *Sheet {
	s := &Sheet{doc: d, name: sheetName, from: p.src.from, media: p.src.media, encoding: p.src.encoding}
	if p.fits(d) {
		s.take(p.whole, p.warns, p.text)
	} else {
		s.replace(p.text)
	}
	d.insert(before, s)

	return s
}

// CSSPrepared gives the Document a prepared stylesheet as CSS gives it
// a text: parsed already, where the text arrived.
func sheetPrepared(p *PreparedSheet) DocumentOption {
	return later(func(d *Document) {
		d.addPrepared(p)
	})
}
