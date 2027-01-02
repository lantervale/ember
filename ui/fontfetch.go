package ui

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/fontfaces"
	"github.com/lantervale/ember/internal/fontfile"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/fonts"
	"github.com/lantervale/ember/ui/internal/woff"
)

// FontFetcher answers for the font file an @font-face's src names, as it
// is written there or, for a sheet that says where it came from (From),
// in full, when no file system of the Document holds it. sheet is the
// address of the sheet whose rule names the font, "" when it says none:
// what a request for it gives as its referrer. modifiers is how the src
// asks for the request to be made, zero for one that says nothing of it:
// ember checks none of them, as with an ImageFetcher.
//
// It is called on the frame, in the middle of a layout, and must not
// wait: no network, no disk, no lock a fetch keeps while it runs. It
// gives the bytes it holds in memory, which that same layout uses, or
// nil and the fetch that gets them. ember calls fetch off the frame, at
// most once and a few fonts at a time, so fetch may take as long as it
// needs and must be safe to run beside others. With bytes held, fetch is
// not called; with neither, the font is one that failed.
type FontFetcher func(url, sheet string, modifiers RequestModifiers) (held []byte, fetch func() ([]byte, error))

// FetchFonts has fetch get the fonts of the @font-face rules whose
// files the Document's file systems don't hold: those of a sheet given
// as text (CSS), and of a Stylesheet whose file system lacks them. A
// font is TrueType, OpenType, WOFF or WOFF2. It is asked for once, when
// text first needs a character its face draws: a face no text uses, or
// one whose unicode-range has none of the text's characters, is never
// fetched. Until it lands the text shows in the next family of its
// list as the rule's font-display has it, timed on the World's real
// time as Chrome times it: invisible in its room for 3 s (auto, block)
// or 100 ms (fallback, optional), then in that family; a font landing
// after 3 s (fallback) or 100 ms (optional) is not used, the text staying
// there. A character no family draws shows as nothing. Once fonts land
// the Document lays out and paints again, once however many landed since
// the last frame.
// The entries of src are tried in order, past those ui does not read
// (an .eot, an SVG font, colour glyphs): a local() only with
// SystemFonts. A fetch that fails, or bytes that are no font, are a
// warning naming the address, and the text stays as it is. ui/web has
// a fetcher over HTTP.
func FetchFonts(fetch FontFetcher) DocumentOption {
	return func(d *Document) { d.pageFonts.fetch = fetch }
}

// fontFetchesAtOnce is how many fonts a Document fetches at a time.
const fontFetchesAtOnce = 6

// pageFonts are a Document's fonts that come after it is made: the
// files of its @font-face rules on their way, and the faces twod draws
// the landed ones with.
type pageFonts struct {
	fetch FontFetcher
	// given are the faces of FontFace, in the order of the options.
	given []*fonts.Face
	// taken are the faces text was last laid out with.
	taken []*fonts.Face
	// files are the fonts by their src list, so the faces that share
	// one share its file; sources are the entries to try for each.
	files   map[string]*fonts.File
	sources map[*fonts.File][]fontfaces.Source
	// asked are the weight and style each file's first face is of, for
	// its local() entries.
	asked map[*fonts.File]fontfaces.Face
	// rules are the faces of the @font-face rules read so far, by what
	// each says, nil for one that gives none.
	rules map[string]*fonts.Face

	sync.WaitGroup
	mu     sync.Mutex
	landed []landedFont
	slots  chan struct{}

	// drawn are the landed faces as twod draws them, chained each
	// font's faces in order, made for the set's generation gen.
	drawn   map[*fonts.Face]*draw.Face
	chained map[*fonts.Chain]*twod.Face
	gen     uint64
}

// landedFont is a font back from its fetch, read off the frame, or why
// there is none.
type landedFont struct {
	file *fonts.File
	ttf  []byte
	font *fontfile.Font
	// local is set for a font of the machine's.
	local bool
	warns []error
}

// addFontFaces gives the Document the @font-face rules of a sheet, and
// their faces, nil for a rule that gives none: each face's file is read
// from fsys, the sheet's file system, when it holds it; otherwise, and
// for a sheet with none (fsys nil), it is fetched when text needs it. A
// rule read before is the same face, its file read or fetched once.
func (d *Document) addFontFaces(faces []fontfaces.Face, fsys fs.FS) []*fonts.Face {
	p := &d.pageFonts
	out := make([]*fonts.Face, len(faces))
	for i, f := range faces {
		key := fmt.Sprintf("%v", f)
		if c, ok := p.rules[key]; ok {
			out[i] = d.fonts.AddFace(faceDescriptors(f), c.File())
			continue
		}
		out[i] = d.addFontFace(f, fsys)
		if p.rules == nil {
			p.rules = map[string]*fonts.Face{}
		}
		if out[i] != nil {
			p.rules[key] = out[i]
		}
	}
	return out
}

func (d *Document) addFontFace(f fontfaces.Face, fsys fs.FS) *fonts.Face {
	if fsys != nil {
		if c, held := d.readFontFace(f, fsys); held {
			return c
		}
	}
	sources := fontfaces.Readable(f.Sources)
	if !d.fetchable(sources) {
		if fsys != nil {
			d.warn(fmt.Errorf("css: @font-face %q: no file %s", f.Family, f.Src))
		} else {
			d.warn(fmt.Errorf(
				"css: @font-face %q in CSS has no file to read; load it with Stylesheet or fetch it with FetchFonts",
				f.Family))
		}
		return nil
	}
	return d.fonts.AddFace(faceDescriptors(f), d.pageFonts.file(f, sources))
}

// faceDescriptors are what f says of its face, as the font set reads it.
func faceDescriptors(f fontfaces.Face) fonts.Descriptors {
	look := fonts.Look{SizeAdjust: f.SizeAdjust}
	if look.SizeAdjust == 1 {
		look.SizeAdjust = 0
	}
	for _, o := range []struct {
		at *fonts.Override
		of float32
	}{{&look.Ascent, f.Ascent}, {&look.Descent, f.Descent}, {&look.LineGap, f.LineGap}} {
		if o.of >= 0 {
			*o.at = fonts.Override{Set: true, Of: o.of}
		}
	}
	feats := make([]string, len(f.Features))
	for i, ft := range f.Features {
		feats[i] = fmt.Sprintf("%s=%d", ft.Tag, ft.Value)
	}
	look.Features = strings.Join(feats, ",")
	return fonts.Descriptors{Family: f.Family, Weight: f.Weight, WeightMax: f.WeightMax, Italic: f.Italic,
		Stretch: f.Stretch, StretchMax: f.StretchMax, AutoWeight: f.AutoWeight, AutoStretch: f.AutoStretch,
		Ranges: fontRanges(f.Ranges), Look: look, Display: displays[f.Display]}
}

// displays are font-display's words as the font set reads them.
//
//nolint:gochecknoglobals // a lookup table
var displays = map[string]fonts.Display{"auto": fonts.DisplayAuto, "block": fonts.DisplayBlock,
	"swap": fonts.DisplaySwap, "fallback": fonts.DisplayFallback, "optional": fonts.DisplayOptional}

// readFontFace adds f from the first of its files fsys holds, and
// reports whether it held one; a file that is no font is a warning, and
// gives no face.
func (d *Document) readFontFace(f fontfaces.Face, fsys fs.FS) (*fonts.Face, bool) {
	for _, s := range fontfaces.Readable(f.Sources) {
		if s.URL == "" {
			continue
		}
		data, err := fs.ReadFile(fsys, unfragmented(s.URL))
		if err != nil {
			continue
		}
		c, err := d.faceOf(f, data)
		if err != nil {
			d.warn(fmt.Errorf("ui: font %s: %w", s.URL, err))
		}
		return c, true
	}
	return nil, false
}

// faceOf is the face f describes, drawn from the font file data.
func (d *Document) faceOf(f fontfaces.Face, data []byte) (*fonts.Face, error) {
	ttf, err := woff.Sfnt(data)
	if err != nil {
		return nil, err
	}

	parsed, err := fonts.Parse(ttf)
	if err != nil {
		return nil, err
	}

	file := &fonts.File{}
	face := d.fonts.AddFace(faceDescriptors(f), file)
	d.fonts.Loaded(file, ttf, parsed)

	return face, nil
}

// takeFontFaces has the Document's text drawn with the faces of the
// @font-face rules of its sheets as they now stand, in their order, a
// rule of a weaker cascade layer before a stronger one's and one in no
// layer last: the font set takes the last face a family's descriptors
// match, so the rule of the strongest layer wins, as in Chrome. A rule
// inserted alone gives its face, and a sheet removed or disabled takes
// its faces with it. The faces of FontFace stand before them all.
func (d *Document) takeFontFaces() {
	var sheets []*Sheet
	var parsed []*rules.Sheet
	for _, s := range d.authored {
		if !s.disabled {
			sheets = append(sheets, s)
			parsed = append(parsed, s.sheet())
		}
	}
	ranks := cascade.FontFaceRanks(parsed)

	type ranked struct {
		face *fonts.Face
		rank int32
	}
	var all []ranked
	for si, s := range sheets {
		for fi, c := range d.addFontFaces(parsed[si].FontFaces(), s.fsys) {
			if c != nil {
				all = append(all, ranked{face: c, rank: ranks[si][fi]})
			}
		}
	}
	slices.SortStableFunc(all, func(a, b ranked) int { return cmp.Compare(b.rank, a.rank) })

	// a face two rules give stands where the stronger, the later, puts it
	var faces []*fonts.Face
	for i := len(all) - 1; i >= 0; i-- {
		if !slices.Contains(faces, all[i].face) {
			faces = append(faces, all[i].face)
		}
	}
	slices.Reverse(faces)
	faces = slices.Concat(d.pageFonts.given, faces)
	reordered := d.fonts.SetWeb(faces)
	// a sheet gives its faces as it is added: one that comes last is in its
	// place already, though no text was laid out with it
	if reordered || !slices.Equal(faces, d.pageFonts.taken) {
		d.pageFonts.taken = faces
		d.relayout = true
		d.remeasureFields()
	}
}

// fetchable reports whether one of sources may give a font: a data
// URL, an address with a fetcher, an installed font with SystemFonts.
func (d *Document) fetchable(sources []fontfaces.Source) bool {
	for _, s := range sources {
		_, inline := dataURL(s.URL)
		if inline || (s.URL != "" && d.pageFonts.fetch != nil) || (s.Local != "" && d.systemFonts) {
			return true
		}
	}
	return false
}

// unfragmented is url without its fragment, which a browser never asks
// for: one naming a font of a collection draws its first, as in Chrome.
func unfragmented(url string) string {
	if i := strings.IndexByte(url, '#'); i >= 0 {
		return url[:i]
	}
	return url
}

func fontRanges(ranges []fontfaces.Range) []fonts.Range {
	if len(ranges) == 0 {
		return nil
	}
	out := make([]fonts.Range, len(ranges))
	for i, r := range ranges {
		out[i] = fonts.Range{Lo: r.Lo, Hi: r.Hi}
	}
	return out
}

// file is the file of the faces whose src is sources, f the first of
// them.
func (p *pageFonts) file(f fontfaces.Face, sources []fontfaces.Source) *fonts.File {
	var key strings.Builder
	for _, s := range sources {
		key.WriteString(computed.RequestAddress(s.URL, s.Modifiers) + "\x00" + s.Local + "\x00")
	}
	if file, ok := p.files[key.String()]; ok {
		return file
	}
	if p.files == nil {
		p.files = map[string]*fonts.File{}
		p.sources, p.asked = map[*fonts.File][]fontfaces.Source{}, map[*fonts.File]fontfaces.Face{}
	}
	file := &fonts.File{}
	p.files[key.String()], p.sources[file], p.asked[file] = file, sources, f
	return file
}

// fontSource is one entry of a src list as its fetch reads it: get
// gives its bytes.
type fontSource struct {
	name string
	get  func() ([]byte, error)
	// held says get only hands over bytes in memory.
	held bool
	// local says the font is the machine's.
	local bool
}

// fetchFonts takes each file text has needed since it was last called
// that the program holds, and starts the fetch of the others.
func (d *Document) fetchFonts() {
	for _, file := range d.fonts.Wanted() {
		sources := d.fontSources(file)
		got, left := inMemory(file, sources)
		if got.font == nil {
			d.fetchFont(got, left)
			continue
		}

		d.settleFont(got)
		d.relayout, d.tookHeld = true, true
		d.remeasureFields()
	}
}

// fetchFont gets the font got is to have from sources, off the frame.
func (d *Document) fetchFont(got landedFont, sources []fontSource) {
	p := &d.pageFonts
	if p.slots == nil {
		p.slots = make(chan struct{}, fontFetchesAtOnce)
	}

	p.Add(1)
	go func() {
		defer p.Done()
		p.slots <- struct{}{}
		defer func() { <-p.slots }()

		fetched := fetchedFont(got, sources)
		p.mu.Lock()
		p.landed = append(p.landed, fetched)
		p.mu.Unlock()
		d.asker.ask()
	}()
}

// fontSources are file's entries as its fetch tries them: a local()
// the machine has not, or that is not looked for, is left out.
func (d *Document) fontSources(file *fonts.File) []fontSource {
	p := &d.pageFonts
	var out []fontSource
	for _, s := range p.sources[file] {
		switch data, inline := dataURL(s.URL); {
		case s.Local != "":
			f := p.asked[file]
			if read := d.fonts.Local(s.Local, f.Weight, f.Italic); read != nil && d.systemFonts {
				out = append(out, fontSource{name: "local(" + s.Local + ")", get: read, local: true})
			}
		case inline:
			out = append(out, fontSource{name: "data:…", get: func() ([]byte, error) { return data, nil }})
		case p.fetch != nil:
			out = append(out, fetcherSource(p.fetch, s, p.asked[file].From))
		}
	}
	return out
}

// fetcherSource is what fetch answers for the font of s, named by the
// sheet at sheet.
func fetcherSource(fetch FontFetcher, s fontfaces.Source, sheet string) fontSource {
	held, get := fetch(unfragmented(s.URL), sheet, s.Modifiers)
	switch {
	case held != nil:
		get = func() ([]byte, error) { return held, nil }
	case get == nil:
		get = func() ([]byte, error) { return nil, errNothingGiven }
	}

	return fontSource{name: s.URL, get: get, held: held != nil}
}

var (
	errNoFontSource = errors.New("none of its sources can be read")
	errNothingGiven = errors.New("its fetcher gave neither bytes nor a fetch")
)

// inMemory is file's font from those of sources the program holds, up to
// the first it does not: with no font, what they warned of, and the
// sources left to try off the frame.
func inMemory(file *fonts.File, sources []fontSource) (landedFont, []fontSource) {
	got := landedFont{file: file}
	for i, s := range sources {
		if !s.held {
			return got, sources[i:]
		}
		if got.read(s) {
			return got, nil
		}
	}

	return got, nil
}

// fetchedFont is got with the font from the first of sources that gives
// one, read and checked off the frame; each that fails is a warning.
func fetchedFont(got landedFont, sources []fontSource) landedFont {
	for _, s := range sources {
		if got.read(s) {
			return got
		}
	}
	if len(got.warns) == 0 {
		got.warns = append(got.warns, fmt.Errorf("ui: font: %w", errNoFontSource))
	}

	return got
}

// read gives f the font of s and reports whether it is one, a warning
// where it is not.
func (f *landedFont) read(s fontSource) bool {
	ttf, parsed, err := readFont(s)
	if err != nil {
		f.warns = append(f.warns, fmt.Errorf("ui: font %s: %w", s.name, err))

		return false
	}
	f.ttf, f.font, f.local = ttf, parsed, s.local

	return true
}

// readFont is the font s gives: the sfnt file its bytes are or pack,
// parsed. The bytes are a stranger's, so a panic of a reader is an
// error too.
//
//nolint:nonamedreturns // the deferred recover sets them
func readFont(s fontSource) (ttf []byte, parsed *fontfile.Font, err error) {
	defer func() {
		if r := recover(); r != nil {
			ttf, parsed, err = nil, nil, fmt.Errorf("the font can't be read: %v", r)
		}
	}()
	data, err := s.get()
	if err != nil {
		return nil, nil, err
	}
	if ttf, err = woff.Sfnt(data); err != nil {
		return nil, nil, err
	}
	if parsed, err = fonts.Parse(ttf); err != nil {
		return nil, nil, err
	}
	return ttf, parsed, nil
}

// landPageFonts takes the fonts fetched since the last layout, which
// lays the Document out again with them, once for them all, and starts
// the fetches of those the last layout needed.
func (d *Document) landPageFonts() {
	p := &d.pageFonts
	p.mu.Lock()
	landed := p.landed
	p.landed = nil
	p.mu.Unlock()
	for _, got := range landed {
		d.settleFont(got)
	}
	ticked := d.clock >= 0 && d.fonts.Tick(d.clock)
	if len(landed) > 0 || ticked {
		d.relayout = true
		d.remeasureFields()
	}
	d.fetchFonts()
}

// settleFont gives the Document's text the font got holds, or none where
// it failed, with its warnings.
func (d *Document) settleFont(got landedFont) {
	for _, w := range got.warns {
		d.warn(w)
	}
	if got.font == nil {
		d.fonts.Failed(got.file)

		return
	}
	got.file.Installed = got.local
	d.fonts.Loaded(got.file, got.ttf, got.font)
}

// faceCounts counts the sets of faces that text fields were measured in, over every
// Document: a field may go from one to another.
//
//nolint:gochecknoglobals // a number no two Documents share
var faceCounts atomic.Uint64

// remeasureFields has the text fields measured again, those out of the page too once they
// are back: they were measured with other faces.
func (d *Document) remeasureFields() {
	d.faceCount = faceCounts.Add(1)
}

// FontsLoading is how many of the Document's fonts are on their way:
// asked for by its text and neither landed nor failed.
func (d *Document) FontsLoading() int { return d.fonts.Loading() }

// chainFace is the face twod draws ch with: its landed faces in order,
// each drawing its own characters, a character whose face is still on
// its way as nothing.
func (d *Document) chainFace(ch *fonts.Chain) *twod.Face {
	p := &d.pageFonts
	if p.gen != d.fonts.Gen() {
		p.chained, p.gen = nil, d.fonts.Gen()
	}
	if tf, ok := p.chained[ch]; ok {
		return tf
	}
	var faces []*twod.Face
	for i, c := range ch.Faces() {
		df := d.drawFace(c)
		if df == nil {
			continue
		}
		look := drawLook(c, ch)
		colour := d.colourLook(c.Family, ch.Font().Palette)
		look.NoSVG, look.Palette = colour.NoSVG, colour.Palette
		df = df.Styled(look).Signs(fonts.PresentationOf(ch.Font()))
		if i == 0 {
			df = df.Blank(ch.Loading()).Hidden(ch.Hidden(d.fonts))
		}
		if tf, ok := draw.Wrap(df).(*twod.Face); ok {
			faces = append(faces, tf)
		}
	}
	if len(faces) > 0 {
		faces = append(faces, d.systemFaces(ch.Font())...)
		faces = append(faces, d.lastFace(ch)...)
	}
	tf := twod.Regular()
	if len(faces) > 0 {
		var opts []twod.FaceOption
		if len(faces) > 1 {
			opts = append(opts, twod.Fallback(faces[1:]...))
		}
		if d.emoji != nil {
			opts = append(opts, twod.Emoji(d.emoji))
		}
		tf = faces[0]
		if len(opts) > 0 {
			tf = tf.With(opts...)
		}
	}
	if p.chained == nil {
		p.chained = map[*fonts.Chain]*twod.Face{}
	}
	p.chained[ch] = tf
	return tf
}

// lastFace is the face that draws what neither ch's faces nor the machine's have, none where it is among
// ch's.
func (d *Document) lastFace(ch *fonts.Chain) []*twod.Face {
	last := ch.Last()
	if last == nil {
		return nil
	}
	df := d.drawFace(last)
	if df == nil {
		return nil
	}
	tf, ok := draw.Wrap(df).(*twod.Face)
	if !ok {
		return nil
	}

	return []*twod.Face{tf}
}

// drawLook is how c is drawn in ch: scaled by its size-adjust, shaped
// with the features its @font-face sets, made bold or slanted where the
// family has no such face, and at the chain's instance of a variable font.
func drawLook(c *fonts.Face, ch *fonts.Chain) draw.Look {
	if !c.Web() {
		return draw.Look{}
	}
	bold, italic := c.Synthetic(ch.Font())
	look := draw.Look{Scale: c.Look.SizeAdjust, Bold: bold, Oblique: italic, Features: c.Look.Features}
	if at := ch.Instance(c); at != nil {
		look.Variation = &draw.Variation{Font: c.Variable(), Coords: at}
	}
	return look
}

// pagesWeighing is how heavy Chrome's text is here, which a web page's is too: measured on macOS and on Windows.
//
//nolint:gochecknoglobals // the platform's, set apart by tests
var pagesWeighing = weighingOn(runtime.GOOS)

func weighingOn(system string) draw.Weighing {
	switch system {
	case goosMac:
		return draw.ChromesOnMacOS
	case "windows":
		return draw.ChromesOnWindows
	default:
		return draw.OneWeight
	}
}

// parseFace is c as twod draws it, its text of the room and, in a web page, of the weight that Chrome gives it.
func (d *Document) parseFace(c *fonts.Face) (*draw.Face, error) {
	var df *draw.Face
	var err error
	if layout := c.Layout(); layout != nil {
		df, err = draw.ParseShapedFace(c.Family, c.TTF, layout)
	} else {
		df, err = draw.ParseFace(c.Family, c.TTF)
	}
	if err != nil {
		return nil, err
	}

	df = df.LaidOutAt(d.fonts.Pixels())
	if d.browserSheets {
		df = df.WeighedAs(pagesWeighing)
	}

	return df, nil
}

// drawFace is c as twod draws it, parsed once: TrueType or CFF
// outlines, only the characters of its unicode-range.
func (d *Document) drawFace(c *fonts.Face) *draw.Face {
	p := &d.pageFonts
	if df, ok := p.drawn[c]; ok {
		return df
	}
	df, err := d.parseFace(c)
	if err != nil {
		df = nil
	} else if len(c.Ranges) > 0 {
		df = df.Only(c.Ranges)
	}
	if p.drawn == nil {
		p.drawn = map[*fonts.Face]*draw.Face{}
	}
	p.drawn[c] = df
	return df
}

// FontsReady reports whether text set in the first of families the
// Document draws, at weight and in italic or not, waits for no font:
// the faces that draw its characters have landed or failed, or are
// the Document's own. It fetches nothing. Sheets changed since the last
// frame are taken first, their faces in their layers' order.
func (d *Document) FontsReady(families []string, weight int, italic bool, text string) bool {
	d.take()

	return d.fonts.Ready(computed.Font{Family: families, Size: 16, Weight: float32(weight), Italic: italic}, text, false)
}

// LoadFonts asks for the fonts text set in families needs, as laying
// it out would, and reports whether none is on its way: FontsLoading
// counts those that are, and the Document lays out again as they land.
// Sheets changed since the last frame are taken first, as FontsReady.
func (d *Document) LoadFonts(families []string, weight int, italic bool, text string) bool {
	d.take()

	font := computed.Font{Family: families, Size: 16, Weight: float32(weight), Italic: italic}
	ready := d.fonts.Ready(font, text, true)
	d.fetchFonts()

	return ready || d.fonts.Ready(font, text, false)
}
