package ui

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/uitest"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/assets"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/fonts"
	"github.com/lantervale/ember/ui/layout"
	"github.com/lantervale/ember/ui/media"
	"github.com/lantervale/ember/ui/paint"
	"github.com/lantervale/ember/ui/style"
)

// Document is one window's tree, from its html element down. Added to a
// window, it lays out at the window's size and draws over the 2D world
// each frame.
type Document struct {
	twod.Item
	// costs is what the frames cost (Costs).
	costs costs
	// zoom draws the Document that many times its size (Zoom); 0 is 1.
	zoom float32
	// renderScale is the share of its window's pixels the Document is
	// drawn at, 0 for all of them.
	renderScale float32
	// drawn is the World frame d was last drawn in, and fresh whether this
	// frame is the first after frames it wasn't: keys pressed then were
	// pressed before it showed, so they are the game's (drawnIn).
	drawn uint64
	// typing is the text field the player has typed in since it last
	// changed or was submitted: SetValue leaves it be while it has the
	// focus, and sets it again once its text is committed.
	typing *Node
	// endedComposing is set until the window hears that the Document ended a composition.
	endedComposing bool
	// answering is the element whose callbacks are running, whose value a
	// SetValue sets though it is typed in.
	answering *Node
	drawnOnce bool
	fresh     bool
	// current are the html and the body as last looked for: ask top and pageBody for them.
	current topNodes
	// page is the document node of the page d was given (Page), nil for one of its own, and
	// lone what stands for an html or a body that page has not.
	page *Node
	lone topNodes
	// topped is set once the page has another html, until its lists are made again.
	topped bool
	tree   *box.Tree
	// remembered are the elements a rendering gave a last remembered size.
	remembered map[*dom.Node]struct{}
	fonts      *fonts.Set
	// faceCount is the number of the set of faces d measures its text fields in now
	// (remeasureFields).
	faceCount uint64
	// cacheList lists the Document's caches (Caches).
	cacheList *caches.Registry
	faces     map[faceKey]*twod.Face
	// fallbackGen is the fonts' SystemGen the faces were made for.
	fallbackGen uint64
	// authored are the stylesheets in cascade order, sheets what the
	// cascade reads of those not disabled, and resheet is set once one
	// changed: the next frame takes them again (take).
	authored []*Sheet
	sheets   []*rules.Sheet
	resheet  bool
	warns    []error
	// warnsSaid is how many of them the running program printed.
	warnsSaid int
	// listed are the names automation listed elements by in the last frame.
	listed map[*Node]string
	warned map[string]bool
	// files are the stylesheets' file systems, where their images are;
	// images the textures decoded from them.
	files  []fs.FS
	images map[string]*twod.Texture
	// orientations are the EXIF orientations the pictures of images were
	// turned upright by, by address, those of none left out.
	orientations map[string]int
	// composedNew are the cross-fade() pictures composed since the last
	// landing, whose boxes are laid out and painted again as a landed
	// picture's are.
	composedNew []string
	// vectors are the pictures drawn from shapes among them (vector),
	// painted counts the paints, which they age their sizes by, and
	// unsettled is whether one asked the last paint for a size it waits
	// to see asked again before drawing it.
	vectors map[string]*vector
	// tiled are those of them that have tiles.
	tiled     []*vector
	painted   uint64
	unsettled bool
	// fetch gets the pictures files don't hold (FetchImages); fetching
	// are those on their way.
	fetch    ImageFetcher
	fetching fetches
	// asker asks the window for the frames the Document needs; drewKept
	// is whether the last Draw drew what the one before drew, whole.
	asker    frameAsker
	drewKept bool
	// fullSize decodes pictures whole (FullSizePictures); pictures are
	// those of pixels decoded at the size they are shown at, by address.
	fullSize bool
	pictures map[string]*pixelPicture
	// toFit are the pictures drawn since the last fitPictures.
	toFit   []*pixelPicture
	choices choices
	// playing are the animated pictures, by url, and drawnPictures those the
	// last paint drew.
	playing       map[string]*playing
	drawnPictures map[string]bool
	// folds are the disclosures of which one at most is open.
	folds openGroups
	// prioritized are the imgs that say their fetchpriority.
	prioritized []*Node
	// pageFonts are the fonts of its @font-face rules that are fetched
	// (FetchFonts).
	pageFonts pageFonts
	// pageSheets are the sheets its @import rules name (FetchSheets).
	pageSheets pageSheets
	trans      *cascade.Transitions
	// styledAt is changesNow as the styles were last worked out.
	styledAt [2]uint64
	// gone is set once an element may have left the page, whose keep is to be dropped
	// (forgetGone).
	gone bool
	// listings counts the walks of the page that made its lists, for tests.
	listings int
	// restated is set once a control changed since, whose states the styles are worked
	// out with (validate), though no node is marked for it.
	restated bool
	// look are the sets Defaults gave; lookGiven is set by Defaults, of no set too.
	look      []style.Stylesheet
	lookGiven bool
	// measuring is set during a Measure, which takes in nothing that arrived.
	measuring bool
	// tookHeld is set once a font the program holds was taken (FontFetcher).
	tookHeld bool
	// registered are the definitions RegisterProperty registered, the language's.
	registered []any
	emoji      *twod.EmojiSet
	// clock is the World's real time at the last Draw, -1 before it.
	clock float32
	// systemFonts is whether font-family names the machine's fonts
	// (SystemFonts).
	systemFonts bool
	// rightDragSelects is whether a drag of the right button selects text.
	rightDragSelects bool
	// prefs are the system's preferences the Document follows, scheme,
	// motion, contrast and forced the program's answers over them,
	// unknown for none, touch whether the pointer last used is a finger
	// on the screen and touchOnly the program's answer to a device no
	// system says (media.go).
	prefs     *platform.Preferences
	scheme    platform.Appearance
	motion    platform.Motion
	touch     bool
	contrast  platform.Contrast
	forced    platform.ForcedColors
	touchOnly bool
	// keysFirst is whether OnKey hears every key before ui acts on it
	// (keysfirst.go).
	keysFirst bool
	// inactive is the window the Document shows in not being focused, and
	// highlight the system's selection colours, as last drawn.
	inactive  bool
	highlight paint.Highlight
	// overlayBars is whether scrollbars lie over the content
	// (OverlayScrollbars).
	overlayBars bool
	// scrollingViewport is whether the viewport scrolls
	// (ScrollingViewport).
	scrollingViewport bool
	// browserSheets is whether the sheets and style attributes are read
	// as a browser reads them (BrowserSheets), and loading the sheets
	// the options gave, read once every option has spoken.
	browserSheets bool
	loading       []func()
	// viewport is the canvas: the window, or the host's area.
	viewport geom.Rect
	// laidAt and laidScale are the viewport and font scale tree was laid
	// out at.
	laidAt    geom.Vec2
	laidScale float32
	// kept carries layout's nodes between layouts, so a change lays out only its path.
	kept layout.Retained
	interaction
	validity
	replay replay
	// changes are the elements css restyled since the last frame drew,
	// and laid whether a layout ran since: what the frame's paint must
	// draw again (decision 0286).
	changes changes
	// placed counts the nodes Layout pointed at their boxes, for tests.
	placed int
	// translator shows the text, said remembers what it said, and relayout
	// lays everything out again after it changed.
	translator Translator
	said       map[string]string
	relayout   bool
	// tips are the tooltips the last layout showed; placedTips those
	// placeTips has looked at since they showed.
	tips       []*Node
	placedTips map[*Node]bool
	// followers are the nodes following an entity that the last layout
	// placed, looked for again once followings moved past followingsSeen.
	followers      []*Node
	followingsSeen uint64
	// framed is where d shows inside another Document, nil in a window;
	// frames are d's iframes that show a Document, framedAt the one each
	// showed at the last frame; shield is whether the pointer is kept
	// from d this frame, and idle the input it then reads (frame.go).
	framed   *framing
	frames   []*Node
	framedAt []*Document
	shield   bool
	idle     *input.State
	// lists are the select lists of Documents in d's frames shown over
	// it, d in a window (frame_lists.go).
	lists frameLists
	// wheel is how many times the wheel's turn d scrolls by (wheel.go).
	wheel float32
	// initialFont is font's initial value, which media queries measure
	// their font units in (genericfamilies.go).
	initialFont computed.Font
	// instant is whether the user's scrolls move at once (scrollmotion.go).
	instant bool
	// picturePlay is how the Document plays its animated pictures, and
	// playedAs how the window's had them play at the last frame
	// (pictureplay.go).
	picturePlay PicturePlay
	playedAs    PicturePlay
}

// DocumentOption configures a Document.
type DocumentOption func(*Document)

func NewDocument(opts ...DocumentOption) *Document {
	d := &Document{
		Item:        twod.Base(),
		faceCount:   faceCounts.Add(1),
		fonts:       fonts.Builtin(),
		cacheList:   &caches.Registry{},
		trans:       cascade.NewTransitions(),
		clock:       -1,
		wheel:       1,
		initialFont: initialFont,
	}
	d.makeTop()
	d.keepMeasuredText()
	d.fonts.AddCaches(d.cacheList)
	d.cacheList.Add(pageAtlases{d})
	d.cacheList.Add(keptLayout{d})
	d.cacheList.Add(fontsRead{d})
	d.cacheList.Add(keptPictures{d})
	d.trans.StartFrom(ownBoxes())
	d.trans.MeasureFonts(d.fontUnits)
	d.trans.MeasureInk(d.fonts.Ink)
	d.trans.ShowText(d.shown)
	twod.Build(d, "document", twod.Overlay())
	for _, o := range opts {
		o(d)
	}
	for _, load := range d.loading {
		load()
	}
	d.loading = nil
	d.checkLook()
	d.trans.Tell(d.changes.restyled)

	return d
}

// BrowserSheets reads the Document's stylesheets and style attributes as
// a browser reads a page's, for sheets written for browsers, as the web
// explorer shows. Their @supports rules apply where ui supports what
// they ask, their @layer rules are cascade layers, a width is its
// content's (box-sizing: content-box) but for the controls a browser
// sizes by their border, and each vendor's prefixed names are read as
// Chrome reads them: a -webkit- name that is another name of a plain one
// is that one, where it stands in the cascade, and what Chrome drops
// (-moz-, -ms-, -o-, -khtml-) goes without a warning. The guide's CSS
// page has each vendor's table. What ui still can't read keeps its
// warning. Without the option each of these is a warning, so a game's
// own sheet says what it gets wrong, and a width is the border box's.
// It reads every sheet of the Document, wherever it stands among the
// options.
//
// A role then gives an element no behaviour and no look: a role="menu" is
// shown and no key moves in it, as in a browser, where the page's scripts
// work it. What an element does by its tag stays, and automation still
// says the role. Nor do the data- attributes ui knows (data-window-bar,
// data-window-action, data-resizable, data-shortcodes) do anything: in a
// page, such a name is the page's own.
func BrowserSheets() DocumentOption {
	return func(d *Document) {
		d.browserSheets = true
		d.trans.BrowserSheets()
		d.trans.StartFrom(browserBoxes())
		dom.Data(d.top()).SetSilentNames(true)
	}
}

// ExactNames is for the page of an XML document: attr() in a style looks for the name of an
// attribute as written, on every element. On an element of HTML it looks for the lowercase name
// otherwise. An element moved to another Document follows that one.
func ExactNames() DocumentOption { return func(d *Document) { d.trans.ExactNames() } }

// BrowserSheets reports whether the Document reads its sheets as a
// browser does.
func (d *Document) BrowserSheets() bool { return d.browserSheets }

// OverlayScrollbars draws every scrollbar of the Document over the
// content it scrolls, in no room of its own, as macOS and phones draw
// theirs: a box that scrolls keeps its whole width for its content,
// where a classic bar takes 15 points of it. The bars work as classic
// ones do, and show whenever the content overflows: a dark thumb with a
// light edge, seen on a page of any colour. It is for showing pages laid
// out for such bars, as the web explorer does; CSS has no word for it.
func OverlayScrollbars() DocumentOption {
	return func(d *Document) {
		d.overlayBars = true
		d.trans.OverlayScrollbars()
	}
}

// OverlayScrollbars reports whether scrollbars lie over the content.
func (d *Document) OverlayScrollbars() bool { return d.overlayBars }

// ScrollingViewport has the Document's viewport scroll, as a browser's
// does: html keeps its own height, the page's, and what of it overflows
// the window, or the area of the element hosting the Document, scrolls
// there by the wheel, the keys and a scrollbar, as in any box that
// scrolls. The viewport takes html's overflow, or body's while html's is
// visible, as CSS has it, so html { overflow: hidden } leaves it still
// and no bar. A position: fixed box stays put in the window, a sticky
// one sticks to it, and percentages of html and body are still of the
// window. The canvas background, html's or body's, covers the window,
// its picture placed in html's box, so it scrolls with the page. The
// whole viewport then takes the pointer. Without the option a window's
// Document never scrolls as a whole and html is the root box: a game's
// screen is as big as its window.
func ScrollingViewport() DocumentOption {
	return func(d *Document) {
		d.scrollingViewport = true
		d.trans.ScrollingViewport()
	}
}

// ScrollingViewport reports whether the Document's viewport scrolls.
func (d *Document) ScrollingViewport() bool { return d.scrollingViewport }

// sheetFile adds the CSS file name in fsys, after those added before.
// Its @font-face files are read from fsys too. What it gets wrong is in
// Warnings.
func sheetFile(fsys fs.FS, name string) DocumentOption {
	return later(func(d *Document) {
		if fsys == nil {
			d.warns = append(d.warns, fmt.Errorf("css: %s: the file system given is nil", name))
			return
		}

		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			d.warns = append(d.warns, fmt.Errorf("css: %w", err))
			return
		}

		reader := rules.CurrentReader()
		text, encoding := reader.Decoded(data, "")
		s, warns := reader.Sheet(name, text, rules.Reading{Browser: d.browserSheets})
		for _, w := range warns {
			d.warns = append(d.warns, w)
		}
		d.addFontFaces(s.FontFaces(), fsys)
		d.authored = append(d.authored, &Sheet{doc: d, whole: s, src: text, name: name, fsys: fsys,
			encoding: encoding})
		d.resheet = true
		d.files = append(d.files, fsys)
	})
}

// later has load run once every option of the Document has been
// applied, in the order the options stand, so BrowserSheets reads the
// sheets given before it too.
func later(load func(d *Document)) DocumentOption {
	return func(d *Document) { d.loading = append(d.loading, func() { load(d) }) }
}

// SheetOption says more of a stylesheet given to CSS.
type SheetOption func(*sheetSource)

type sheetSource struct {
	from, media, encoding string
	// browser is whether a prepared sheet is read as a browser reads
	// one (AsBrowser).
	browser bool
}

// From gives a sheet the address it was fetched from, as a browser
// knows a linked sheet's: a url() in it is then resolved from that
// address, where it otherwise names a picture as the Document's file
// systems or its fetcher know it. The sheet's From reads it back.
func From(address string) SheetOption { return func(s *sheetSource) { s.from = address } }

// Encoding names the encoding a sheet's text was decoded from, as a
// browser decoded a linked sheet's bytes or the page a style element
// stands in (an Encoding Standard label): the sheets it imports that
// say none of their own are decoded in it too. A sheet without one is
// taken as UTF-8.
func Encoding(label string) SheetOption { return func(s *sheetSource) { s.encoding = label } }

// Images adds fsys to where url() and an img's src look for pictures, as a
// stylesheet's own files are: the game's art passed in, read by name, the
// last added first. It adds no rules.
func Images(fsys fs.FS) DocumentOption {
	return later(func(d *Document) { d.files = append(d.files, fsys) })
}

// sheetText adds a stylesheet written in the code, as a <style> element does,
// after the sheets before it. Its @font-face rules have no files to read:
// they are fetched with FetchFonts, and warnings without it. A sheet
// fetched from elsewhere says where with From.
func sheetText(text string, opts ...SheetOption) DocumentOption {
	var src sheetSource
	for _, o := range opts {
		o(&src)
	}
	return later(func(d *Document) {
		how := rules.Reading{From: src.from, Browser: d.browserSheets}
		s, warns := rules.CurrentReader().Sheet(sheetName, text, how)
		for _, w := range warns {
			d.warns = append(d.warns, w)
		}
		d.addFontFaces(s.FontFaces(), nil)
		d.authored = append(d.authored, &Sheet{doc: d, whole: s, src: text, name: sheetName, from: src.from,
			media: src.media, encoding: src.encoding})
		d.resheet = true
	})
}

// ByID is the element whose id is id, as getElementById: the first in tree
// order, or nil.
func (d *Document) ByID(id string) *Node {
	if id != "" && d.top().ID() == id {
		return d.top()
	}

	return d.top().ByID(id)
}

// Sheets are the document's stylesheets as the cascade reads them, in
// order, after css.Default: those not disabled, one changed since the
// Document was made as it now stands.
func (d *Document) Sheets() []*rules.Sheet {
	d.take()
	return d.sheets
}

// Warnings is what the stylesheets and style attributes got wrong, files
// that could not be read, and calls that could do nothing. A program that
// runs prints them too, the first twenty, unless the Document reads its
// sheets as a browser does (BrowserSheets).
func (d *Document) Warnings() []error { return d.warns }

// HTML is the root element. In a Document given its page (Page), it is the page's as it
// stands, the first element of its document node, which a script may just have replaced.
//
// It is never nil. A page without an element gives an empty html, the same each time, that is
// of no page: what is put in it is no part of one. To know whether the page has one, ask its document
// node; HTML().Parent() == nil does not say it.
func (d *Document) HTML() *Node { return d.top() }

// Body is where the game's elements go. In a Document given its page (Page), it is the first
// body of the html as it stands. Without one it is an empty body, of no page
// either, and what is put in it is shown nowhere.
func (d *Document) Body() *Node { return d.pageBody() }

// Layout styles and lays the tree out in a viewport of size points, as
// each frame does before drawing, and updates every BorderBox. The
// sheets' @media rules are answered for that viewport, and the tree is
// styled again when a size crosses one's boundary. Pictures
// fetched since the last layout are taken first. When nothing
// changed that layout reads, the boxes are kept and only scroll offsets
// and sticky boxes are redone. Controls
// show their state before styling, so their pseudo-classes restyle them
// the same frame.
func (d *Document) Layout(size geom.Vec2) { d.layOut(size) }

// Measure lays the tree out as Layout does, for a program that reads sizes between two
// frames, and takes in no font, picture or imported sheet that has arrived since the
// last Layout: they wait for the next one, the frame's. So all it measures between two
// frames is measured with the same fonts and the same pictures, whenever they arrive
// (decision 0306). What the program changed is restyled, and what the tree needs is
// asked for.
func (d *Document) Measure(size geom.Vec2) {
	d.measuring = true
	defer func() { d.measuring = false }()

	d.layOut(size)
}

// land takes in what has arrived since the last frame's layout, unless this one is a
// measure's.
func (d *Document) land() {
	if d.measuring {
		return
	}

	d.landImages()
	d.landFonts()
	d.landSheets()
}

func (d *Document) layOut(size geom.Vec2) {
	defer d.laidOut(d.begin("layout", ""), d.costs.now.Style)
	d.fetching.mu.Lock()
	d.fetching.holding = true
	d.fetching.mu.Unlock()
	defer d.fetchQueued()
	d.land()

	// a font the program holds is used by the layout that asked for it: each round
	// takes one more at least, asked for once
	for {
		d.tookHeld = false
		d.layOutOnce(size)
		if !d.tookHeld {
			return
		}
	}
}

// layOutOnce is layOut with the fonts the Document has.
func (d *Document) layOutOnce(size geom.Vec2) {
	if d.relayout && d.trans.FontsChanged() {
		dom.Data(d.top()).Dirty |= dom.DirtyStyle
	}
	if d.relayout {
		// the first letters are taken again from the text as it now shows
		dom.Data(d.top()).Dirty |= dom.DirtyLayout
	}
	media := d.medium()
	media.Width, media.Height, media.Resolution = size.X, size.Y, d.fonts.Scale()
	if d.trans.SetMedia(media) {
		dom.Data(d.top()).Dirty |= dom.DirtyStyle
	}
	if d.trans.SetTitleBarArea(d.titleBarArea(size)) {
		dom.Data(d.top()).Dirty |= dom.DirtyStyle
	}
	if d.trans.SetSafeArea(d.safeArea()) {
		dom.Data(d.top()).Dirty |= dom.DirtyStyle
	}
	dom.FollowLent(d.top())
	d.style()
	if d.choosePictures(media, false) {
		d.style()
	}
	if d.relayout {
		d.kept, d.relayout = layout.Retained{}, false
	} else if d.tree != nil && size == d.laidAt && d.fonts.Scale() == d.laidScale &&
		dom.Data(d.top()).Dirty&(dom.DirtyLayout|dom.DirtyDescendant) == 0 {
		d.refresh(size, media)
		return
	}
	d.replay.changed = true
	d.why("set changed by %s", caller())
	d.scrolled = false
	d.lay(size)
	d.requery(size)
	if tips, lists, title := d.placeTips(), d.placeSuggestions(), d.placeTitle(); tips || lists || title {
		d.style()
		d.lay(size)
		d.requery(size)
	}
	if d.choosePictures(media, true) {
		d.choosePictures(media, false)
		d.style()
		d.lay(size)
	}
}

// lay lays the tree out at size, points each node at its box, a node the
// layout left out (under display: none) at none, and notes the tooltips
// showing. A node moved to another Document is that one's to place.
func (d *Document) lay(size geom.Vec2) {
	d.tree = layout.Layout(d.top(), size, d.fonts, layout.Images(d), layout.Retain(&d.kept), layout.Translate(d.tr()),
		layout.ImplicitAnchors(d.implicitAnchor), layout.Timed(d.layoutRun))
	d.costs.now.LaidOut += len(d.tree.Written)
	if d.measuring {
		d.fetchFonts()
	} else {
		d.landFonts()
	}
	for _, n := range d.tree.Dropped {
		if d.inDocument(n) || detached(n) {
			dom.Data(n).Placed = nil
		}
		if !d.inDocument(n) && d.PopoverOpen(n) {
			d.HidePopover(n)
		}
		d.tips, d.followers = dropNode(d.tips, n), dropNode(d.followers, n)
	}
	d.laidAt, d.laidScale = size, d.fonts.Scale()
	d.changes.laid = true
	for _, n := range d.tree.Written {
		b := d.tree.Of[n]
		if b == nil {
			continue
		}
		dom.Data(n).Placed = b
		if tip := b.Parent != nil && b.Kind == box.Element && isTip(n); tip != slices.Contains(d.tips, n) {
			if tip {
				d.tips = append(d.tips, n)
			} else {
				d.tips = dropNode(d.tips, n)
			}
		}
		if dom.Data(n).Follow() != nil && !slices.Contains(d.followers, n) {
			d.followers = append(d.followers, n)
		}
	}
	d.findFollowers()
	d.placed += len(d.tree.Of)
	d.resnap()
}

// maxRequeries bounds the layouts one Layout runs again for its @container
// rules: one a level of containers nested whose answers moved.
const maxRequeries = 8

// requery answers the @container rules and container units for the
// containers' boxes just laid out, and styles and lays out again while
// that changes an answer (decision 0120).
func (d *Document) requery(size geom.Vec2) {
	for range maxRequeries {
		if !d.trans.Requery(contentBox) && !d.trans.RequeryScroll(d.scrollState) {
			return
		}
		d.style()
		d.lay(size)
	}
}

// contentBox is the size of n's content box, as a container query reads
// it: none for an inline box, a table or a part of one, which size
// containment skips, nor for an element with no box.
func contentBox(n *Node) (float32, float32, bool) {
	b, placed := dom.Data(n).Placed.(*box.Box)
	if !placed || b == nil || b.Style == nil {
		return 0, 0, false
	}
	if st := b.Style; st.Display == computed.Inline || st.Display == computed.Contents ||
		st.Display == computed.DisplayNone ||
		st.Table || st.TablePart != computed.NoTablePart {
		return 0, 0, false
	}
	w := b.Size.X - b.Border.Horizontal() - b.Padding.Horizontal() - b.Scrollbar.X
	h := b.Size.Y - b.Border.Vertical() - b.Padding.Vertical() - b.Scrollbar.Y
	return max(w, 0), max(h, 0), true
}

// scrollState is n's scroll state as a scroll-state() query reads it: the
// sides a sticky box stands moved from; those a scroll container can
// scroll toward and those it last scrolled toward; the axes a snap area
// is snapped on.
func (d *Document) scrollState(n *Node) media.ScrollState {
	var s media.ScrollState
	b, placed := dom.Data(n).Placed.(*box.Box)
	if !placed || b == nil || b.Style == nil {
		return s
	}
	s.Snapped, s.Scrolled = d.snappedOf(n), d.scrolledOf(n)
	const near = 0.5
	if b.Style.Position == computed.Sticky {
		s.Stuck |= side(b.Sticky.Y > near, media.SideTop) | side(b.Sticky.Y < -near, media.SideBottom) |
			side(b.Sticky.X > near, media.SideLeft) | side(b.Sticky.X < -near, media.SideRight)
	}
	scrolls := func(o computed.Overflow) bool { return o != computed.Visible && o != computed.Clip }
	if scrolls(b.Style.Overflow.Width) || scrolls(b.Style.Overflow.Height) {
		client := b.Size.Sub(geom.V2(b.Border.Horizontal(), b.Border.Vertical())).Sub(b.Scrollbar)
		from, to := b.ScrollStart, b.ScrollStart.Add(b.Content.Sub(client))
		s.Scrollable |= side(b.Scroll.Y > from.Y+near, media.SideTop) | side(b.Scroll.Y < to.Y-near, media.SideBottom) |
			side(b.Scroll.X > from.X+near, media.SideLeft) | side(b.Scroll.X < to.X-near, media.SideRight)
	}
	return s
}

func side(on bool, s media.Sides) media.Sides {
	if on {
		return s
	}
	return 0
}

// dropNode is s less n.
func dropNode(s []*Node, n *Node) []*Node {
	if i := slices.Index(s, n); i >= 0 {
		return slices.Delete(s, i, i+1)
	}
	return s
}

// style shows the controls' state, then computes the styles of what
// changed, a Shadow text's from its element's.
func (d *Document) style() {
	defer d.styled(d.begin("style", ""))
	defer func() { d.styledAt, d.restated = d.changesNow(), false }()
	d.take()
	d.pin()
	if d.relists(d.top()) || d.topped {
		d.topped = false
		d.collectAll()
	} else {
		d.syncControls()
	}
	if d.gone {
		d.gone = false
		d.forgetGone()
	}
	if dom.Data(d.top()).Dirty != 0 {
		d.choices.stale = true
	}
	d.validate()
	if dom.Data(d.top()).Dirty == 0 {
		return
	}
	for _, w := range d.trans.Compute(d.top(), d.sheets) {
		d.warn(w)
	}
	d.replay.changed = d.replay.changed || d.trans.Shows()
	if d.trans.Shows() {
		d.why("styles show")
	}
	for _, n := range d.controls {
		if sh := dom.Data(n).Shadow(); sh != nil {
			dom.Data(sh).Style = dom.Data(n).Style
		}
		if !dom.ListBox(n) {
			continue
		}
		for g := range dom.ChildrenOf(n) {
			if sh := dom.Data(g).Shadow(); sh != nil && dom.TagOf(g) == dom.Optgroup {
				dom.Data(sh).Style = dom.Data(g).Style
			}
		}
	}
}

// noteImg keeps n, which shows a picture, among those that choose their picture, styled
// again when the source it chose by changed, or has it show its src.
func (d *Document) noteImg(n *Node) {
	if !pictures(n) {
		return
	}
	if _, ok := n.Attr("fetchpriority"); ok {
		d.prioritized = append(d.prioritized, n)
	}
	if !choosesPicture(n) {
		dom.Unchoose(n)
		return
	}
	d.choices.imgs = append(d.choices.imgs, n)
	if dom.Data(n).Dirty&dom.DirtyTree != 0 {
		delete(d.choices.dppx, n)
	}
	if s := dom.ChosenSource(n); s != nil && dom.Data(s).Dirty&dom.DirtyStyle != 0 {
		dom.Data(n).Dirty |= dom.DirtyStyle | dom.DirtyLayout
	}
}

// collectAll lists the controls, forms and pictures of the tree anew.
func (d *Document) collectAll() {
	d.controls, d.forms = d.controls[:0], d.forms[:0]
	d.choices.imgs = d.choices.imgs[:0]
	d.prioritized = d.prioritized[:0]

	d.restructure = true
	d.listings++
	dom.Walk(d.top(), func(n *Node) bool {
		if n.IsText() {
			return false
		}
		d.collect(n)
		if d.isListed(n) {
			dom.Hold(n)
		}

		return true
	})

	d.settleGroups()

	forgetPast(d.controls)
	forgetPast(d.forms)
	forgetPast(d.choices.imgs)
	forgetPast(d.prioritized)
	d.gone = true
}

// collect notes what the walk of a changed tree finds n to be, a control,
// a form or a picture, and shows the state it is in.
func (d *Document) collect(n *Node) {
	if m := d.machine(n); m != nil {
		d.controls = append(d.controls, n)
		d.followOpen(n, m)
		d.sync(n, m)
	}

	if progresses(n) {
		dom.SetState(n, dom.Indeterminate, !has(n, "value"))
	}

	if dom.TagOf(n) == dom.Form || dom.TagOf(n) == dom.Fieldset {
		d.forms = append(d.forms, n)
	}

	d.noteImg(n)
}

// syncControls syncs the controls the last walk of the tree found in it.
func (d *Document) syncControls() {
	for _, n := range d.controls {
		m := dom.Data(n).Control()
		d.followOpen(n, m)
		d.sync(n, m)
	}
	d.settleGroups()
}

// docOf is the Document the internal packages hand back through an any:
// they only ever hold a *Document there.
func docOf(d any) *Document {
	doc, ok := d.(*Document)
	if !ok {
		panic(fmt.Sprintf("ui: internal caller passed %T, not *Document", d))
	}
	return doc
}

//nolint:gochecknoinits // the internal packages reach the Document through these hooks, set once
func init() {
	assets.Of = func(d any, url string) ([]byte, bool) { return docOf(d).imageBytes(url) }
	assets.MediaType = mediaType
	cascade.ReadsPictureType = readsType
	fonts.Of = func(d any) *fonts.Set { return docOf(d).fonts }
	assets.Styled = func(d any) { docOf(d).style() }
	assets.Modal = func(doc any, n *dom.Node) (uint64, bool) {
		m, ok := docOf(doc).machine(n).(*control.Dialog)
		return m.Layer, ok && m.Open && m.Modal
	}
	assets.Tree = func(d any) *box.Tree { return docOf(d).tree }
	assets.Viewport = func(d any) geom.Vec2 { return docOf(d).laidAt }
	assets.Medium = func(d any) conditions.Media { return docOf(d).medium() }
	uitest.Medium = assets.Medium
	uitest.Scale = func(d any, pixels float32) { docOf(d).fonts.SetScale(pixels) }
	uitest.Parts = func(_ any, n *dom.Node) []geom.Rect { return cutParts(n) }
	assets.Path = func(doc any, n *dom.Node) string {
		leaf := docOf(doc).leaf(n)
		if leaf == "" {
			return ""
		}
		return strings.Join(append(scope(n), automation.Slug(leaf)), "/")
	}
	assets.Pin = func(doc any, n *dom.Node, s dom.State) {
		d := docOf(doc)
		if d.pinned == nil {
			d.pinned = map[*Node]dom.State{}
		}
		d.pinned[n] |= s
	}
	uitest.Pin = assets.Pin
}

// cutParts are the parts columns cut n's box into, in the box's own space:
// what Chrome's getClientRects gives for a block cut between columns, where
// its getBoundingClientRect is their union. None for a box that is whole.
func cutParts(n *dom.Node) []geom.Rect {
	b, ok := dom.Data(n).Placed.(*box.Box)
	if !ok || !b.Broken {
		return nil
	}

	parts := make([]geom.Rect, len(b.Fragments))
	for i, f := range b.Fragments {
		parts[i] = geom.Rect{X: f.X, Y: f.Y, W: f.W, H: f.H}
	}

	return parts
}

// Draw advances the transitions by the real time since the last frame,
// so they run in a paused game too, then lays the document out and paints
// it: at the window's size, or at c.Size() when an element hosting the
// document draws it in its own space.
func (d *Document) Draw(c *twod.Canvas) {
	d.slid(c, func() {
		d.scaled(c, func() {
			d.draw(c)
			if d.framed == nil {
				d.drawLists(c)
			} else {
				d.showLists()
			}
		})
	})
	d.fitPictures()
	d.remember()
	d.sayWarnings()
	if d.drewKept {
		d.keptWhole(c)
	}
	d.askFrames(c)
}

// window takes the scale, the focus and the selection colours of the
// window d is drawn in, repainting where one changed.
func (d *Document) window(c *twod.Canvas) {
	if win := c.Window(); win != nil {
		pixels := win.ContentScale() * d.Zoom() * d.outerZoom() * d.pixelScale()
		if pixels != d.fonts.Scale() {
			d.fonts.SetScale(pixels)
			d.remeasureFields()
		}
		if d.inactive != !win.Focused() {
			d.inactive, d.replay.repaint = !win.Focused(), true
		}
	}
	if h := d.systemHighlight(); h != d.highlight {
		d.highlight, d.replay.repaint = h, true
	}
}

func (d *Document) draw(c *twod.Canvas) {
	d.drewKept = false
	d.replay.dragged = false
	d.window(c)
	animating := d.tick(c)
	if animating || d.replay.animating {
		d.reink()
	}
	size := d.drawSize(c)
	d.viewport = geom.Rect{W: size.X, H: size.Y}
	d.placeLists(c, size)
	d.Layout(size)
	if d.follow(c) {
		d.Layout(size)
	}
	d.replay.quiet = d.quietNow(c)
	// A scroll the input made dirties no node, but its sticky boxes and
	// the fixed ones a scrolled viewport holds move with it, in this frame.
	if d.interact(c) || d.scrolled {
		d.Layout(size)
	}
	d.followCaret(size)
	d.tellCaret(c)
	defer d.frameDrawn(d.begin("paint", ""))
	d.record(c)
	why := d.repaintReason(c, size, animating)
	d.why("reason=%q repaint=%t changed=%t scrolled=%t built=%t at=%v scroll=%v moving=%d", why, d.replay.repaint,
		d.replay.changed, d.replay.scrolled, d.replay.chunk.built, d.replay.chunk.at, d.snappedScroll(), len(d.replay.moving))
	if d.rebuilds(why, animating) {
		why = ""
	}
	d.replay.animating = animating
	invalidated := d.replay.invalidated
	d.replay.invalidated = false
	m := c.Mark()
	why, kept := d.replayed(c, m, why, invalidated)
	d.why("-> why=%q kept=%t rebuilt=%t", why, kept, d.replay.rebuilt)
	if !kept {
		count(c, why)
		d.paintWhole(c, m, size, why)
	}
	d.changes.reset()
}

// paintWhole paints d afresh, laid out at size, from m on c, and keeps
// the paint to replay. why is what asked for it.
func (d *Document) paintWhole(c *twod.Canvas, m twod.Mark, size geom.Vec2, why string) {
	live := &d.replay.live
	d.paintBegins()
	k := &d.replay.chunk
	pays := d.framed == nil || d.replay.pace.paysAhead(k.built, why)
	d.why("PAINT why=%q ahead=%t chunked=%t wary=%t alone=%d changes: shown=%t", why, pays && d.chunked(), d.chunked(),
		d.replay.pace.wary, d.replay.pace.alone, d.trans.Shows())
	*k = scrollChunk{}
	if pays && d.chunked() {
		*k = scrollChunk{at: d.snappedScroll(), ahead: size, built: true}
	}
	d.replay.frame = paint.Frame{Time: d.clock, Live: live, Keep: d.tree.Of[d.focused()],
		Selection: d.selectionPaint(), Inactive: d.medium().Inactive, Highlight: d.highlight,
		Lists: d.listsFrame(), ListsApart: d.framed != nil, Moving: d.moves, Translating: d.translating,
		Ahead: k.ahead, Composed: true}
	d.zoomed(c, func() { paint.Paint(c, d.inked(), d.frameOptions()...) })
	d.keep(c, m)
	if k.built {
		d.cutBuilt(c, m)
		d.drawNextTiles()
	}
	d.replay.replayedLast, d.replay.scrolled = false, false
	d.replay.repaint, d.replay.changed, d.replay.size, d.replay.scale = d.unsettled, false, size, d.fonts.Scale()
	if d.unsettled {
		d.why("unsettled")
	}
}

// liveKept reports whether the live parts drawn again over this frame's
// replay changed nothing: none moves with the clock, and the iframes
// among them hold Documents that kept their frames.
func (d *Document) liveKept() bool {
	blink, move := d.replay.live.NeedsFrames()
	if blink || move || d.replay.animating {
		return false
	}
	for _, n := range d.frames {
		child := frameOf(n)
		if child == nil || !child.drewKept {
			return false
		}
	}

	return true
}

// keptWhole tells the window the Document drew what it drew the frame
// before, whole (platform.Window.FrameKept), when it is the window's
// own: a Document in an iframe is its parent's drawing, and tells it
// through drewKept.
func (d *Document) keptWhole(c *twod.Canvas) {
	if d.framed != nil {
		return
	}
	if win := c.Window(); win != nil {
		win.DrewKept()
	}
}

// replayed replays the last frame's recording from m when why says nothing
// asks for a paint, placed by the scroll since it was built, its chunks
// drawn again in their gaps, and reports whether it did; otherwise why
// the frame paints. A replay that changed nothing is a frame kept
// (drewKept): not one drawing a canvas invalidated anew in its gap, which
// the window must present; a replay is held to a whole paint under check.
func (d *Document) replayed(c *twod.Canvas, m twod.Mark, why string, invalidated bool) (string, bool) {
	live := &d.replay.live
	p, placed := d.placement(c)
	switch {
	case why != "":
		return why, false
	case !placed:
		return repaintScrolled, false
	case live.Any() && !live.Kept() && (live.Timed() || invalidated):
		// chunks no gap of the frame holds: drawn in a picture of the
		// whole page, they move only with a whole paint
		return repaintLive, false
	case !d.replayAroundAt(c, p):
		return repaintRefused, false
	}
	if d.replay.scrolled {
		d.replay.pace.placed++
	}
	switch {
	case d.replay.rebuilt:
		count(c, replayedRebuilt)
		d.drewKept = false
	case d.replay.scrolled:
		count(c, replayedScrolled)
		d.drawNextTiles()
		d.drewKept = false
	case live.Any():
		count(c, replayedAround)
		d.drewKept = d.liveKept() && !invalidated
	default:
		count(c, replayed)
		d.drewKept = true
	}
	d.replay.replayedLast, d.replay.scrolled = true, false
	d.checkKept(c, m)

	return "", true
}

// paintBegins counts a paint, which settles the Document and notes the
// animations it draws afresh.
func (d *Document) paintBegins() {
	d.painted++
	d.unsettled = false
	clear(d.drawnPictures)
}

// keep records what d painted since m to replay, round the gaps of the
// chunks it drew apart (decision 0286), each drawn again in its gap by a
// replay.
func (d *Document) keep(c *twod.Canvas, m twod.Mark) {
	if d.replay.last == nil {
		d.replay.last = &twod.Recording{}
	}
	d.replay.recorded = c.KeepAround(m, d.replay.live.Gaps(), d.replay.last)
	d.replay.live.Keep(c)
	d.dropTiles()
}

// tick moves the document's clock to the World's real time and steps its
// transitions, reporting whether one is still running.
func (d *Document) tick(c *twod.Canvas) bool {
	animating := false
	if w := c.World(); w != nil {
		now := w.Time().RealElapsed
		if d.clock >= 0 {
			animating = d.trans.Step(now - d.clock)
		}
		d.clock = now
		d.animate()
		d.replay.glided = d.stepScrolls()
		d.drawnIn(w.Time().Frame)
	}
	return animating
}

// drawSize is the size the document lays out at, in CSS pixels: c's own, or
// the window's when c has none.
func (d *Document) drawSize(c *twod.Canvas) geom.Vec2 {
	size := c.Size()
	if size.X <= 0 || size.Y <= 0 {
		s := c.Screen()
		size = geom.V2(s.W, s.H)
	}
	return size.Scale(1 / d.Zoom())
}

func (d *Document) face(f computed.Font) *twod.Face {
	if gen := d.fonts.SystemGen(); gen != d.fallbackGen {
		clear(d.faces)
		d.pageFonts.chained = nil
		d.fallbackGen = gen
	}
	if ch := d.fonts.Chained(f); ch != nil {
		return d.chainFace(ch)
	}
	ff := d.fonts.Face(f)
	key := faceKey{ff, f.Palette, d.fonts.FallbackContext(f)}
	if tf, ok := d.faces[key]; ok {
		return tf
	}
	var opts []twod.FaceOption
	if fb := d.fonts.Fallback(); fb != nil && fb != ff {
		opts = append(opts, twod.Fallback(d.face(computed.Font{Family: []string{fb.Family}, Weight: float32(fb.Weight)})))
	}
	if sys := d.systemFaces(f); len(sys) > 0 {
		opts = append(opts, twod.Fallback(sys...))
	}
	if d.emoji != nil {
		opts = append(opts, twod.Emoji(d.emoji))
	}
	tf := twod.Regular()
	if df, err := d.parseFace(ff); err == nil {
		if wrapped, ok := draw.Wrap(df.Styled(d.colourLook(ff.Family, f.Palette))).(*twod.Face); ok {
			tf = wrapped.With(opts...)
		}
	}
	if d.faces == nil {
		d.faces = map[faceKey]*twod.Face{}
	}
	d.faces[key] = tf
	return tf
}

// systemFaces are the machine's faces drawing what f's own lack, each
// only the characters layout measured in it.
func (d *Document) systemFaces(f computed.Font) []*twod.Face {
	var out []*twod.Face
	for _, sf := range d.fonts.SystemFaces(f) {
		df := d.drawFace(sf.Face)
		if df == nil {
			continue
		}
		if tf, ok := draw.Wrap(df.Only(sf.Ranges)).(*twod.Face); ok {
			out = append(out, tf)
		}
	}
	return out
}

// faceKey is a face of the Document's fonts drawn in a font-palette,
// falling back to the machine's faces in a context.
type faceKey struct {
	face     *fonts.Face
	palette  string
	fallback fonts.FallbackContext
}

// warn keeps a style attribute's warning once, however often its element
// restyles.
func (d *Document) warn(err error) {
	if d.warned == nil {
		d.warned = map[string]bool{}
	}
	if !d.warned[err.Error()] {
		d.warned[err.Error()] = true
		d.warns = append(d.warns, err)
	}
}

// reanchored lays out again, after a scroll, the elements anchors place,
// which follow their anchors and try their fallbacks again where the
// scroll left them, as Chrome's do, and reports whether there were any.
func (d *Document) reanchored(size geom.Vec2) bool {
	if len(d.tree.Anchored) == 0 {
		return false
	}
	for _, e := range d.tree.Anchored {
		if !d.inDocument(e) {
			continue
		}
		dom.Data(e).Dirty |= dom.DirtyLayout
		dom.MarkAbove(e)
	}
	d.replay.repaint = true
	d.why("set repaint by %s", caller())
	d.lay(size)
	d.requery(size)
	return true
}

// refresh is Layout for a frame in which no node is dirty and the
// viewport is the same: the scroll offsets are brought up to date, and
// what moved decides the frame's drawing. A frame in which the viewport
// alone scrolled places the chunk again (decision 0286), unless a select
// shows its list, a live part a placed frame would draw where it was, or
// a scroller of the page scrolled too, whose content moved inside a box
// a placement leaves as it was; any other move paints again, and one
// that brings new pictures or a scroll-driven query into view lays the
// page out again.
func (d *Document) refresh(size geom.Vec2, media conditions.Media) {
	moved, _ := layout.Refresh(d.tree, d.top())
	viewportScrolled, scrollerMoved, shifted := layout.Settle(d.tree)
	moved = moved || viewportScrolled || scrollerMoved || len(shifted) > 0
	asked := d.scrolled
	d.scrolled = false
	d.replay.slid = d.replay.slid || moved
	if !moved && !asked || d.reanchored(size) {
		return
	}
	if viewportScrolled && d.framed != nil {
		d.framed.scrolled = true
	}
	places := viewportScrolled && !scrollerMoved && !d.listOpen()
	d.why("refresh viewport=%t scroller=%t list=%t chunked=%t clipped=%t fixed=%t refusedNear=%t all=%t", viewportScrolled,
		scrollerMoved, d.listOpen(), d.chunked(), !d.unclipped(), d.replay.frame.Fixed, d.refusedNear(),
		d.replay.live.PlacesAll(shifted))
	for _, b := range shifted {
		if b.Node != nil && !d.replay.live.PlacesAll([]*box.Box{b}) {
			class, _ := b.Node.Attr("class")
			d.why("  not placed: %s.%s: %s", b.Node.TagName(), class, d.replay.live.WhyNotPlaced(b))
		}
	}
	switch {
	case !moved:
		// a scroll to where it stands, as a glide starts with
	case places && d.chunked() && d.replay.live.PlacesAll(shifted):
		d.replay.scrolled = true
	default:
		d.replay.repaint = true
		d.why("set repaint by %s", caller())
	}
	if d.nearing(size) {
		d.why("nearing")
		d.replay.repaint = true
		d.why("set repaint by %s", caller())
		d.choosePictures(media, false)
		d.style()
		d.lay(size)
		d.requery(size)
		return
	}
	if d.trans.RequeryScroll(d.scrollState) {
		d.why("requery scroll")
		d.replay.repaint = true
		d.why("set repaint by %s", caller())
		d.style()
		d.lay(size)
		d.requery(size)
	}
}

// translating reports an element whose shown values move by its transform
// alone: paint keeps its context by reference and places it (decision
// 0286).
func (d *Document) translating(n *dom.Node) bool { return d.trans.MovesOnlyBy(n, "transform") }

// Caches lists the Document's own caches: the text measured and the runs shaped in its
// fonts, what it read of their files, its page fonts' glyph atlases, what the layout keeps
// for the next one, its pictures, and what the cascade keeps; each added as it is made. The caches every
// Document shares, the parsed sheets among them, are caches.Shared.
func (d *Document) Caches() *caches.Registry { return d.cacheList }
