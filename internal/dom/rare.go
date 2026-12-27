package dom

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// rare is the part of a Pipeline that few nodes use: a scroll container, a field, a list
// item, a picture. Pipeline has a method to read each field and one to set it, which say
// what it is. A node without this part reads as zero, and a zero set on it makes none.
type rare struct {
	hasAnswers           any
	askedBelow           any
	inheritedBelow       any
	carried              []*Node
	styledDir            string
	topLayer             uint64
	scroll               geom.Vec2
	moved                bool
	remembered           geom.Vec2
	remembers            bool
	barHover, barPressed computed.BarPart
	barsShown            *computed.StyledBars
	barsStale            computed.BarStale
	barsInactive         bool
	barsOwn              *computed.Computed
	shadow               *Node
	placeholder          bool
	backdrop             *Node
	firstLine            *computed.Computed
	lineBack             *Node
	firstLetter, letter  *Node
	letterEnd            int
	ordinal              int
	counted              bool
	counts, firsts       bool
	language             string
	marker               *computed.Computed
	markerText           string
	hasMarkerText        bool
	markerNode           *Node
	markup               string
	// picture is the address of the picture the markup makes in the colour pictured.
	picture  string
	pictured color.Color

	// chosen is the picture an img shows in place of its src while
	// choosing, of density device pixels a point, and source the source
	// element it was chosen by, if any (Choose).
	chosen                  string
	density                 float32
	choosing                bool
	source                  *Node
	near                    bool
	canvas                  any
	frame                   any
	guarded                 bool
	broken                  error
	root                    bool
	silentNames             bool
	styled                  any
	styledCount, beforeText int32
	follow                  any
	edit                    int
}

// keeps reports whether the rare part is there to write in, made first where the value to
// write is some, one that is not zero.
func (p *Pipeline) keeps(some bool) bool {
	if p.rare == nil && some {
		p.rare = &rare{}
	}

	return p.rare != nil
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
	if p.rare == nil {
		return nil
	}

	return p.rare.askedBelow
}

func (p *Pipeline) SetAskedBelow(kept any) {
	if p.keeps(kept != nil) {
		p.rare.askedBelow = kept
	}
}

// InheritedBelow is what the node's children read off it by an inherit of their own, kept
// by package cascade.
func (p *Pipeline) InheritedBelow() any {
	if p.rare == nil {
		return nil
	}

	return p.rare.inheritedBelow
}

func (p *Pipeline) SetInheritedBelow(kept any) {
	if p.keeps(kept != nil) {
		p.rare.inheritedBelow = kept
	}
}

// Carried is what the engine draws of its own over the node (Carry).
func (p *Pipeline) Carried() []*Node {
	if p.rare == nil {
		return nil
	}

	return p.rare.carried
}

func (p *Pipeline) SetCarried(nodes []*Node) {
	if p.keeps(len(nodes) > 0) {
		p.rare.carried = nodes
	}
}

// StyledDir is, for an element of dir="auto" or a bdi, the direction
// its text had when css last styled it, "" for another element.
func (p *Pipeline) StyledDir() string {
	if p.rare == nil {
		return ""
	}

	return p.rare.styledDir
}

func (p *Pipeline) SetStyledDir(text string) {
	if p.keeps(text != "") {
		p.rare.styledDir = text
	}
}

// TopLayer orders an open popover in the top layer, with the modal
// dialogs: the one shown last is the highest; 0 when it is not in it.
func (p *Pipeline) TopLayer() uint64 {
	if p.rare == nil {
		return 0
	}

	return p.rare.topLayer
}

func (p *Pipeline) SetTopLayer(order uint64) {
	if p.keeps(order != 0) {
		p.rare.topLayer = order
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
	if p.rare == nil {
		return geom.Vec2{}
	}

	return p.rare.remembered
}

func (p *Pipeline) Remembers() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.remembers
}

func (p *Pipeline) SetRemembered(at geom.Vec2) {
	if p.keeps(at != (geom.Vec2{})) {
		p.rare.remembered = at
	}
}

func (p *Pipeline) SetRemembers(on bool) {
	if p.keeps(on) {
		p.rare.remembers = on
	}
}

// BarHover and BarPressed are the part of a scroll container's bars
// under the pointer and the one the left button holds, which its
// styled parts' :hover and :active read: the viewport's on the root.
func (p *Pipeline) BarHover() computed.BarPart {
	if p.rare == nil {
		return 0
	}

	return p.rare.barHover
}

func (p *Pipeline) BarPressed() computed.BarPart {
	if p.rare == nil {
		return 0
	}

	return p.rare.barPressed
}

func (p *Pipeline) SetBarHover(part computed.BarPart) {
	if p.keeps(part != 0) {
		p.rare.barHover = part
	}
}

func (p *Pipeline) SetBarPressed(part computed.BarPart) {
	if p.keeps(part != 0) {
		p.rare.barPressed = part
	}
}

// BarsShown are its styled bars as last shown, BarsStale the parts
// a change of BarHover or BarPressed has to restyle, BarsInactive
// whether the window was inactive then and BarsOwn its
// ::-webkit-scrollbar in no part's state: Chrome restyles the other
// parts only once the element's own style changes, that style of its
// bars with it, or the window's focus.
func (p *Pipeline) BarsShown() *computed.StyledBars {
	if p.rare == nil {
		return nil
	}

	return p.rare.barsShown
}

func (p *Pipeline) BarsStale() computed.BarStale {
	if p.rare == nil {
		return computed.BarStale{}
	}

	return p.rare.barsStale
}

func (p *Pipeline) BarsInactive() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.barsInactive
}

func (p *Pipeline) BarsOwn() *computed.Computed {
	if p.rare == nil {
		return nil
	}

	return p.rare.barsOwn
}

func (p *Pipeline) SetBarsShown(bars *computed.StyledBars) {
	if p.keeps(bars != nil) {
		p.rare.barsShown = bars
	}
}

func (p *Pipeline) SetBarsStale(parts computed.BarStale) {
	if p.keeps(parts != (computed.BarStale{})) {
		p.rare.barsStale = parts
	}
}

func (p *Pipeline) SetBarsInactive(on bool) {
	if p.keeps(on) {
		p.rare.barsInactive = on
	}
}

func (p *Pipeline) SetBarsOwn(st *computed.Computed) {
	if p.keeps(st != nil) {
		p.rare.barsOwn = st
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
	if p.rare == nil {
		return nil
	}

	return p.rare.backdrop
}

func (p *Pipeline) SetBackdrop(n *Node) {
	if p.keeps(n != nil) {
		p.rare.backdrop = n
	}
}

// FirstLine is the style of what the element holds on the first line
// of a block that has a ::first-line style: on that block, the style
// of its own text there; on an inline element or a ::before or ::after
// node inside it, the element's style on that line, inheriting from
// the first line's. A block whose first line is its parent's takes it
// too. nil elsewhere; css keeps it.
func (p *Pipeline) FirstLine() *computed.Computed {
	if p.rare == nil {
		return nil
	}

	return p.rare.firstLine
}

func (p *Pipeline) SetFirstLine(st *computed.Computed) {
	if p.keeps(st != nil) {
		p.rare.firstLine = st
	}
}

// LineBack is, on a block whose first line has a background, the node
// of the box that paints it behind the line (NewGenerated).
func (p *Pipeline) LineBack() *Node {
	if p.rare == nil {
		return nil
	}

	return p.rare.lineBack
}

func (p *Pipeline) SetLineBack(n *Node) {
	if p.keeps(n != nil) {
		p.rare.lineBack = n
	}
}

// FirstLetter is the node of a block's ::first-letter box while one is
// styled (NewGenerated). Letter is, on that node, the text node whose
// first letter it takes, and on that text node, the node; LetterEnd is
// where the letter, the punctuation round it and the spaces before it
// end in the text, in bytes. The node holds a text node of the letter.
func (p *Pipeline) FirstLetter() *Node {
	if p.rare == nil {
		return nil
	}

	return p.rare.firstLetter
}

func (p *Pipeline) Letter() *Node {
	if p.rare == nil {
		return nil
	}

	return p.rare.letter
}

func (p *Pipeline) LetterEnd() int {
	if p.rare == nil {
		return 0
	}

	return p.rare.letterEnd
}

func (p *Pipeline) SetFirstLetter(n *Node) {
	if p.keeps(n != nil) {
		p.rare.firstLetter = n
	}
}

func (p *Pipeline) SetLetter(n *Node) {
	if p.keeps(n != nil) {
		p.rare.letter = n
	}
}

func (p *Pipeline) SetLetterEnd(value int) {
	if p.keeps(value != 0) {
		p.rare.letterEnd = value
	}
}

// Ordinal is a list item's number, the value of the list-item counter
// on it, and Counted that css worked it out.
func (p *Pipeline) Ordinal() int {
	if p.rare == nil {
		return 0
	}

	return p.rare.ordinal
}

func (p *Pipeline) Counted() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.counted
}

func (p *Pipeline) SetOrdinal(value int) {
	if p.keeps(value != 0) {
		p.rare.ordinal = value
	}
}

func (p *Pipeline) SetCounted(on bool) {
	if p.keeps(on) {
		p.rare.counted = on
	}
}

// Counts is set on the root once something in its tree counts: css
// then keeps the counters of the whole tree. Firsts is set on it while
// some sheet styles a ::first-line or a ::first-letter, or did: css
// then keeps them through the tree.
func (p *Pipeline) Counts() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.counts
}

func (p *Pipeline) Firsts() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.firsts
}

func (p *Pipeline) SetCounts(on bool) {
	if p.keeps(on) {
		p.rare.counts = on
	}
}

func (p *Pipeline) SetFirsts(on bool) {
	if p.keeps(on) {
		p.rare.firsts = on
	}
}

// Language is the root's: the Document's language (SetLanguage).
func (p *Pipeline) Language() string {
	if p.rare == nil {
		return ""
	}

	return p.rare.language
}

func (p *Pipeline) SetLanguage(text string) {
	if p.keeps(text != "") {
		p.rare.language = text
	}
}

// Marker is the style of a list item's ::marker when a rule styles it,
// and MarkerText its content when that is not normal (HasMarkerText).
// MarkerNode stands for that ::marker while a rule styles it, as a
// generated node does, its transitions kept by it and its Shown what
// paint draws.
func (p *Pipeline) Marker() *computed.Computed {
	if p.rare == nil {
		return nil
	}

	return p.rare.marker
}

func (p *Pipeline) MarkerText() string {
	if p.rare == nil {
		return ""
	}

	return p.rare.markerText
}

func (p *Pipeline) HasMarkerText() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.hasMarkerText
}

func (p *Pipeline) MarkerNode() *Node {
	if p.rare == nil {
		return nil
	}

	return p.rare.markerNode
}

func (p *Pipeline) SetMarker(st *computed.Computed) {
	if p.keeps(st != nil) {
		p.rare.marker = st
	}
}

func (p *Pipeline) SetMarkerText(text string) {
	if p.keeps(text != "") {
		p.rare.markerText = text
	}
}

func (p *Pipeline) SetHasMarkerText(on bool) {
	if p.keeps(on) {
		p.rare.hasMarkerText = on
	}
}

func (p *Pipeline) SetMarkerNode(n *Node) {
	if p.keeps(n != nil) {
		p.rare.markerNode = n
	}
}

// Markup is what an svg element holds, as SVG.
func (p *Pipeline) Markup() string {
	if p.rare == nil {
		return ""
	}

	return p.rare.markup
}

func (p *Pipeline) SetMarkup(text string) {
	if p.keeps(text != "") {
		p.rare.markup = text
	}
}

// Near is set on an img that loads lazily once it came near the
// viewport: it shows its picture from then on.
func (p *Pipeline) Near() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.near
}

func (p *Pipeline) SetNear(on bool) {
	if p.keeps(on) {
		p.rare.near = on
	}
}

// Canvas is a canvas element's machine, made with it since it holds
// the game's drawing, for the Document to take as the element's.
func (p *Pipeline) Canvas() any {
	if p.rare == nil {
		return nil
	}

	return p.rare.canvas
}

func (p *Pipeline) SetCanvas(kept any) {
	if p.keeps(kept != nil) {
		p.rare.canvas = kept
	}
}

// Frame is the Document an iframe shows, kept by ui; Guarded is
// whether a panic of that Document stops at the iframe, and Broken
// the one that did.
func (p *Pipeline) Frame() any {
	if p.rare == nil {
		return nil
	}

	return p.rare.frame
}

func (p *Pipeline) Guarded() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.guarded
}

func (p *Pipeline) Broken() error {
	if p.rare == nil {
		return nil
	}

	return p.rare.broken
}

func (p *Pipeline) SetFrame(kept any) {
	if p.keeps(kept != nil) {
		p.rare.frame = kept
	}
}

func (p *Pipeline) SetGuarded(on bool) {
	if p.keeps(on) {
		p.rare.guarded = on
	}
}

func (p *Pipeline) SetBroken(err error) {
	if p.keeps(err != nil) {
		p.rare.broken = err
	}
}

// Root marks the html element of a Document, which an iframe moved
// into keeps what it showed.
func (p *Pipeline) Root() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.root
}

func (p *Pipeline) SetRoot(on bool) {
	if p.keeps(on) {
		p.rare.root = on
	}
}

// SilentNames is set on the Root of a Document whose elements get no
// behaviour from their roles and data- attributes, a page's scripts
// giving them theirs.
func (p *Pipeline) SilentNames() bool {
	if p.rare == nil {
		return false
	}

	return p.rare.silentNames
}

func (p *Pipeline) SetSilentNames(on bool) {
	if p.keeps(on) {
		p.rare.silentNames = on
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
	if p.rare == nil {
		return nil
	}

	return p.rare.follow
}

func (p *Pipeline) SetFollow(kept any) {
	if p.keeps(kept != nil) {
		p.rare.follow = kept
	}
}

// Edit is the edit a menu item makes to the text field the menus took
// the focus from, kept by ui (Edits); 0 for none.
func (p *Pipeline) Edit() int {
	if p.rare == nil {
		return 0
	}

	return p.rare.edit
}

func (p *Pipeline) SetEdit(value int) {
	if p.keeps(value != 0) {
		p.rare.edit = value
	}
}
