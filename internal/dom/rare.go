package dom

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// rare is the part of a Pipeline that few nodes use. Pipeline has a method to read each
// field and one to set it, which say what it is. A node without this part reads as zero,
// and a zero set on it makes none.
//
// It holds what an element of a page or of a kit often has alone: its typed style, what a
// :has() asked of it, where it is scrolled, the text a field shows. The rest is in parts of
// its own, made the same way, each what one kind of element uses together.
type rare struct {
	styled                  any
	styledCount, beforeText int32
	hasAnswers              any
	scroll                  geom.Vec2
	shadow                  *Node

	below   *belowPart
	bars    *barsPart
	item    *itemPart
	lines   *linesPart
	picture *picturePart
	inner   *innerPart
	over    *overPart
	given   *givenPart

	edit        int32
	moved       bool
	placeholder bool
}

// belowPart is of a parent that the styles of its children ask or read, and of one of many
// children that lists those marked. It is also of one that children styled under it left, gone,
// until css next runs.
type belowPart struct {
	asked     any
	inherited any
	marked    []*Node
	gone      []*Node
}

// barsPart is of a scroll container whose bars are styled, or that remembers its size.
type barsPart struct {
	hover, pressed computed.BarPart
	inactive       bool
	remembers      bool
	stale          computed.BarStale
	remembered     geom.Vec2
	shown          *computed.StyledBars
	own            *computed.Computed
}

// itemPart is of a list item.
type itemPart struct {
	marker        *computed.Computed
	markerNode    *Node
	markerText    string
	ordinal       int
	counted       bool
	hasMarkerText bool
}

// linesPart is of a block whose first line or letter has a style of its own, and of an
// element whose text gives its direction.
type linesPart struct {
	firstLine           *computed.Computed
	lineBack            *Node
	firstLetter, letter *Node
	letterEnd           int
	styledDir           string
}

// picturePart is of an svg and of an img.
type picturePart struct {
	markup string
	// url is the address of the picture the markup makes under look.
	url  string
	look svgLook
	// drawing is what an svg holds, as text, nil until it is asked for, and version tells one
	// state of it from any other.
	drawing *drawing
	version uint64
	// edited is what version was given by the last change but for what the rules of the page came to.
	edited uint64
	// shape is what the rules of the page say of an element that is drawn in a picture, and
	// shapeSet of which properties.
	shape    string
	shapeSet computed.ShapeSet
	// copied is what a use shows, nil for what it names as that stands.
	copied *Copy

	// chosen is the picture an img shows in place of its src while
	// choosing, of density device pixels a point, and source the source
	// element it was chosen by, if any (Choose).
	chosen   string
	source   *Node
	density  float32
	choosing bool
	near     bool
}

// innerPart is of an element that holds a drawing or a Document of its own, of the root of a
// Document, of an element with a namespace ember does not know, or an attribute with one, of a
// processing instruction, of a template, of the host of a shadow tree, and of the fragment that
// hangs on either.
type innerPart struct {
	namespace      string
	namespaces     []string
	target         string
	content        *Node
	shadowRoot     *Node
	hangsOn        *Node
	canvas         any
	frame          any
	broken         error
	language       string
	guarded        bool
	clipped        bool
	root           bool
	silentNames    bool
	lending        *lending
	counts, firsts bool
}

// givenPart is what an element was given since it was written, by a person or by the
// program. It goes where the element goes: out of a page, back in, or into another.
type givenPart struct {
	// control holds what was typed, checked or picked.
	control any
	// retyped is whether the type of an input changed since control was made or looked at.
	retyped bool
	// offer is what a select offered as it was last looked at.
	offer any
	// uses is what was done to a field.
	uses uint8
	// focused is whether autofocus had its chance.
	focused bool
	// order is a grid's own order of its rows.
	order any
	// handlers are the node's callbacks.
	handlers any
	// form is a field's form where the program gave it one, and fields are a form's fields so
	// given (SetFormOf).
	form   *Node
	fields []*Node
}

// FormGiven is the form the program gave the field (SetFormOf), nil for none.
func (p *Pipeline) FormGiven() *Node {
	if p.rare == nil || p.rare.given == nil {
		return nil
	}

	return p.rare.given.form
}

func (p *Pipeline) SetFormGiven(form *Node) {
	if p.keepsGiven(form != nil) {
		p.rare.given.form = form
	}
}

// FieldsGiven are the fields the program gave the form (SetFormOf).
func (p *Pipeline) FieldsGiven() []*Node {
	if p.rare == nil || p.rare.given == nil {
		return nil
	}

	return p.rare.given.fields
}

func (p *Pipeline) SetFieldsGiven(fields []*Node) {
	if p.keepsGiven(len(fields) > 0) {
		p.rare.given.fields = fields
	}
}

// Handlers are the node's callbacks (decision 0057), kept by ui. Few nodes have any, and one of
// a control's keeps them beside what the control holds.
func (p *Pipeline) Handlers() any {
	if p.rare == nil || p.rare.given == nil {
		return nil
	}

	return p.rare.given.handlers
}

func (p *Pipeline) SetHandlers(kept any) {
	if p.keepsGiven(kept != nil) {
		p.rare.given.handlers = kept
	}
}

// overPart is of what shows over the page.
type overPart struct {
	topLayer uint64
	backdrop *Node
	carried  []*Node
	follow   any
}

// keeps reports whether the rare part is there to write in, made first where the value to
// write is some, one that is not zero.
func (p *Pipeline) keeps(some bool) bool { return made(&p.rare, some) }

func (p *Pipeline) keepsBelow(some bool) bool {
	return p.keeps(some) && made(&p.rare.below, some)
}

func (p *Pipeline) keepsBars(some bool) bool {
	return p.keeps(some) && made(&p.rare.bars, some)
}

func (p *Pipeline) keepsItem(some bool) bool {
	return p.keeps(some) && made(&p.rare.item, some)
}

func (p *Pipeline) keepsLines(some bool) bool {
	return p.keeps(some) && made(&p.rare.lines, some)
}

func (p *Pipeline) keepsPicture(some bool) bool {
	return p.keeps(some) && made(&p.rare.picture, some)
}

func (p *Pipeline) keepsInner(some bool) bool {
	return p.keeps(some) && made(&p.rare.inner, some)
}

func (p *Pipeline) keepsGiven(some bool) bool {
	return p.keeps(some) && made(&p.rare.given, some)
}

func (p *Pipeline) keepsOver(some bool) bool {
	return p.keeps(some) && made(&p.rare.over, some)
}

// made reports whether part is there, made first where some is set.
func made[T any](part **T, some bool) bool {
	if *part == nil && some {
		*part = new(T)
	}

	return *part != nil
}

// HasAnswers is what each :has() asked of the node answered when the styles that
// read it were worked out, kept by package selectors.
func (p *Pipeline) HasAnswers() any {
	if p.rare == nil {
		return nil
	}

	return p.rare.hasAnswers
}

func (p *Pipeline) SetHasAnswers(kept any) {
	if p.keeps(kept != nil) {
		p.rare.hasAnswers = kept
	}
}

// AskedBelow is what the styles of the node's children asked of it, with its answers, kept
// by package cascade.
func (p *Pipeline) AskedBelow() any {
	if p.rare == nil || p.rare.below == nil {
		return nil
	}

	return p.rare.below.asked
}

func (p *Pipeline) SetAskedBelow(kept any) {
	if p.keepsBelow(kept != nil) {
		p.rare.below.asked = kept
	}
}

// InheritedBelow is what the node's children read off it by an inherit of their own, kept
// by package cascade.
func (p *Pipeline) InheritedBelow() any {
	if p.rare == nil || p.rare.below == nil {
		return nil
	}

	return p.rare.below.inherited
}

func (p *Pipeline) SetInheritedBelow(kept any) {
	if p.keepsBelow(kept != nil) {
		p.rare.below.inherited = kept
	}
}

// Carried is what the engine draws of its own over the node (Carry).
func (p *Pipeline) Carried() []*Node {
	if p.rare == nil || p.rare.over == nil {
		return nil
	}

	return p.rare.over.carried
}

func (p *Pipeline) SetCarried(nodes []*Node) {
	if p.keepsOver(len(nodes) > 0) {
		p.rare.over.carried = nodes
	}
}

// StyledDir is, for an element of dir="auto" or a bdi, the direction
// its text had when css last styled it, "" for another element.
func (p *Pipeline) StyledDir() string {
	if p.rare == nil || p.rare.lines == nil {
		return ""
	}

	return p.rare.lines.styledDir
}

func (p *Pipeline) SetStyledDir(text string) {
	if p.keepsLines(text != "") {
		p.rare.lines.styledDir = text
	}
}

// TopLayer orders an open popover in the top layer, with the modal
// dialogs: the one shown last is the highest; 0 when it is not in it.
func (p *Pipeline) TopLayer() uint64 {
	if p.rare == nil || p.rare.over == nil {
		return 0
	}

	return p.rare.over.topLayer
}

func (p *Pipeline) SetTopLayer(order uint64) {
	if p.keepsOver(order != 0) {
		p.rare.over.topLayer = order
	}
}

// Scroll is a scroll container's offset, kept across layouts, which
// clamp it to the scrollable overflow and copy it to the Box.
func (p *Pipeline) Scroll() geom.Vec2 {
	if p.rare == nil {
		return geom.Vec2{}
	}

	return p.rare.scroll
}

func (p *Pipeline) SetScroll(at geom.Vec2) {
	if p.keeps(at != (geom.Vec2{})) {
		p.rare.scroll = at
	}
}

// Moved is set while the Document lists the node among what scrolled.
func (p *Pipeline) Moved() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.moved
}

func (p *Pipeline) SetMoved(on bool) {
	if p.keeps(on) {
		p.rare.moved = on
	}
}

// Remembered is the element's last remembered size, its content box
// inline then block as a rendering last showed it with
// contain-intrinsic-size: auto and its contents not skipped; Remembers
// says it has one.
func (p *Pipeline) Remembered() geom.Vec2 {
	if p.rare == nil || p.rare.bars == nil {
		return geom.Vec2{}
	}

	return p.rare.bars.remembered
}

func (p *Pipeline) Remembers() bool {
	if p.rare == nil || p.rare.bars == nil {
		return false
	}

	return p.rare.bars.remembers
}

func (p *Pipeline) SetRemembered(at geom.Vec2) {
	if p.keepsBars(at != (geom.Vec2{})) {
		p.rare.bars.remembered = at
	}
}

func (p *Pipeline) SetRemembers(on bool) {
	if p.keepsBars(on) {
		p.rare.bars.remembers = on
	}
}

// BarHover and BarPressed are the part of a scroll container's bars
// under the pointer and the one the left button holds, which its
// styled parts' :hover and :active read: the viewport's on the root.
func (p *Pipeline) BarHover() computed.BarPart {
	if p.rare == nil || p.rare.bars == nil {
		return 0
	}

	return p.rare.bars.hover
}

func (p *Pipeline) BarPressed() computed.BarPart {
	if p.rare == nil || p.rare.bars == nil {
		return 0
	}

	return p.rare.bars.pressed
}

func (p *Pipeline) SetBarHover(part computed.BarPart) {
	if p.keepsBars(part != 0) {
		p.rare.bars.hover = part
	}
}

func (p *Pipeline) SetBarPressed(part computed.BarPart) {
	if p.keepsBars(part != 0) {
		p.rare.bars.pressed = part
	}
}

// BarsShown are its styled bars as last shown, BarsStale the parts
// a change of BarHover or BarPressed has to restyle, BarsInactive
// whether the window was inactive then and BarsOwn its
// ::-webkit-scrollbar in no part's state: Chrome restyles the other
// parts only once the element's own style changes, that style of its
// bars with it, or the window's focus.
func (p *Pipeline) BarsShown() *computed.StyledBars {
	if p.rare == nil || p.rare.bars == nil {
		return nil
	}

	return p.rare.bars.shown
}

func (p *Pipeline) BarsStale() computed.BarStale {
	if p.rare == nil || p.rare.bars == nil {
		return computed.BarStale{}
	}

	return p.rare.bars.stale
}

func (p *Pipeline) BarsInactive() bool {
	if p.rare == nil || p.rare.bars == nil {
		return false
	}

	return p.rare.bars.inactive
}

func (p *Pipeline) BarsOwn() *computed.Computed {
	if p.rare == nil || p.rare.bars == nil {
		return nil
	}

	return p.rare.bars.own
}

func (p *Pipeline) SetBarsShown(bars *computed.StyledBars) {
	if p.keepsBars(bars != nil) {
		p.rare.bars.shown = bars
	}
}

func (p *Pipeline) SetBarsStale(parts computed.BarStale) {
	if p.keepsBars(parts != (computed.BarStale{})) {
		p.rare.bars.stale = parts
	}
}

func (p *Pipeline) SetBarsInactive(on bool) {
	if p.keepsBars(on) {
		p.rare.bars.inactive = on
	}
}

func (p *Pipeline) SetBarsOwn(st *computed.Computed) {
	if p.keepsBars(st != nil) {
		p.rare.bars.own = st
	}
}

// Shadow is the text an input, textarea or select shows: its value,
// the selected option's label, or its placeholder when Placeholder is
// set. The Document keeps it; layout lays it out as the element's only
// content, in place of its children, and export never writes it.
func (p *Pipeline) Shadow() *Node {
	if p.rare == nil {
		return nil
	}

	return p.rare.shadow
}

func (p *Pipeline) Placeholder() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.placeholder
}

func (p *Pipeline) SetShadow(n *Node) {
	if p.keeps(n != nil) {
		p.rare.shadow = n
	}
}

func (p *Pipeline) SetPlaceholder(on bool) {
	if p.keeps(on) {
		p.rare.placeholder = on
	}
}

// Backdrop is the node of the element's ::backdrop box (NewGenerated),
// nil while the element is out of the top layer or its backdrop shows
// nothing. css keeps it; export never writes it.
func (p *Pipeline) Backdrop() *Node {
	if p.rare == nil || p.rare.over == nil {
		return nil
	}

	return p.rare.over.backdrop
}

func (p *Pipeline) SetBackdrop(n *Node) {
	if p.keepsOver(n != nil) {
		p.rare.over.backdrop = n
	}
}

// FirstLine is the style of what the element holds on the first line
// of a block that has a ::first-line style: on that block, the style
// of its own text there; on an inline element or a ::before or ::after
// node inside it, the element's style on that line, inheriting from
// the first line's. A block whose first line is its parent's takes it
// too. nil elsewhere; css keeps it.
func (p *Pipeline) FirstLine() *computed.Computed {
	if p.rare == nil || p.rare.lines == nil {
		return nil
	}

	return p.rare.lines.firstLine
}

func (p *Pipeline) SetFirstLine(st *computed.Computed) {
	if p.keepsLines(st != nil) {
		p.rare.lines.firstLine = st
	}
}

// LineBack is, on a block whose first line has a background, the node
// of the box that paints it behind the line (NewGenerated).
func (p *Pipeline) LineBack() *Node {
	if p.rare == nil || p.rare.lines == nil {
		return nil
	}

	return p.rare.lines.lineBack
}

func (p *Pipeline) SetLineBack(n *Node) {
	if p.keepsLines(n != nil) {
		p.rare.lines.lineBack = n
	}
}

// FirstLetter is the node of a block's ::first-letter box while one is
// styled (NewGenerated). Letter is, on that node, the text node whose
// first letter it takes, and on that text node, the node; LetterEnd is
// where the letter, the punctuation round it and the spaces before it
// end in the text, in bytes. The node holds a text node of the letter.
func (p *Pipeline) FirstLetter() *Node {
	if p.rare == nil || p.rare.lines == nil {
		return nil
	}

	return p.rare.lines.firstLetter
}

func (p *Pipeline) Letter() *Node {
	if p.rare == nil || p.rare.lines == nil {
		return nil
	}

	return p.rare.lines.letter
}

func (p *Pipeline) LetterEnd() int {
	if p.rare == nil || p.rare.lines == nil {
		return 0
	}

	return p.rare.lines.letterEnd
}

func (p *Pipeline) SetFirstLetter(n *Node) {
	if p.keepsLines(n != nil) {
		p.rare.lines.firstLetter = n
	}
}

func (p *Pipeline) SetLetter(n *Node) {
	if p.keepsLines(n != nil) {
		p.rare.lines.letter = n
	}
}

func (p *Pipeline) SetLetterEnd(value int) {
	if p.keepsLines(value != 0) {
		p.rare.lines.letterEnd = value
	}
}

// Ordinal is a list item's number, the value of the list-item counter
// on it, and Counted that css worked it out.
func (p *Pipeline) Ordinal() int {
	if p.rare == nil || p.rare.item == nil {
		return 0
	}

	return p.rare.item.ordinal
}

func (p *Pipeline) Counted() bool {
	if p.rare == nil || p.rare.item == nil {
		return false
	}

	return p.rare.item.counted
}

func (p *Pipeline) SetOrdinal(value int) {
	if p.keepsItem(value != 0) {
		p.rare.item.ordinal = value
	}
}

func (p *Pipeline) SetCounted(on bool) {
	if p.keepsItem(on) {
		p.rare.item.counted = on
	}
}

// Counts is set on the root once something in its tree counts: css
// then keeps the counters of the whole tree. Firsts is set on it while
// some sheet styles a ::first-line or a ::first-letter, or did: css
// then keeps them through the tree.
func (p *Pipeline) Counts() bool {
	if p.rare == nil || p.rare.inner == nil {
		return false
	}

	return p.rare.inner.counts
}

func (p *Pipeline) Firsts() bool {
	if p.rare == nil || p.rare.inner == nil {
		return false
	}

	return p.rare.inner.firsts
}

func (p *Pipeline) SetCounts(on bool) {
	if p.keepsInner(on) {
		p.rare.inner.counts = on
	}
}

func (p *Pipeline) SetFirsts(on bool) {
	if p.keepsInner(on) {
		p.rare.inner.firsts = on
	}
}

// Language is the root's: the Document's language (SetLanguage).
func (p *Pipeline) Language() string {
	if p.rare == nil || p.rare.inner == nil {
		return ""
	}

	return p.rare.inner.language
}

func (p *Pipeline) SetLanguage(text string) {
	if p.keepsInner(text != "") {
		p.rare.inner.language = text
	}
}

// Namespace is the address of the element's namespace, where it is one ember does not know
// (NamespaceOf).
func (p *Pipeline) Namespace() string {
	if p.rare == nil || p.rare.inner == nil {
		return ""
	}

	return p.rare.inner.namespace
}

func (p *Pipeline) SetNamespace(address string) {
	if p.keepsInner(address != "") {
		p.rare.inner.namespace = address
	}
}

// Namespaces are the addresses, each once, of the namespaces the element's attributes were
// given that ember does not know. None leaves the list, whose places attributes keep.
func (p *Pipeline) Namespaces() []string {
	if p.rare == nil || p.rare.inner == nil {
		return nil
	}

	return p.rare.inner.namespaces
}

func (p *Pipeline) SetNamespaces(addresses []string) {
	if p.keepsInner(len(addresses) > 0) {
		p.rare.inner.namespaces = addresses
	}
}

// Target is the name of a processing instruction (NewOfKind).
func (p *Pipeline) Target() string {
	if p.rare == nil || p.rare.inner == nil {
		return ""
	}

	return p.rare.inner.target
}

func (p *Pipeline) SetTarget(name string) {
	if p.keepsInner(name != "") {
		p.rare.inner.target = name
	}
}

// Content is the fragment a template holds, once it was asked for (ContentOf).
func (p *Pipeline) Content() *Node {
	if p.rare == nil || p.rare.inner == nil {
		return nil
	}

	return p.rare.inner.content
}

func (p *Pipeline) SetContent(fragment *Node) {
	if p.keepsInner(fragment != nil) {
		p.rare.inner.content = fragment
	}
}

// ShadowRoot is the root of the shadow tree the element hosts (AttachShadow).
func (p *Pipeline) ShadowRoot() *Node {
	if p.rare == nil || p.rare.inner == nil {
		return nil
	}

	return p.rare.inner.shadowRoot
}

func (p *Pipeline) SetShadowRoot(root *Node) {
	if p.keepsInner(root != nil) {
		p.rare.inner.shadowRoot = root
	}
}

// HangsOn is what a fragment hangs on without being its child: the host of a shadow root, the
// template of a content.
func (p *Pipeline) HangsOn() *Node {
	if p.rare == nil || p.rare.inner == nil {
		return nil
	}

	return p.rare.inner.hangsOn
}

func (p *Pipeline) SetHangsOn(n *Node) {
	if p.keepsInner(n != nil) {
		p.rare.inner.hangsOn = n
	}
}

// Marker is the style of a list item's ::marker when a rule styles it,
// and MarkerText its content when that is not normal (HasMarkerText).
// MarkerNode stands for that ::marker while a rule styles it, as a
// generated node does, its transitions kept by it and its Shown what
// paint draws.
func (p *Pipeline) Marker() *computed.Computed {
	if p.rare == nil || p.rare.item == nil {
		return nil
	}

	return p.rare.item.marker
}

func (p *Pipeline) MarkerText() string {
	if p.rare == nil || p.rare.item == nil {
		return ""
	}

	return p.rare.item.markerText
}

func (p *Pipeline) HasMarkerText() bool {
	if p.rare == nil || p.rare.item == nil {
		return false
	}

	return p.rare.item.hasMarkerText
}

func (p *Pipeline) MarkerNode() *Node {
	if p.rare == nil || p.rare.item == nil {
		return nil
	}

	return p.rare.item.markerNode
}

// MarkerShown is the style n's ::marker shows, where a rule styles it: with its transitions,
// nil where none does.
func MarkerShown(n *Node) *computed.Computed {
	own := n.pipe.Marker()
	if own == nil {
		return nil
	}
	if g := n.pipe.MarkerNode(); g != nil && g.pipe.Shown != nil {
		return g.pipe.Shown
	}

	return own
}

func (p *Pipeline) SetMarker(st *computed.Computed) {
	if p.keepsItem(st != nil) {
		p.rare.item.marker = st
	}
}

func (p *Pipeline) SetMarkerText(text string) {
	if p.keepsItem(text != "") {
		p.rare.item.markerText = text
	}
}

func (p *Pipeline) SetHasMarkerText(on bool) {
	if p.keepsItem(on) {
		p.rare.item.hasMarkerText = on
	}
}

func (p *Pipeline) SetMarkerNode(n *Node) {
	if p.keepsItem(n != nil) {
		p.rare.item.markerNode = n
	}
}

// Markup is what an svg element holds, as SVG.
func (p *Pipeline) Markup() string {
	if p.rare == nil || p.rare.picture == nil {
		return ""
	}

	return p.rare.picture.markup
}

func (p *Pipeline) SetMarkup(text string) {
	if p.keepsPicture(text != "") {
		p.rare.picture.markup = text
	}
}

// Near is set on an img that loads lazily once it came near the
// viewport: it shows its picture from then on.
func (p *Pipeline) Near() bool {
	if p.rare == nil || p.rare.picture == nil {
		return false
	}

	return p.rare.picture.near
}

func (p *Pipeline) SetNear(on bool) {
	if p.keepsPicture(on) {
		p.rare.picture.near = on
	}
}

// Canvas is a canvas element's machine, made with it since it holds
// the game's drawing, for the Document to take as the element's.
func (p *Pipeline) Canvas() any {
	if p.rare == nil || p.rare.inner == nil {
		return nil
	}

	return p.rare.inner.canvas
}

func (p *Pipeline) SetCanvas(kept any) {
	if p.keepsInner(kept != nil) {
		p.rare.inner.canvas = kept
	}
}

// Control is the control a field, a button or another element with a behaviour stands for,
// kept by ui with what was typed, checked or picked in it.
func (p *Pipeline) Control() any {
	if p.rare == nil || p.rare.given == nil {
		return nil
	}

	return p.rare.given.control
}

func (p *Pipeline) SetControl(kept any) {
	if p.keepsGiven(kept != nil) {
		p.rare.given.control = kept
	}
}

// TakeRetyped reports whether the type of an input changed since its control was made or this
// was last asked.
func (p *Pipeline) TakeRetyped() bool {
	if p.rare == nil || p.rare.given == nil || !p.rare.given.retyped {
		return false
	}
	p.rare.given.retyped = false

	return true
}

func (n *Node) typeWritten() {
	if n.tag == Input && n.pipe.Control() != nil {
		n.pipe.rare.given.retyped = true
	}
}

// Offer is what a select offered as ui last looked at it.
func (p *Pipeline) Offer() any {
	if p.rare == nil || p.rare.given == nil {
		return nil
	}

	return p.rare.given.offer
}

func (p *Pipeline) SetOffer(kept any) {
	if p.keepsGiven(kept != nil) {
		p.rare.given.offer = kept
	}
}

// Uses is what was done to a field since it was made, as ui counts it.
func (p *Pipeline) Uses() uint8 {
	if p.rare == nil || p.rare.given == nil {
		return 0
	}

	return p.rare.given.uses
}

func (p *Pipeline) SetUses(uses uint8) {
	if p.keepsGiven(uses != 0) {
		p.rare.given.uses = uses
	}
}

// Autofocused is whether an element with autofocus had its one chance of the focus.
func (p *Pipeline) Autofocused() bool {
	return p.rare != nil && p.rare.given != nil && p.rare.given.focused
}

func (p *Pipeline) SetAutofocused(on bool) {
	if p.keepsGiven(on) {
		p.rare.given.focused = on
	}
}

// Order is how a program has a grid order its rows, kept by ui; nil for the default.
func (p *Pipeline) Order() any {
	if p.rare == nil || p.rare.given == nil {
		return nil
	}

	return p.rare.given.order
}

func (p *Pipeline) SetOrder(compare any) {
	if p.keepsGiven(compare != nil) {
		p.rare.given.order = compare
	}
}

// Frame is the Document an iframe shows, kept by ui; Guarded is
// whether a panic of that Document stops at the iframe, and Broken
// the one that did.
func (p *Pipeline) Frame() any {
	if p.rare == nil || p.rare.inner == nil {
		return nil
	}

	return p.rare.inner.frame
}

func (p *Pipeline) Guarded() bool {
	if p.rare == nil || p.rare.inner == nil {
		return false
	}

	return p.rare.inner.guarded
}

func (p *Pipeline) Broken() error {
	if p.rare == nil || p.rare.inner == nil {
		return nil
	}

	return p.rare.inner.broken
}

func (p *Pipeline) SetFrame(kept any) {
	if p.keepsInner(kept != nil) {
		p.rare.inner.frame = kept
	}
}

func (p *Pipeline) SetGuarded(on bool) {
	if p.keepsInner(on) {
		p.rare.inner.guarded = on
	}
}

// Clipped is of the root element of a Document in an iframe: whether the Document is
// drawn under the clips round the iframe, not under none and cut to the iframe after.
func (p *Pipeline) Clipped() bool {
	if p.rare == nil || p.rare.inner == nil {
		return false
	}

	return p.rare.inner.clipped
}

func (p *Pipeline) SetClipped(on bool) {
	if p.keepsInner(on) {
		p.rare.inner.clipped = on
	}
}

func (p *Pipeline) SetBroken(err error) {
	if p.keepsInner(err != nil) {
		p.rare.inner.broken = err
	}
}

// Root marks the html element of a Document, which an iframe moved
// into keeps what it showed.
func (p *Pipeline) Root() bool {
	if p.rare == nil || p.rare.inner == nil {
		return false
	}

	return p.rare.inner.root
}

func (p *Pipeline) SetRoot(on bool) {
	if p.keepsInner(on) {
		p.rare.inner.root = on
	}
}

// SilentNames is set on the Root of a Document whose elements get no
// behaviour from their roles and data- attributes, a page's scripts
// giving them theirs.
func (p *Pipeline) SilentNames() bool {
	if p.rare == nil || p.rare.inner == nil {
		return false
	}

	return p.rare.inner.silentNames
}

func (p *Pipeline) SetSilentNames(on bool) {
	if p.keepsInner(on) {
		p.rare.inner.silentNames = on
	}
}

// Styled is the declarations the node is given typed, StyledCount of
// them in the order they were written, kept by package rules. The first
// BeforeText of them were written before the style attribute's text,
// which wins over them; the others win over it.
func (p *Pipeline) Styled() any {
	if p.rare == nil {
		return nil
	}

	return p.rare.styled
}

func (p *Pipeline) StyledCount() int32 {
	if p.rare == nil {
		return 0
	}

	return p.rare.styledCount
}

func (p *Pipeline) BeforeText() int32 {
	if p.rare == nil {
		return 0
	}

	return p.rare.beforeText
}

// SetStyled replaces what Styled, StyledCount and BeforeText say.
func (p *Pipeline) SetStyled(declarations any, count, beforeText int32) {
	if p.keeps(declarations != nil || count != 0 || beforeText != 0) {
		p.rare.styled = declarations
		p.rare.styledCount = count
		p.rare.beforeText = beforeText
	}
}

// Follow is the entity the node follows on screen, kept by ui.
func (p *Pipeline) Follow() any {
	if p.rare == nil || p.rare.over == nil {
		return nil
	}

	return p.rare.over.follow
}

func (p *Pipeline) SetFollow(kept any) {
	if p.keepsOver(kept != nil) {
		p.rare.over.follow = kept
	}
}

// Edit is the edit a menu item makes to the text field the menus took
// the focus from, kept by ui (Edits); 0 for none.
func (p *Pipeline) Edit() int {
	if p.rare == nil {
		return 0
	}

	return int(p.rare.edit)
}

func (p *Pipeline) SetEdit(value int) {
	if p.keeps(value != 0) {
		p.rare.edit = int32(value) //nolint:gosec // one of the few edits of ui
	}
}
