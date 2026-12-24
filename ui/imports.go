package ui

import (
	"fmt"
	"io/fs"
	"net/url"
	"slices"
	"strings"
	"sync"

	"github.com/lantervale/ember/internal/rules"
)

// SheetFetcher gets the stylesheet an @import names, as the importing
// sheet resolves it: in full from a sheet that says where it came from
// (From), as written beside the sheet's name otherwise, when no file
// system of the sheet holds it. It is called off the frame, a few
// sheets at a time, so it may take as long as it needs and must be safe
// to call from several goroutines. sheet is the address of the sheet
// that imports it, "" when it says none: what a request for it gives as
// its referrer. Its bytes are decoded as CSS says, so a fetcher
// that got a charset with them gives them back as UTF-8 behind a byte
// order mark.
type SheetFetcher func(url, sheet string) ([]byte, error)

// fetchSheets has fetch get the sheets the Document's @import rules
// name, as a browser follows them: each in its place, as if its rules
// stood where the @import is, under its media query list and, for a
// sheet read as a browser's, in its layer() and only where its
// supports() holds; an imported sheet's own imports from its address;
// an import of a sheet that imports it stopped, with a warning. A sheet
// is fetched once, however many imports name it, and until it lands the
// Document shows without it, then styles again: once a frame for all
// that landed. A Stylesheet's imports are read from its file system,
// at once, when it holds them. A fetch that fails is a warning naming
// the address, as is an @import without a fetcher. ui/web has a
// fetcher over HTTP.
func fetchSheets(fetch SheetFetcher) DocumentOption {
	return func(d *Document) { d.pageSheets.fetch = fetch }
}

// sheetFetchesAtOnce is how many sheets a Document fetches at a time.
const sheetFetchesAtOnce = 6

// pageSheets are the sheets a Document's @import rules name, by
// address: nil while one is on its way, and for one that failed.
type pageSheets struct {
	fetch   SheetFetcher
	sheets  map[string]*rules.Sheet
	loading int
	// encodings are the encodings the sheets were decoded in, by
	// address, those they import fall back to.
	encodings map[string]string

	sync.WaitGroup
	mu     sync.Mutex
	landed []importedSheet
	slots  chan struct{}
}

// importedSheet is a sheet back from its fetch, read off the frame, or
// why there is none.
type importedSheet struct {
	url      string
	sheet    *rules.Sheet
	encoding string
	warns    []rules.Warning
	err      error
}

// imported is s with the sheets its @import rules name in their
// places, those that have come so far: read from fsys when it holds
// them, fetched otherwise, and decoded in encoding when they say no
// encoding of their own. chain are the addresses s is imported through,
// its own last, and from is its own, "" for none.
func (d *Document) imported(s *rules.Sheet, fsys fs.FS, chain []string, from, encoding string) *rules.Sheet {
	reader := rules.CurrentReader()
	addresses := reader.Imported(s)
	if len(addresses) == 0 {
		return s
	}
	got := make([]*rules.Sheet, len(addresses))
	for i, address := range addresses {
		if slices.Contains(chain, address) {
			d.warn(fmt.Errorf("ui: @import %s: a sheet that imports itself", address))
			continue
		}
		if in := d.importedSheet(address, fsys, from, encoding); in != nil {
			got[i] = d.imported(in, fsys, append(slices.Clip(chain), address), address, d.pageSheets.encodings[address])
		}
	}
	return reader.WithImports(s, got)
}

// importedSheet is the sheet at address, read once, decoded in
// encoding when it says none of its own: nil while it is on its way,
// and when it can't be had.
func (d *Document) importedSheet(address string, fsys fs.FS, from, encoding string) *rules.Sheet {
	p := &d.pageSheets
	if s, ok := p.sheets[address]; ok {
		return s
	}
	if p.sheets == nil {
		p.sheets = map[string]*rules.Sheet{}
	}
	p.sheets[address] = nil
	data, inline := dataURL(address)
	if !inline && fsys != nil && !strings.Contains(address, ":") {
		var err error
		if data, err = fs.ReadFile(fsys, address); err == nil {
			inline = true
		} else if p.fetch == nil {
			d.warn(fmt.Errorf("ui: @import %s: %w", address, err))
			return nil
		}
	}
	if inline {
		reader := rules.CurrentReader()
		text, read := reader.Decoded(data, encoding)
		d.decodedIn(address, read)
		s, warns := reader.Sheet(address, text, d.importReading(address))
		for _, w := range warns {
			d.warn(w)
		}
		d.addFontFaces(s.FontFaces(), fsys)
		p.sheets[address] = s
		return s
	}
	if p.fetch == nil {
		d.warn(fmt.Errorf("ui: @import %s is not followed; fetch it with css.FetchSheets", address))
		return nil
	}
	d.fetchSheet(address, from, encoding)
	return nil
}

func (d *Document) decodedIn(address, encoding string) {
	p := &d.pageSheets
	if p.encodings == nil {
		p.encodings = map[string]string{}
	}
	p.encodings[address] = encoding
}

// importReading is how a sheet imported from address is read: from its
// address when it is one.
func (d *Document) importReading(address string) rules.Reading {
	how := rules.Reading{Browser: d.browserSheets}
	if at, err := url.Parse(address); err == nil && at.Scheme != "" && at.Scheme != "data" {
		how.From = address
	}

	return how
}

// fetchSheet asks the fetcher for the sheet at address off the frame,
// and decodes and reads it there.
func (d *Document) fetchSheet(address, from, encoding string) {
	p := &d.pageSheets
	if p.slots == nil {
		p.slots = make(chan struct{}, sheetFetchesAtOnce)
	}
	fetch, how, reader := p.fetch, d.importReading(address), rules.CurrentReader()
	p.loading++
	p.Add(1)
	go func() {
		defer p.Done()
		p.slots <- struct{}{}
		defer func() { <-p.slots }()
		got := importedSheet{url: address}
		data, err := fetch(address, from)
		if err != nil {
			got.err = err
		} else {
			var text string
			text, got.encoding = reader.Decoded(data, encoding)
			got.sheet, got.warns = reader.Sheet(address, text, how)
		}
		p.mu.Lock()
		p.landed = append(p.landed, got)
		p.mu.Unlock()
		d.asker.ask()
	}()
}

// landSheets takes the sheets fetched since the last frame: the
// Document's sheets take them in their places, once for them all. One
// bringing @font-face rules has the text laid out again, so text that
// names their families asks for them.
func (d *Document) landSheets() {
	p := &d.pageSheets
	p.mu.Lock()
	landed := p.landed
	p.landed = nil
	p.mu.Unlock()
	faces := 0
	for _, got := range landed {
		p.loading--
		if got.err != nil {
			d.warn(fmt.Errorf("ui: @import %s: %w", got.url, got.err))
			continue
		}
		for _, w := range got.warns {
			d.warn(w)
		}
		faces += len(d.addFontFaces(got.sheet.FontFaces(), nil))
		p.sheets[got.url] = got.sheet
		d.decodedIn(got.url, got.encoding)
	}
	if len(landed) == 0 {
		return
	}
	for _, s := range d.authored {
		s.read = nil
	}
	d.resheet = true
	if faces > 0 {
		d.relayout = true
		d.remeasureFields()
	}
}

// SheetsLoading is how many of the sheets the Document's @import rules
// name are on their way: asked for and neither landed nor failed.
func (d *Document) SheetsLoading() int { return d.pageSheets.loading }
