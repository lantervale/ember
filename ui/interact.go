package ui

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/keytrace"
	"github.com/lantervale/ember/internal/textedit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/layout"
	"github.com/lantervale/ember/ui/paint"
	"github.com/lantervale/ember/world"
)

// interaction is what the pointer, the keys and the focus are doing to a
// Document.
type interaction struct {
	owner owner
	// pendingFocus is the element a Focus asked for before it could take
	// the focus, given it at the next retarget where it can.
	pendingFocus *Node
	// pendingReveal is the element a ScrollIntoView or a ScrollToStart
	// asked to show, and revealStart whether at the start of its scrollers.
	pendingReveal *Node
	revealStart   bool
	// opening is set by ShowModal: the keys and pad buttons down at the
	// next read, openKeys and openPad, opened the modal and act in it only
	// once released.
	opening  bool
	openKeys []input.Key
	openPad  []input.GamepadButton
	// controls are the elements with a machine the last walk of the tree
	// found in it, in tree order.
	controls []*Node
	// targeted is whether the focus was given its targets once, and
	// retargeting whether the last interact changed something, laid out
	// only after the targets were taken.
	targeted, retargeting bool
	// candidates are the elements that take the focus as the tree and its
	// attributes stand, and shows the tabs and reset buttons that show or
	// hide what they control: found again when restructure, set with the
	// list of controls when a change may move them (relists). targets are the focus's targets,
	// two in turn, so the focus reads the last while the next is made.
	candidates []candidate
	shows      []*Node
	// asking are the elements of a page with autofocus, whether they take the focus or not,
	// and autofocusOver whether the page's one chance to give it went (autofocusPage).
	asking        []*Node
	autofocusOver bool
	// radios are the named radio inputs of that walk, in tree order, group
	// the buffer their groups are read in, and grouped counts the walks of
	// the tree a radio's group was read by, for tests.
	radios, group []*Node
	grouped       int
	// chosen is the checked radio of each named group of the page when it last changed, and
	// radiosSettled that change (settleRadios).
	chosen        map[radioKey]*Node
	radiosSettled uint64
	// shortcutItems are the menu items with aria-keyshortcuts, parsed their
	// keys as last read.
	shortcutItems []*Node
	parsed        map[*Node]parsedKeys
	// armed is the keys that choose an item with the modifiers last held,
	// captured each frame.
	armed       []int
	restructure bool
	targets     [2][]control.Target[*Node]
	flip        int
	focus       control.Focus[*Node]
	// spaced is what Space went down on and is held on, in a page for browsers, and the elements
	// round it.
	spaced []*Node
	// hovered and pressed are the element chains under the pointer and
	// held by its left button, innermost first.
	hovered, pressed []*Node
	// overParts are the parts of hovered[0] under the pointer, and
	// pressedParts those of pressed[0] a press began on, as its part
	// states; grab is how far along its track a press on a range's thumb
	// was from the value, which a drag keeps.
	overParts, pressedParts dom.State
	grab                    float64
	// clickPrevented is set until the next interaction is over (PreventClick).
	clickPrevented bool
	// pointerClick is the element a pointer click is on while it is
	// handled, and lastClick, lastClickAt and clicks the run of clicks it
	// counts in (Clicked.Clicks).
	pointerClick, lastClick *Node
	lastClickAt             float32
	clicks                  int
	textClicks              textClicks
	// pointerAt is where the pointer was this frame, in the Document's
	// space.
	pointerAt geom.Vec2
	// letGoFurther is whether the left button came up this frame further than where the
	// last one saw it: what it held goes there first, as a browser has the move before
	// the release.
	letGoFurther bool
	// stated are the elements states() gave a pointer or focus state, and
	// within those the focus is in, its own and its ancestors.
	stated   []*Node
	within   []*Node
	fragment *Node
	platform textedit.Platform
	events   []any
	// scrolls are the scroll containers' thumb drags, and dragging the
	// container whose thumb the pointer holds.
	// pinned are pseudo-classes a test page holds on, so a still
	// picture shows a hovered or focused look (assets.Pin).
	pinned   map[*Node]dom.State
	scrolls  map[*Node]*paint.Scrolling
	dragging *Node
	// resizing is a box dragged by its resizer (resizer.go).
	resizing *resizeDrag
	// trackHeld is a click held on a scrollbar's track (scrollmotion.go).
	trackHeld *trackHold
	// barOn is the scroll container whose styled bars the pointer is on,
	// and barHeld the one whose part the left button presses (barstates.go).
	barOn, barHeld *Node
	// scrollers are the scroll containers' snaps, glides and wheel
	// gestures (snap.go).
	scrollers map[*Node]*scrollerState
	// moved are the elements whose content was scrolled, in the order it
	// first was (Scrolled).
	moved []*Node
	// scrolled is set when input moved a scroll offset since the last
	// layout, so the boxes\' rects are copied again.
	scrolled bool
	// pressOpened is the menu title or select a press opened, until its
	// release: over an item or option it chooses it, back on the opener it
	// leaves the menu open, over nothing it closes it (pressOpen). As with
	// native menus, the release skips the opener's own click: an OnClick
	// or Clicked on a menu bar title doesn't fire for a press and release
	// on it.
	pressOpened *Node
	// listPressed is the listbox a press on one of its options began on,
	// until its release, and listHeld how the pointer went since.
	listPressed *Node
	listHeld    listHold
	// drag is a press on a Draggable element, a drag once past dragStart;
	// rightPressed the element the right button went down on (decision 0062).
	drag         *dragState
	rightPressed *Node
	// slide is how far up the page is drawn, clear of a phone's keyboard.
	slide keyboardSlide
	// finger is a finger down in what scrolls, nil for none.
	finger *fingerPress
	// controlClick is a left press with Control on macOS, a right one.
	controlClick bool
	// capture is the element holding the pointer, and releasing set once
	// the buttons are up, to let go of it after the release's callbacks.
	capture   *Node
	releasing bool
	// pointerWas is where the pointer was the last frame, once
	// pointerMoved, for PointerMoved.
	pointerWas   geom.Vec2
	pointerMoved bool
	// dragPressed, dragPressAt and dragPressFrom are the last press in a
	// drag region (app-region), when and where, for the double click that
	// follows it.
	dragPressed   bool
	dragPressAt   float32
	dragPressFrom geom.Vec2
	// caretSeen is the focused text field's caret and length the last
	// time it was scrolled into view (followCaret).
	caretSeen caretState
	// modals are the dialogs open modal, the newest last; focusing is a
	// dialog just shown, until its focus (and trap, when modal) is set.
	modals   []*Node
	focusing *Node
	// popovers are the auto and hint popovers open, the newest last, and
	// openPopovers each open popover's state.
	popovers     []*Node
	openPopovers map[*Node]*popover
	popoverPress popoverPress
	// leavingTop are the popovers hidden while an overlay transition may
	// still hold them in the top layer, until their style says otherwise.
	leavingTop map[*Node]bool
	// menuFocus is a menu opened from the keys whose first item (last with
	// menuFocusLast) takes the focus once it is laid out.
	menuFocus     *Node
	menuFocusLast bool
	// menuField is the text field the focus left for the menus it is in,
	// which their edit items edit (Edits).
	menuField *Node
	// suggests are the shortcode fields' offers.
	suggests map[*Node]*suggestions
	// revealing is a grid row the game selected, scrolled into view once
	// laid out.
	revealing *Node
	// lastPress is the grid row or listbox option clicked last, at
	// lastPressAt on the clock, for a double click.
	lastPress   *Node
	lastPressAt float32
	// letters are those typed in a grid or a listbox (typedPick).
	letters letters
	// held is a window dragged by its bar or an edge; raised is the window raised last,
	// at raisedZ.
	held    *windowDrag
	raised  *Node
	raisedZ int
	// sel is the text selected outside the fields (decision 0090).
	sel selecting
	// textDragged is what the drag selecting text, in a field or not, scrolls.
	textDragged dragScroll
	// textDrag is a press inside a selection and the drag of its text
	// (decision 0222).
	textDrag textDrag
	// touchSel is a finger selecting on a touchscreen and the handles it
	// shows.
	touchSel touchSelecting
	// title is the title attribute's tooltip.
	title titleTip
}

// navKeys and navPad are what focus navigation reads while it shows.
//
//nolint:gochecknoglobals // read-only key tables, built once
var (
	navKeys = []int{int(input.KeyUp), int(input.KeyDown), int(input.KeyLeft), int(input.KeyRight),
		int(input.KeyTab), int(input.KeyEnter), int(input.KeySpace), int(input.KeyEscape)}
	navPad = []int{int(input.GamepadUp), int(input.GamepadDown), int(input.GamepadLeft), int(input.GamepadRight),
		int(input.GamepadLeftStickLeft), int(input.GamepadLeftStickRight),
		int(input.GamepadLeftStickUp), int(input.GamepadLeftStickDown),
		int(input.GamepadSouth), int(input.GamepadEast)}
	intentKeys = []input.Key{
		input.KeyEnter, input.KeyPadEnter, input.KeySpace, input.KeyEscape, input.KeyUp, input.KeyDown,
		input.KeyLeft, input.KeyRight, input.KeyHome, input.KeyEnd, input.KeyPageUp, input.KeyPageDown}
	// keyPad are the pad buttons focus navigation leaves, reported as KeyPressed.
	keyPad = []input.GamepadButton{input.GamepadWest, input.GamepadNorth, input.GamepadLeftShoulder,
		input.GamepadRightShoulder, input.GamepadLeftTrigger, input.GamepadRightTrigger, input.GamepadBack,
		input.GamepadStart}
	intentPad = []input.GamepadButton{input.GamepadSouth, input.GamepadEast, input.GamepadUp, input.GamepadDown,
		input.GamepadLeft, input.GamepadRight, input.GamepadLeftStickUp, input.GamepadLeftStickDown,
		input.GamepadLeftStickLeft, input.GamepadLeftStickRight}
)

func (d *Document) focused() *Node { return d.focus.Key() }

// Focused reports whether n holds its window's focus.
func (d *Document) Focused(n *Node) bool { return n != nil && d.focused() == n }

// FocusedElement is the element of d that Focused reports, nil for none
// and for one that left d.
func (d *Document) FocusedElement() *Node {
	n := d.focused()
	if n == nil || !d.inDocument(n) {
		return nil
	}

	return n
}

// Focus gives n the focus, shown as when reached by Tab. One that can't
// take it yet, such as an element shown this frame and not laid out, gets
// it at the first layout where it can, unless another Focus came first or
// n has left the Document by then.
func (d *Document) Focus(n *Node) {
	d.askedOf()
	d.pendingFocus = nil
	if d.scrollStop(n) {
		d.targetScrollStops()
	}
	if !d.moveFocus(func() bool { return d.focus.Set(n, true) }) {
		d.pendingFocus = n
	}
}

// Blur takes the focus from the element holding it, as the DOM's blur(): a
// text field commits its edit, emitting Changed when it changed, and the
// keys are the game's again. A Focus waiting for its element is dropped
// (decision 0142).
func (d *Document) Blur() {
	d.pendingFocus = nil
	d.moveFocus(func() bool { d.focus.Blur(); return true })
}

// ScrollIntoView scrolls the containers holding n by the least that shows
// it, as the DOM's scrollIntoView({block: "nearest"}). An element not laid
// out yet, such as one shown this frame, is shown once it is; one that
// leaves the Document first is forgotten.
func (d *Document) ScrollIntoView(n *Node) { d.pendingReveal, d.revealStart = n, false }

// ScrollToStart scrolls the containers holding n so that its top is at
// the top of each one's view, as far as each scrolls, as the DOM's
// scrollIntoView() and a browser going to a fragment: across, it comes in
// by its nearest edge. It waits for an element not laid out yet as
// ScrollIntoView does, and the last of the two asked in a frame is done.
func (d *Document) ScrollToStart(n *Node) { d.pendingReveal, d.revealStart = n, true }

// SetTarget makes n the Document's target, the element :target matches,
// as a browser does the one a fragment names (nil for none); it scrolls
// nothing, which ScrollToStart does.
func (d *Document) SetTarget(n *Node) {
	if d.fragment != nil {
		dom.SetState(d.fragment, dom.Target, false)
	}
	d.fragment = n
	if n != nil {
		dom.SetState(n, dom.Target, true)
	}
}

// Target is the element SetTarget last made the Document's target.
func (d *Document) Target() *Node { return d.fragment }

// Scroll is how far n's content is scrolled, in the Document's own points,
// before its zoom: the viewport's for the root element (HTML) of a
// Document with ScrollingViewport, zero for an element that scrolls
// nothing.
func (d *Document) Scroll(n *Node) geom.Vec2 {
	if d.tree != nil {
		if b := d.scroller(n); b != nil {
			return b.Scroll
		}
	}
	return dom.Data(n).Scroll()
}

// SetScroll scrolls n's content to off, kept within what n scrolls, as
// the DOM's scrollTo: at once for an element laid out, at its first
// layout for another, where a page shown again is put back where it was
// left. A snap container lands on the snap position nearest off, and one
// of scroll-behavior: smooth glides there on the Document's clock.
// Nothing else scrolls, and a ScrollIntoView or ScrollToStart still
// waited for comes after it.
func (d *Document) SetScroll(n *Node, off geom.Vec2) {
	d.scrollNode(n, off, false)
}

// Scrolled lists the elements of the Document whose content was scrolled
// since it was made, whatever scrolled it, in the order each first was:
// one back where it began is still listed, and every other is where its
// layout put it. The viewport is the root element (HTML). A program that
// follows every scroll compares Scroll of these alone.
func (d *Document) Scrolled() []*Node {
	d.forgetMoved()
	return slices.Clone(d.moved)
}

// noteMoved adds n to what Scrolled lists.
func (d *Document) noteMoved(n *Node) {
	data := dom.Data(n)
	if data.Moved() {
		return
	}
	data.SetMoved(true)
	d.moved = append(d.moved, n)
}

// forgetMoved lets go of those that left the Document.
func (d *Document) forgetMoved() {
	d.moved = slices.DeleteFunc(d.moved, func(n *Node) bool {
		gone := !d.inDocument(n)
		if gone {
			dom.Data(n).SetMoved(false)
		}
		return gone
	})
}

// ScrollUnderWay reports whether a scroll of n's content is not over: a
// glide on its way, a trackpad's gesture not settled yet, or a press that
// holds its scrollbar, still or not.
func (d *Document) ScrollUnderWay(n *Node) bool {
	if d.dragging == n || d.trackHeld != nil && d.trackHeld.node == n {
		return n != nil
	}
	s := d.scrollers[n]
	return s != nil && (s.wheeling || s.glide != nil)
}

// ScrollBy scrolls n's content by by, as the DOM's scrollBy: a snap
// container lands on the snap position ahead nearest where by takes it,
// stopping at a scroll-snap-stop: always on the way. It glides as
// SetScroll does, and counts as a scroll by the user for
// scroll-state(scrolled).
func (d *Document) ScrollBy(n *Node, by geom.Vec2) {
	at := d.Scroll(n)
	if s := d.scrollers[n]; s != nil && s.glide != nil {
		at = s.glide.to
	}
	d.scrollNode(n, at.Add(by), true)
}

func (d *Document) scrollNode(n *Node, off geom.Vec2, relative bool) {
	var b *box.Box
	if d.tree != nil {
		layout.Refresh(d.tree, d.top())
		b = d.scroller(n)
	}
	if b == nil {
		dom.Data(n).SetScroll(off)
		d.noteMoved(n)
		d.scrolled = true
		return
	}
	if !scrollsByScript(b) {
		return
	}

	kind := snapEnd
	if relative {
		kind = snapAhead
	}
	d.scrollBoxTo(b, off, kind, snapStyle(b).Snap.Smooth, relative)
	layout.Refresh(d.tree, d.top())
}

// scrollsByScript reports whether a script's scrollTo moves b: a
// viewport, or a scroll container (overflow hidden, scroll or auto on
// an axis). A box of overflow visible or clip is no scrolling box, and
// stays where it is, as in Chrome.
func scrollsByScript(b *box.Box) bool {
	if b.Kind == box.Viewport {
		return true
	}
	if b.Style == nil {
		return false
	}

	return scrollContainer(b.Style.Overflow)
}

// revealPending does what a ScrollIntoView asked once n has a box.
func (d *Document) revealPending() {
	n := d.pendingReveal
	if n == nil {
		return
	}
	if !d.inDocument(n) {
		d.pendingReveal = nil
		return
	}
	if d.tree != nil && d.tree.Of[n] != nil {
		d.reveal(n, d.revealStart)
		d.pendingReveal = nil
	}
}

// focusPending gives the focus a Focus asked for before n could take it,
// now n is a target, or drops it once n is gone from the Document.
func (d *Document) focusPending() {
	n := d.pendingFocus
	if n == nil {
		return
	}
	if !d.inDocument(n) {
		d.pendingFocus = nil
		return
	}
	if d.scrollStop(n) {
		d.targetScrollStops()
	}
	if d.moveFocus(func() bool { return d.focus.Set(n, true) }) {
		d.pendingFocus = nil
	}
}

// inDocument reports whether n is in d's tree.
func (d *Document) inDocument(n *Node) bool {
	top := d.top()
	for p := n; p != nil; p = dom.ParentOf(p) {
		if p == top {
			return true
		}
	}
	return false
}

// focusable reports whether n takes the focus, and its tabindex.
func focusable(n *Node) (int, bool) {
	if n.IsText() || disabledField(n) {
		return 0, false
	}
	if s, ok := n.Attr("tabindex"); ok {
		v := int(number(n, "tabindex", 0))
		return v, s != ""
	}
	if isMenuItem(n) {
		return 0, !menuDisabled(n)
	}
	if isTab(n) || isGrid(n) || isListbox(n) {
		return 0, true
	}
	if opens(n) || isSortHeader(n) {
		return -1, true
	}
	if isLink(n) {
		return 0, true
	}
	controls := []dom.Tag{dom.Input, dom.Iframe}
	if !operated(n) && !toggles(n) && !slices.Contains(controls, dom.TagOf(n)) {
		return 0, false
	}
	if t, _ := n.Attr("type"); t == "hidden" {
		return 0, false
	}
	return 0, true
}

// focusedByKeysAlone reports what never takes the focus from a press, which goes on to what holds
// it: a dialog, and the title of a grid, unless the program gave it a tabindex.
func focusedByKeysAlone(n *Node) bool {
	return opens(n) || isSortHeader(n) && !has(n, "tabindex")
}

// isLink reports an a element with an href: one that takes the focus and
// clicks.
func isLink(n *Node) bool { return dom.TagOf(n) == dom.A && has(n, "href") }

// pressable reports an element without a control that still clicks: one
// with a tabindex that hears clicks, or a link. A tabindex alone gives the
// focus and nothing else, as in a browser.
func pressable(n *Node) bool { return isLink(n) || has(n, "tabindex") && hears(n, EventClick) }

// candidate is an element that takes the focus, with its own tabindex, and what it is by
// its attributes, which is not asked again until they change: a page has thousands of links.
type candidate struct {
	n                               *Node
	tabIndex                        int
	tab, radio, menuItem, autofocus bool
}

// retarget gives the focus its targets: what takes the focus and in what
// order, and shows or hides the tab panels and reset buttons. Only a
// change css or layout saw, or one interact made, can move them, so a
// frame without one keeps the last. Which elements take the focus changes
// only with the tree or an attribute, so the tree is walked for them only
// then; otherwise the last walk's are listed again, with their tab
// indexes and scopes as they stand. Where each is, only a move towards a
// side asks (placeTargets).
func (d *Document) retarget() {
	if d.restructure || !d.targeted {
		d.candidates, d.shows, d.shortcutItems = d.candidates[:0], d.shows[:0], d.shortcutItems[:0]
		d.radios, d.group = d.radios[:0], d.group[:0]
		d.asking = d.asking[:0]
		dom.WalkShown(d.top(), d.found)
		forgetPast(d.candidates)
		forgetPast(d.shows)
		forgetPast(d.shortcutItems)
		forgetPast(d.radios)
		forgetPast(d.group)
		forgetPast(d.asking)
		d.restructure = false
	}
	for _, n := range d.shows {
		if isTab(n) {
			d.showPanel(n)
		} else {
			d.showReset(n)
		}
	}
	d.flip ^= 1
	targets := d.targets[d.flip][:0]
	var autofocused []*Node
	for _, c := range d.candidates {
		n, i := c.n, c.tabIndex
		if !canHoldFocus(n) {
			continue
		}
		if c.tab {
			i = d.tabTabIndex(n, i)
		}
		if c.radio {
			i = d.radioTabIndex(n, d.walkedGroup(n), i)
		}
		if c.menuItem {
			i = d.menuTabIndex(n)
		}
		if c.autofocus {
			autofocused = append(autofocused, n)
		}
		targets = append(targets, control.Target[*Node]{Key: n, TabIndex: i, Scope: d.scopeOf(n)})
	}
	if n := d.focused(); d.scrollStop(n) {
		targets = append(targets, control.Target[*Node]{Key: n, Scope: d.scopeOf(n)})
	}
	forgetPast(targets)
	d.targets[d.flip] = targets
	d.focus.SetTargets(targets)
	if !d.browserPage() {
		d.autofocus(autofocused)
	}
	d.focusPending()
	d.targeted = true
}

// canHoldFocus reports whether n is seen, as what has the focus has to be: it has a box with a
// width, and is not of visibility hidden or collapse. One that fades by a transition is seen
// until the end of it, and from its start.
func canHoldFocus(n *Node) bool {
	drawn := dom.Data(n).Shown

	return hasWidth(n) && (drawn == nil || drawn.Visible)
}

// hasWidth reports whether the last layout gave n a box with a width.
func hasWidth(n *Node) bool {
	b, placed := dom.Data(n).Placed.(*box.Box)

	return placed && b != nil && b.Size.X > 0
}

// placeTargets says where each of the focus's targets is now.
func (d *Document) placeTargets() {
	targets := d.targets[d.flip]
	for i := range targets {
		targets[i].Rect = dom.BorderBoxOf(targets[i].Key)
	}
}

// focusTowards moves the focus to the nearest target towards dir.
func (d *Document) focusTowards(dir geom.Vec2) bool {
	return d.moveFocus(func() bool {
		d.targetScrollStops()
		d.placeTargets()

		return d.focus.Move(dir)
	})
}

// focusFrom moves the focus to the target nearest from towards dir, off the one that
// has it when it comes in from outside.
func (d *Document) focusFrom(from geom.Rect, dir geom.Vec2, outside bool) bool {
	return d.moveFocus(func() bool {
		if outside {
			d.focus.Blur()
		}
		d.targetScrollStops()
		d.placeTargets()

		return d.focus.MoveFrom(from, dir)
	})
}

// found keeps n, met on retarget's walk of the tree, in the lists it is
// one of, and reports whether the walk goes on below it.
func (d *Document) found(n *Node) bool {
	if n.IsText() {
		return false
	}
	if d.namedRadio(n) {
		d.radios = append(d.radios, n)
	}
	if isMenuItem(n) && has(n, "aria-keyshortcuts") {
		d.shortcutItems = append(d.shortcutItems, n)
	}
	if isTab(n) || d.resetField(n) != nil {
		d.shows = append(d.shows, n)
	}
	if d.browserPage() && !d.autofocusOver && has(n, "autofocus") {
		d.asking = append(d.asking, n)
	}
	if i, ok := focusable(n); ok {
		d.candidates = append(d.candidates, candidate{
			n:         n,
			tabIndex:  i,
			tab:       isTab(n),
			radio:     d.isRadio(n),
			menuItem:  isMenuItem(n),
			autofocus: has(n, "autofocus"),
		})
	}
	return true
}

// autofocus gives the focus to the first of targets, those with autofocus in tree
// order, when nothing has it, as HTML does when a page loads. Each such
// element gets that one chance, when it first becomes a target, so one
// left by the player never takes the focus back.
func (d *Document) autofocus(targets []*Node) {
	for _, n := range targets {
		if dom.Data(n).Autofocused() {
			continue
		}
		dom.Data(n).SetAutofocused(true)
		if d.focused() == nil {
			d.focus.Set(n, true)
		}
	}
}

// autofocusPage is autofocus for a page written for a browser, which gives the focus by itself
// once: to the first element that came into the page with autofocus and can take it, unless
// something has the focus by then or the page was opened at a place in it. Each has its chance at
// the first frame that finds it, whether it can take the focus then or not.
//
// A page a program frames waits for the keys (keyed), as a frame without them keeps no focus, and
// a press in it meanwhile ends the wait. A page framed in another gets none: a browser gives it to
// one of the same origin alone, and a Document does not know of origins.
func (d *Document) autofocusPage(in *input.State) {
	if d.autofocusOver || d.framed != nil && d.framed.host.browserPage() {
		return
	}

	for _, n := range d.asking {
		if dom.Data(n).Autofocused() {
			continue
		}
		pressed := in != nil && !d.shield && in.Pressed(input.MouseLeft)
		if pressed || d.focused() != nil || d.pendingFocus != nil || d.fragment != nil {
			d.autofocusOver, d.asking = true, nil

			return
		}
		if !d.keyed() {
			return
		}

		dom.Data(n).SetAutofocused(true)
		if d.scrollStop(n) {
			d.targetScrollStops()
		}
		if d.moveFocus(func() bool { return d.focus.Set(n, true) }) {
			d.autofocusOver, d.asking = true, nil

			return
		}
	}
}

// interact runs one frame of input over the laid-out tree, and reports
// whether anything changed that needs another layout before painting.

func (d *Document) interact(c *twod.Canvas) bool {
	d.platform = currentPlatform()
	d.drawnBy(c)
	d.syncFrames()
	d.shield = d.shielded() || d.overlaid(c)
	d.claimed(c)
	if d.replay.repaint || d.replay.changed || d.retargeting || !d.targeted {
		d.retarget()
	}
	d.autofocusPage(c.Input())
	d.revealPending()
	d.keepSelection()
	before := d.focused()
	d.layText()
	d.trap()
	if r := d.revealing; r != nil {
		d.revealing = nil
		if g := gridOf(r); g != nil {
			d.revealRow(g, r)
		}
	}
	d.menuFocusNow()
	if before != nil && d.focused() != before {
		d.left(before)
	}
	d.acts(c)
	if in := c.Input(); in != nil {
		d.sayDevice(in)
		d.notePointer(in)
		if d.shield || in.PointerLocked() {
			d.pointer(c, d.idleInput())
		} else {
			d.touchSelection(c, in)
			d.pointer(c, in)
			d.turnBehind(c, in)
		}
		d.tellDropped(in)
		if entered := d.framed != nil && d.framed.entered; entered {
			d.framed.entered = false
		} else if !d.fresh && d.keyed() {
			d.keys(c, in)
		}
	}
	d.states()
	d.syncControls()
	d.animationEvents()
	d.transitionEvents()
	changed := dom.Data(d.top()).Dirty != 0
	if w := c.World(); w != nil {
		// A callback may raise events of its own (a back closing a
		// dialog): they join the list, emitted and dispatched in turn.
		for i := 0; i < len(d.events); i++ {
			e := d.events[i]
			emit(w, e)
			d.dispatch(w, e)
		}
	}
	clear(d.events)
	d.events = d.events[:0]
	d.clickPrevented = false
	if d.releasing {
		d.capture, d.releasing = nil, false
	}
	d.retargeting = changed
	return changed
}

func emit(w *world.World, e any) {
	switch e := e.(type) {
	case Clicked:
		world.Emit(w, e)
	case Edited:
		world.Emit(w, e)
	case Changed:
		world.Emit(w, e)
	case Submitted:
		world.Emit(w, e)
	case Toggled:
		world.Emit(w, e)
	case AttributeWritten:
		world.Emit(w, e)
	case Closed:
		world.Emit(w, e)
	case Sorted:
		world.Emit(w, e)
	case KeyPressed:
		world.Emit(w, e)
	case BackPressed:
		world.Emit(w, e)
	case PointerEntered:
		world.Emit(w, e)
	case PointerLeft:
		world.Emit(w, e)
	case WindowMoved:
		world.Emit(w, e)
	case WindowResized:
		world.Emit(w, e)
	case WindowFolded:
		world.Emit(w, e)
	case ContextClicked:
		world.Emit(w, e)
	case Dropped:
		world.Emit(w, e)
	case DragEnded:
		world.Emit(w, e)
	case SelectionChanged:
		world.Emit(w, e)
	case RightDragSelected:
		world.Emit(w, e)
	default:
		emitPointer(w, e)
	}
}

func emitPointer(w *world.World, e any) {
	switch e := e.(type) {
	case PointerPressed:
		world.Emit(w, e)
	case PointerMoved:
		world.Emit(w, e)
	case PointerReleased:
		world.Emit(w, e)
	case PointerCanceled:
		world.Emit(w, e)
	default:
		emitMotion(w, e)
	}
}

func emitMotion(w *world.World, e any) {
	switch e := e.(type) {
	case AnimationStarted:
		world.Emit(w, e)
	case AnimationIterated:
		world.Emit(w, e)
	case AnimationEnded:
		world.Emit(w, e)
	case AnimationCanceled:
		world.Emit(w, e)
	case TransitionRan:
		world.Emit(w, e)
	case TransitionStarted:
		world.Emit(w, e)
	case TransitionEnded:
		world.Emit(w, e)
	case TransitionCanceled:
		world.Emit(w, e)
	}
}

// fire turns a machine's events into the Document's.
func (d *Document) fire(n *Node, e control.Events) {
	if e.Has(control.Clicked) {
		d.events = append(d.events, Clicked{Node: n, Clicks: d.clicking(n)})
	}
	if e.Has(control.Input) {
		d.events = append(d.events, Edited{n})
		d.typing = n
		use(n, edited, set)
		if v, _ := n.Attr("dir"); strings.EqualFold(v, "auto") {
			dom.Invalidate(n, "[dir")
		}
		if _, ok := d.machine(n).(*control.Range); ok {
			d.replay.repaint = true // its number is in no node
		}
	}
	if e.Has(control.Changed) {
		d.events = append(d.events, Changed{n})
		use(n, changed, 0)
	}
	if e.Has(control.Submitted) {
		d.events = append(d.events, Submitted{n})
		use(n, changed, 0)
		if dom.TagOf(n) == dom.Input || editsLine(n) {
			defer d.implicitSubmit(n)
		}
	}
	if e.Has(control.Changed) || e.Has(control.Submitted) {
		d.typing = nil
	}
	if e.Has(control.Toggled) {
		d.events = append(d.events, Toggled{n})
	}
	if e.Has(control.Closed) {
		v := ""
		if m, ok := d.machine(n).(*control.Dialog); ok {
			v = m.ReturnValue
		}
		d.events = append(d.events, Closed{n, v})
	}
}

// left is the focus leaving n: a text field commits its edit.
func (d *Document) left(n *Node) {
	d.closeSuggestions(n)
	t := textOf(d.machine(n))
	if t != nil {
		d.keepComposed(n, t)
	}
	settle(d.machine(n))
	if t != nil {
		d.fire(n, t.Blur())
	}
}

// moveFocus runs a focus move and tells the fields that lose and take it.
func (d *Document) moveFocus(move func() bool) bool {
	before := d.focused()
	moved := move()
	if after := d.focused(); after != before {
		d.keepMenuField(before, after)
		if before != nil {
			d.left(before)
		}
		if t := textOf(d.machine(after)); t != nil {
			t.Focus()
			// a field taking the focus takes the selection with it, as in Chrome
			d.ClearSelection()
		}
		if after != nil && d.focus.Active() {
			d.reveal(after, false)
		}
	}
	return moved
}

// click is n activated by the pointer or automation.
func (d *Document) click(n *Node) {
	d.windowAction(n)
	if d.suggestionClick(n) || d.menuClick(n) || d.gridClick(n) || d.listboxClick(n) {
		return
	}
	if d.resetField(n) != nil {
		d.reset(n)
	}
	if labels(n) {
		if t := d.labelled(n); t != nil {
			d.moveFocus(func() bool { return d.focus.Set(t, false) })
			d.click(t)
		}
		return
	}
	if toggles(n) {
		d.toggle(n)
		d.fire(n, control.Clicked)
		return
	}
	if isTab(n) {
		d.chooseTab(n)
	}
	if d.isRadio(n) {
		d.checkRadio(n)
		if _, native := d.machine(n).(*control.Radio); native {
			return
		}
	}
	switch m := d.machine(n).(type) {
	case *control.Button:
		e := m.Click()
		d.fire(n, e)
		if e.Has(control.Clicked) {
			d.dialogClick(n)
			d.popoverClick(n)
			d.submitClick(n)
		}
	case *control.Checkbox:
		d.fire(n, m.Click())
	case *control.Select:
		d.fire(n, m.Click())
	case *control.Canvas:
		d.fire(n, control.Clicked)
	case nil:
		if pressable(n) {
			d.fire(n, control.Clicked)
		}
	}
}

func (d *Document) byID(id string) *Node {
	var found *Node
	dom.Walk(d.top(), func(n *Node) bool {
		if found == nil && n.ID() == id {
			found = n
		}
		return found == nil
	})
	return found
}

// chain is n and its element ancestors, innermost first.
func chain(n *Node) []*Node {
	var c []*Node
	for ; n != nil; n = dom.ParentOf(n) {
		if !n.IsText() {
			c = append(c, n)
		}
	}
	return c
}

// activates reports whether a click on n does something of its own: a
// control (not a details or a dialog), a summary, a label, a pressable, a
// menu item, a grid row, a sort header or an option.
func (d *Document) activates(n *Node) bool {
	switch {
	case d.machine(n) != nil && !discloses(n) && !opens(n):
		return true
	case toggles(n) || labels(n) || pressable(n):
		return true
	}
	return isMenuItem(n) || isGridRow(n) || isSortHeader(n) || isOption(n)
}

// target is the element a click on chain activates: the innermost with
// behaviour, a summary, a label or a pressable.
func (d *Document) target(c []*Node) *Node {
	for _, n := range c {
		if d.activates(n) {
			return n
		}
	}
	return nil
}

func (d *Document) pointer(c *twod.Canvas, in *input.State) {
	at := d.mouse(c)
	d.letGoFurther = in.Released(input.MouseLeft) && at != d.pointerAt
	d.pointerAt = at
	hit, n := d.hitAt(at)
	if !d.replay.quiet || len(d.hovered) == 0 || d.hovered[0] != n {
		was := d.hovered
		d.hovered = chain(n)
		d.crossed(was, d.hovered)
	}
	d.controlParts(at)
	d.menuHover(d.hovered)
	d.barStates(in, at, hit)
	d.titleTips(in)
	if n != nil && n != d.top() && n != d.pageBody() {
		inputfeed.Of(in).CapturePointer()
		d.cover(c)
	}
	if !d.edgeCursor(c, at) && !d.resizerCursor(c, at, hit) {
		d.cssCursor(c, hit)
		d.selectionCursor(c, hit, at)
	}
	d.pointerEvents(in, at, n)
	if inputfeed.Of(in).PressCancelled() {
		d.forgetPress()
	}
	if d.rightClick(in, at) {
		return
	}
	if d.pointerTaken(c, in, at, hit) {
		return
	}
	d.heldSelection(in, at)
	pick := d.pickAt(at)
	open, _ := d.machine(pick.Select).(*control.Select)
	if open != nil && pick.Index >= 0 && pick.Index < len(open.Options) && !open.Options[pick.Index].Disabled {
		open.Highlight = pick.Index
	}
	if in.Pressed(input.MouseLeft) && open != nil && pick.List {
		if pick.Index >= 0 {
			d.fire(pick.Select, open.ClickOption(pick.Index))
		}
		return
	}
	if in.Pressed(input.MouseLeft) && d.leftPress(in, at, open, pick) {
		return
	}
	if d.leftHolds(in) && !in.Pressed(input.MouseLeft) && len(d.pressed) > 0 {
		d.leftHeld(at)
	}
	if in.Released(input.MouseLeft) {
		d.leftRelease(in, open, pick)
	}
}

// leftHolds reports whether the left button moves what it holds this frame: it is down, or
// it was let go of further on.
func (d *Document) leftHolds(in *input.State) bool {
	return in.Down(input.MouseLeft) || d.letGoFurther
}

// forgetPress gives up what a press began that its release would end by a click, a drop or
// a menu: the system took the pointer. What is held then lets go as at any release.
func (d *Document) forgetPress() {
	d.rightPressed = nil
	d.pressOpened = nil
	d.popoverPress = popoverPress{}
	d.endDrag(false)
	d.endTextDrag()
}

// pointerTaken reports the pointer taken before the elements get it: by
// a press that moves the system's window, a drag of an element, a
// window of the Document's own, the wheel over a number field, the
// scrollbars, or a finger that may scroll.
func (d *Document) pointerTaken(c *twod.Canvas, in *input.State, at geom.Vec2, hit *box.Box) bool {
	return d.appRegionPress(c, in) || d.dragPointer(c, in, at) || d.textDragPointer(in, at) ||
		d.windowPointer(in, at) || d.wheelNumber(in) ||
		d.scrollPointer(c, in, hit) || d.fingerPointer(in, at, hit)
}

// heldSelection extends the selection a press began while the button is
// held, and lets go of it once it is up.
func (d *Document) heldSelection(in *input.State, at geom.Vec2) {
	if !d.sel.held || in.Pressed(input.MouseLeft) {
		return
	}
	if d.leftHolds(in) {
		d.dragSelection(at)
	}
	if in.Down(input.MouseLeft) {
		return
	}
	d.sel.held = false
	d.endDragScroll()
}

// leftHeld moves what the held left button drags: the selection of the
// text field pressed, a slider's thumb, a listbox's run.
func (d *Document) leftHeld(at geom.Vec2) {
	if t := textOf(d.machine(d.pressed[0])); t != nil && d.focused() == d.pressed[0] {
		d.dragText(d.pressed[0], t, at)
	}
	if held, r := d.dragged(); r != nil {
		d.fire(held, r.Drag(d.along(held, at)))
	}
	if d.listPressed != nil {
		d.dragListBox(at)
	}
}

// hitAt is the box under at and the innermost element holding it, the
// element of a generated box under it or the shape an svg shows there, the
// replay's own while the frame replays quietly.
func (d *Document) hitAt(at geom.Vec2) (*box.Box, *Node) {
	if !d.replay.quiet {
		hit := d.boxAt(at)
		d.replay.hit, d.replay.hitOn = hit, d.shapeAt(hit, hitNode(hit))
	}

	return d.replay.hit, d.replay.hitOn
}

// boxAt is the innermost box at at, in the Document's points, nil for none.
func (d *Document) boxAt(at geom.Vec2) *box.Box {
	if d.tree == nil {
		return nil
	}

	return paint.HitTest(d.inked(), at, d.pointerOptions()...)
}

func (d *Document) pointerOptions() []paint.Option {
	return []paint.Option{
		paint.Controls(d.machine),
		paint.Viewport(d.viewport),
		paint.Scale(d.fonts.Scale()),
	}
}

// hitNode is the element hit is of, a ::before or ::after box its element's to the pointer.
func hitNode(hit *box.Box) *Node {
	for b := hit; b != nil; b = b.Parent {
		if b.Node != nil {
			return dom.Origin(b.Node)
		}
	}

	return nil
}

// pickAt is the option of an open select under at, the replay's own while
// the frame replays quietly.
func (d *Document) pickAt(at geom.Vec2) paint.Pick {
	pick := d.replay.pick
	if !d.replay.quiet {
		pick = paint.Pick{Index: -1}
		if d.tree != nil && d.selectOpen() {
			opts := []paint.Option{paint.Controls(d.machine), paint.Fonts(d.fonts), paint.Viewport(d.viewport)}
			if d.framed != nil {
				opts = append(opts, paint.Lists(d.lists.in, true))
			}
			pick = paint.PickOption(d.inked(), at, opts...)
		}
		d.replay.pick = pick
	}
	return pick
}

// leftPress handles a left press outside an open list: it closes what the
// press is outside of, arms a drag and moves the focus to what takes it,
// reporting whether the press stops there.
func (d *Document) leftPress(in *input.State, at geom.Vec2, open *control.Select, pick paint.Pick) bool {
	if open != nil && !pick.Self {
		open.ClickOutside()
	}
	d.menuPressOutside(d.hovered)
	if d.browserPage() {
		d.popoverPress = d.popoverPressAt(d.hovered)
	} else {
		d.lightDismiss(d.hovered)
	}
	d.pressed, d.pressedParts, d.grab = d.hovered, dom.PartsPressed(d.overParts), 0
	if src := draggableIn(d.hovered); src != nil {
		d.drag = &dragState{source: src, from: at}
	}
	d.pressOpened = d.pressOpen(d.target(d.hovered))
	var takes *Node
	for _, h := range d.hovered {
		if _, ok := focusable(h); ok && !focusedByKeysAlone(h) {
			takes = h
			break
		}
	}
	if d.resetField(takes) != nil || d.suggestingFor(takes) != nil {
		return true
	}
	dragging := d.pressTextDrag(in, takes, at)
	if len(d.modals) > 0 && (takes == nil || d.scopeOf(takes) != len(d.modals)) {
		// a press on what a modal dialog makes inert leaves the focus in
		// it; one on the dialog's own text still selects it
		if !dragging && d.inTopModal(firstOf(d.hovered)) {
			d.pressSelection(at, inputfeed.Of(in).RawDown(int(input.KeyShift)))
		}
		return true
	}
	d.moveFocus(func() bool {
		if takes == nil {
			d.focus.Blur()
			return true
		}
		return d.focus.Set(takes, false)
	})
	if t := textOf(d.machine(takes)); t != nil && !dragging {
		d.pressText(takes, t, at, inputfeed.Of(in).RawDown(int(input.KeyShift)))
	}
	if r, ok := d.machine(takes).(*control.Range); ok {
		if len(d.pressed) > 0 && d.pressed[0] == takes && d.pressedParts.Has(dom.ThumbActive) {
			d.grab = d.along(takes, at) - r.Fraction()
		}
		d.fire(takes, r.Press(d.along(takes, at)))
	}
	if d.listBox(takes) != nil {
		d.pressListBox(in, takes, at)
	}
	if !dragging {
		d.pressSelection(at, inputfeed.Of(in).RawDown(int(input.KeyShift)))
	}
	return false
}

// leftRelease ends a press: a range drag, a press that opened something,
// else a click on what was pressed if the pointer is still over it, and the
// system did not take the press.
func (d *Document) leftRelease(in *input.State, open *control.Select, pick paint.Pick) {
	d.endDragScroll()
	d.dismissOnRelease(d.hovered)
	if held, r := d.dragged(); r != nil {
		d.fire(held, r.Release())
	}
	if d.listPressed != nil {
		d.releaseListBox()
	}
	if o := d.pressOpened; o != nil {
		d.pressOpened = nil
		d.releaseOpened(o, open, pick)
		d.pressed = nil
		return
	}
	taken := d.clickPrevented || inputfeed.Of(in).PressCancelled()
	if t := d.target(d.pressed); t != nil && !taken && contains(d.hovered, t) {
		d.pointerClick = t
		d.click(t)
		d.pointerClick = nil
	}
	d.pressed = nil
}

// dragStart is how far, in points, the pointer moves with the left button
// held on a Draggable element before a drag starts; less stays a click.
const dragStart = 4

// dragState is a press on a Draggable element: where it began, whether it
// became a drag, and the drop target the pointer is over.
type dragState struct {
	source *Node
	from   geom.Vec2
	on     bool
	over   *Node
}

// draggableIn is the innermost element of the chain marked draggable="true".
func draggableIn(c []*Node) *Node {
	for _, n := range c {
		if v, _ := n.Attr("draggable"); v == attrTrue {
			return n
		}
	}
	return nil
}

// dragPointer moves a press on a Draggable element: past dragStart it is a
// drag, no longer a click, its source marked data-dragging and the drop
// target under the pointer data-drag-over, the cursor a hand; let go, it
// drops on that target or, over none, is cancelled. It reports whether the
// drag took the pointer.
func (d *Document) dragPointer(c *twod.Canvas, in *input.State, at geom.Vec2) bool {
	g := d.drag
	if g == nil {
		return false
	}
	if !g.on {
		if !d.leftHolds(in) || at.Sub(g.from).Len() < dragStart {
			if !in.Down(input.MouseLeft) {
				d.drag = nil
			}
			return false
		}
		g.on = true
		d.markDrag(g.source, "data-dragging", true)
		d.pressed = nil
	}
	c.ShowCursor(platform.CursorHand)
	if over := dropTarget(d.hovered); over != g.over {
		if g.over != nil {
			d.markDrag(g.over, "data-drag-over", false)
		}
		if over != nil {
			d.markDrag(over, "data-drag-over", true)
		}
		g.over = over
	}
	if !in.Down(input.MouseLeft) {
		d.endDrag(g.over != nil)
	}
	return true
}

// markDrag sets the attribute mark on n, for the sheets of an app, or takes it off. A page written
// for a browser is left as it is: its scripts would read it.
func (d *Document) markDrag(n *Node, mark string, on bool) {
	switch {
	case d.browserPage():
	case on:
		n.SetAttr(mark, "")
	default:
		n.RemoveAttr(mark)
	}
}

// dropTarget is the innermost element of the chain taking OnDrop.
func dropTarget(c []*Node) *Node {
	for _, n := range c {
		if handles(n, EventDrop) {
			return n
		}
	}
	return nil
}

// endDrag ends a drag, dropped on its target or cancelled: Dropped for a
// drop, then DragEnded, each once.
func (d *Document) endDrag(dropped bool) {
	g := d.drag
	d.drag = nil
	if g == nil || !g.on {
		return
	}
	d.markDrag(g.source, "data-dragging", false)
	if g.over != nil {
		d.markDrag(g.over, "data-drag-over", false)
	}
	if dropped && g.over != nil {
		d.events = append(d.events, Dropped{Target: g.over, Dragged: g.source})
	}
	d.events = append(d.events, DragEnded{Source: g.source, Dropped: dropped && g.over != nil})
}

// rightClick reports a right click: the right button pressed and released
// on the same element, not the page's html or body, which are the game's;
// on macOS the left one with Control held too, a press that then does
// nothing else, which rightClick reports taking. A drag that selected text
// between the two, where RightDragSelects, in the Document or in one of its
// iframes, is none.
func (d *Document) rightClick(in *input.State, at geom.Vec2) bool {
	n := firstOf(d.hovered)
	if n == d.top() || n == d.pageBody() {
		n = nil
	}
	if in.Pressed(input.MouseRight) {
		d.rightPressed, d.controlClick = n, false
		d.pressRightSelection(at)
	}
	if d.platform == textedit.Mac && in.Pressed(input.MouseLeft) && inputfeed.Of(in).RawDown(int(input.KeyControl)) {
		d.rightPressed, d.controlClick = n, true
	}
	if d.controlClick {
		if !in.Down(input.MouseLeft) {
			if n != nil && n == d.rightPressed {
				d.events = append(d.events, ContextClicked{Node: n, At: at})
			}
			d.rightPressed, d.controlClick = nil, false
		}
		return true
	}
	d.heldRightSelection(in, at)
	if in.Released(input.MouseRight) {
		if n != nil && n == d.rightPressed && !d.rightSelected() {
			d.events = append(d.events, ContextClicked{Node: n, At: at})
		}
		d.rightPressed = nil
	}
	return false
}

// pointerButtons are the buttons pointerEvents reports.
//
//nolint:gochecknoglobals // a read-only table
var pointerButtons = []input.MouseButton{input.MouseLeft, input.MouseRight, input.MouseMiddle}

// pointerEvents reports the pointer's presses, moves and releases over n,
// the innermost element under it, or to the element holding the pointer
// wherever it is, which lets go of it once every button is up (decision
// 0142). The html and body are the game's: nothing is reported over them
// but to an element holding the pointer.
func (d *Document) pointerEvents(in *input.State, at geom.Vec2, n *Node) {
	if n == d.top() || n == d.pageBody() || d.shield {
		n = nil
	}
	if d.capture != nil && !d.holds(d.capture) {
		d.capture = nil
	}
	moved := d.pointerMoved && at != d.pointerWas && !d.shield
	d.pointerWas, d.pointerMoved = at, true
	to := n
	if d.capture != nil {
		to = d.capture
	}
	if inputfeed.Of(in).PressCancelled() {
		d.cancelPointer(to, at)
		return
	}
	if moved && to != nil {
		d.events = append(d.events, PointerMoved{Node: to, At: at})
	}
	for _, b := range pointerButtons {
		if in.Pressed(b) && n != nil {
			d.events = append(d.events, PointerPressed{Node: n, At: at, Button: b})
		}
	}
	for _, b := range pointerButtons {
		if in.Released(b) && to != nil {
			d.events = append(d.events, PointerReleased{Node: to, At: at, Button: b})
		}
	}
	if d.capture != nil && !slices.ContainsFunc(pointerButtons, func(b input.MouseButton) bool {
		return in.Down(b) && !in.Released(b)
	}) {
		d.releasing = true
	}
}

// cancelPointer tells to, nil for none, that the system took the pointer, and has what
// holds it let go.
func (d *Document) cancelPointer(to *Node, at geom.Vec2) {
	if to != nil {
		d.events = append(d.events, PointerCanceled{Node: to, At: at})
	}
	d.releasing = d.capture != nil
}

// SetPointerCapture has n hold the pointer while a button is down, as the
// DOM's setPointerCapture: its moves and the release go to n wherever the
// pointer is, such as an edge dragged past its own box; nil lets go. It
// is let go of on its own once no button is down, after the release's
// callbacks, and when n leaves the Document (decision 0142).
func (d *Document) SetPointerCapture(n *Node) { d.capture, d.releasing = n, false }

// PointerCapture is the element holding the pointer, nil for none.
func (d *Document) PointerCapture() *Node { return d.capture }

// appRegionPress hands a left press in a drag region (app-region: drag)
// to the window: it moves the system's window, and a second press within
// 400ms, where the first was, is a double click on its title bar. What clicks, and what is in
// it, is no part of the region, so a header's buttons and tabs need no
// no-drag. The press is the window's alone: it moves no focus and clicks
// nothing.
func (d *Document) appRegionPress(c *twod.Canvas, in *input.State) bool {
	win := c.Window()
	if win == nil || !in.Pressed(input.MouseLeft) || !d.inDragRegion() {
		return false
	}
	if d.dragPressed && d.clock-d.dragPressAt <= 0.4 && d.pointerAt.Sub(d.dragPressFrom).Len() < dragStart {
		d.dragPressed = false
		win.DoubleClickTitleBar()
		return true
	}
	d.dragPressed, d.dragPressAt, d.dragPressFrom = true, d.clock, d.pointerAt
	win.StartDrag()
	return true
}

// inDragRegion reports whether the pointer is over a drag region, off
// what clicks in it.
func (d *Document) inDragRegion() bool {
	for i, n := range d.hovered {
		if st := dom.Data(n).Style; st == nil || st.AppRegion != computed.AppRegionDrag {
			return i > 0
		}
		if d.activates(n) {
			return false
		}
	}
	return len(d.hovered) > 0
}

// pressOpen opens t on the press, as macOS menu bars and Chrome's select
// do, when t is a closed menu bar title or a closed select under the
// pointer, and returns it; nil otherwise, the press then a click as before.
func (d *Document) pressOpen(t *Node) *Node {
	if t == nil {
		return nil
	}
	if m := d.submenu(t); m != nil && !isOpenMenu(m) && roleOf(menuBoxOf(t)) == roleMenubar && !menuDisabled(t) {
		d.openMenu(t, false, false)
		return t
	}
	if s, ok := d.machine(t).(*control.Select); ok && !s.Open && !s.Disabled {
		d.fire(t, s.Click())
		return t
	}
	return nil
}

// releaseOpened ends a press that opened o: released over one of its items
// or options it chooses it, back on o it leaves o open for a click, over
// anything else it closes o as it was.
func (d *Document) releaseOpened(o *Node, list *control.Select, pick paint.Pick) {
	if s, ok := d.machine(o).(*control.Select); ok {
		switch {
		case list == s && pick.List && pick.Index >= 0:
			d.fire(o, s.ClickOption(pick.Index))
		case list == s && pick.Self:
		default:
			s.ClickOutside()
			d.sync(o, s)
		}
		return
	}
	u := d.target(d.hovered)
	switch {
	case u == o:
	case u != nil && isMenuItem(u) && isOpenMenu(menuBoxOf(u)):
		d.pointerClick = u
		d.click(u)
		d.pointerClick = nil
	case u != nil && isMenuItem(u):
	default:
		d.closeAll(o, false)
	}
}

// cssCursor shows the CSS cursor of the element under the pointer, or of
// its ::marker there, the arrow for auto.
func (d *Document) cssCursor(c *twod.Canvas, hit *box.Box) {
	if cur, ok := cssCursors[d.cursorAt(hit)]; ok {
		c.ShowCursor(cur)
	}
}

// markerCursor is the cursor of the marker box b: its ::marker's as it stands, where a rule
// styles that, else the one it was laid out with.
func markerCursor(b *box.Box) computed.Cursor {
	if b.Node != nil && dom.TagOf(b.Node) != dom.Summary {
		if own := dom.MarkerShown(b.Node); own != nil {
			return own.Cursor
		}
	}

	return b.Style.Cursor
}

// cursorAt is the cursor property of what the pointer is over: the box
// hit's ::marker, else the hovered element.
func (d *Document) cursorAt(hit *box.Box) computed.Cursor {
	for b := hit; b != nil; b = b.Parent {
		if b.Kind == box.Marker && b.Style != nil {
			return markerCursor(b)
		}
		if b.Node != nil && !b.Node.IsText() {
			break
		}
	}
	if n := firstOf(d.hovered); n != nil {
		if st := dom.Data(n).Style; st != nil {
			return st.Cursor
		}
	}
	return ""
}

var cssCursors = map[computed.Cursor]platform.Cursor{ //nolint:gochecknoglobals // a read-only table
	"default": platform.CursorArrow, "pointer": platform.CursorHand,
	"text": platform.CursorText, "none": platform.CursorHidden,
	"ew-resize": platform.CursorResizeEW, "col-resize": platform.CursorResizeEW,
	"ns-resize": platform.CursorResizeNS, "row-resize": platform.CursorResizeNS,
	"grab": platform.CursorHand, "grabbing": platform.CursorHand,
}

// dragged is the range a press holds, and its machine, nil when none.
func (d *Document) dragged() (*Node, *control.Range) {
	for _, n := range d.pressed {
		if r, ok := d.machine(n).(*control.Range); ok && r.Dragging() {
			return n, r
		}
	}
	return nil, nil
}

// along is where at puts the value of the range n along its track, 0 to
// 1, as paint lays the thumb out (paint.RangeAlong), less the grab a
// press on the thumb took.
func (d *Document) along(n *Node, at geom.Vec2) float64 {
	b := d.tree.Of[n]
	if b == nil {
		return 0
	}
	r := dom.BorderBoxOf(n)
	f := paint.RangeAlong(b, geom.V2(r.X, r.Y), at, paint.Controls(d.machine))
	return min(max(f-d.grab, 0), 1)
}

// controlParts notes what of the control under the pointer it is over,
// its parts' hover (paint.ControlPartsAt).
func (d *Document) controlParts(at geom.Vec2) {
	d.overParts = 0
	if len(d.hovered) == 0 || d.tree == nil {
		return
	}
	n := d.hovered[0]
	if b := d.tree.Of[n]; b != nil && b.Style != nil {
		r := dom.BorderBoxOf(n)
		d.overParts = paint.ControlPartsAt(b, geom.V2(r.X, r.Y), at, paint.Controls(d.machine))
	}
}

// selectOpen reports whether a select shows its list, the only time the
// pointer can be over one of its options.
func (d *Document) selectOpen() bool {
	for _, n := range d.controls {
		if s, ok := dom.Data(n).Control().(*control.Select); ok && s.Open {
			return true
		}
	}
	return false
}

func contains(c []*Node, n *Node) bool {
	for _, x := range c {
		if x == n {
			return true
		}
	}
	return false
}

// drawnIn notes the World frame d draws in. A key the game read to show d,
// such as the Escape opening a pause menu, is still pressed in the frame d
// first draws, as a keydown made before a page loaded never reaches it.
func (d *Document) drawnIn(frame uint64) {
	d.fresh = !d.drawnOnce || frame > d.drawn+1
	d.drawn, d.drawnOnce = frame, true
}

func (d *Document) keys(c *twod.Canvas, in *input.State) {
	f := inputfeed.Of(in)
	if d.stillHeld(f) {
		return
	}
	d.shortcuts(c, in)
	pressed := func(k input.Key) bool { return f.RawPressed(int(k)) || f.RawRepeated(int(k)) }
	n := d.focused()
	if child := frameOf(n); child != nil && child.framed != nil {
		return
	}
	d.keysUp(c, f, n)
	n = d.focused()
	m := d.machine(n)
	if t := textOf(m); t != nil && n != nil {
		f.CaptureKeyboard()
		d.edit(c, in, n, t)
		return
	}
	if g := d.drag; g != nil && g.on {
		f.CaptureKeys(int(input.KeyEscape))
		if pressed(input.KeyEscape) {
			d.endDrag(false)
		}
		return
	}
	var taken keySet
	defer d.keysLeft(in, n, &taken)
	prevented, typed := d.heardFirst(c, f, in, n, &taken)
	pressed = func(k input.Key) bool {
		return !prevented.has(k) && (f.RawPressed(int(k)) || f.RawRepeated(int(k)))
	}
	if moved := d.focused(); moved != n {
		n = moved
		prevented.add(input.KeySpace) // it went down elsewhere
	}
	m = d.machine(n)
	if d.selectionKeys(c, in, &taken) {
		return
	}
	if n != nil && d.focus.Active() {
		f.CaptureKeys(navKeys...)
		f.CaptureGamepadButtons(navPad...)
	}
	if n != nil && menuBoxOf(n) != nil && isMenuItem(n) {
		f.CaptureKeys(navKeys...)
		for _, r := range typed {
			d.menuType(n, r)
			n = d.focused()
		}
		taken.all = true
	}
	if pressed(input.KeyTab) && (n != nil || d.framed != nil || d.browserPage()) {
		taken.add(input.KeyTab)
		if n != nil && isMenuItem(n) && roleOf(menuBoxOf(n)) == roleMenu {
			d.closeAll(n, true)
		}
		d.tab(f.RawDown(int(input.KeyShift)))
		return
	}
	if d.typedIn(n, f, typed) {
		return
	}
	d.keyIntents(f, n, m, pressed, &taken)
}

// keyIntents answers the keys and the pad's buttons pressed this frame for the focused n, whose
// machine is m, and adds those it answered to taken.
func (d *Document) keyIntents(f inputfeed.Feed, n *Node, m any, pressed func(input.Key) bool, taken *keySet) {
	intents, from := pressedIntents(f, pressed)
	for j, i := range intents {
		if from[j] == input.KeySpace && d.spells(n) {
			// a space of the name, and no press
			taken.add(from[j])
			continue
		}
		var took bool
		if n, took = d.keyIntent(f, n, m, i, from[j]); took {
			taken.add(from[j])
		}
	}
}

// typedIn hands the focused n what was typed: a select finds an option
// by it, a grid a row and a listbox an option, unless an OnKey round it
// hears the keys: the letters are then the program's. It reports a grid with a shortcut held, which leaves the keys.
func (d *Document) typedIn(n *Node, f inputfeed.Feed, typed []rune) bool {
	if n != nil && isGrid(n) && (f.RawDown(int(input.KeySuper)) || f.RawDown(int(input.KeyControl))) {
		return true
	}
	if s, ok := d.machine(n).(*control.Select); ok && !d.commandHeld(f) {
		d.selectType(n, s, typed)
	}
	if n != nil && (isGrid(n) || isListbox(n)) && !d.commandHeld(f) && !d.heardKeys(n, EventKey) {
		d.typedPick(n, typed)
	}
	return false
}

// stillHeld reports whether a key or pad button that was down when a modal
// opened still is: the press that opened it isn't one made in it.
func (d *Document) stillHeld(f inputfeed.Feed) bool {
	if d.opening {
		d.opening = false
		d.openKeys, d.openPad = d.openKeys[:0], d.openPad[:0]
		for _, k := range intentKeys {
			if f.RawDown(int(k)) {
				d.openKeys = append(d.openKeys, k)
			}
		}
		for _, b := range intentPad {
			if f.RawGamepadDown(int(b)) {
				d.openPad = append(d.openPad, b)
			}
		}
	}
	d.openKeys = slices.DeleteFunc(d.openKeys, func(k input.Key) bool { return !f.RawDown(int(k)) })
	d.openPad = slices.DeleteFunc(d.openPad, func(b input.GamepadButton) bool { return !f.RawGamepadDown(int(b)) })
	return len(d.openKeys) > 0 || len(d.openPad) > 0
}

// pressedIntents are the intents of the keys and pad buttons pressed this
// frame, each with its key (KeyUnknown for a pad button).
func pressedIntents(f inputfeed.Feed, pressed func(input.Key) bool) ([]control.Intent, []input.Key) {
	var intents []control.Intent
	var from []input.Key
	for _, k := range intentKeys {
		if pressed(k) {
			intents, from = append(intents, control.KeyIntent(k)), append(from, k)
		}
	}
	for _, b := range intentPad {
		if f.RawGamepadPressed(int(b)) {
			intents, from = append(intents, control.PadIntent(b)), append(from, input.KeyUnknown)
		}
	}
	return intents, from
}

// keyIntent answers i for n, whose machine is m: a menu, a modal's Back,
// the control, a scroll, Back, else a focus move. It returns the element the
// next intent goes to and whether i was taken.
func (d *Document) keyIntent(f inputfeed.Feed, n *Node, m any, i control.Intent, k input.Key) (*Node, bool) {
	if n != nil && d.menuIntent(n, i) {
		return d.focused(), true
	}
	if i == control.Back && d.backFromTop() {
		return n, true
	}
	if n == nil {
		if i == control.Back && (heardAbove(d.unfocused(), EventBack) || d.framed != nil) {
			d.events = append(d.events, bodyBack{})
			return n, true
		}
		shift := f.RawDown(int(input.KeyShift))
		if d.scrollKey(d.pointed(), i, k, true, shift) || d.browserPage() && d.scrollRound(i, k, shift) {
			f.CaptureKeys(int(scrollingKey(i, k)))
			return n, true
		}
		return n, false
	}
	if s := d.listBox(n); s != nil {
		if isEnter(k) {
			// not a listbox's: it goes on as a key of its own
			return n, false
		}
		if d.listBoxKey(f, n, s, i) {
			return n, true
		}
	}
	if k != input.KeyUnknown && d.browserPage() {
		return n, d.pageKey(f, n, m, i, k)
	}
	if isEnter(k) && (checks(n) || d.radioInput(n)) {
		return n, d.submitsFrom(n)
	}
	if d.stopKey(n, i, k, f.RawDown(int(input.KeyShift))) {
		f.CaptureKeys(int(scrollingKey(i, k)))
		return n, true
	}
	if d.intent(n, m, i) || d.scrollOrBack(f, n, i, k, false) {
		return n, true
	}
	if dir := focusDir(i); dir != (geom.Vec2{}) {
		if d.focusTowards(dir) {
			d.enterFrame(dir)
		} else if d.focus.Active() {
			d.leaveFrame(dir)
		}
		return n, true
	}
	return n, false
}

func isEnter(k input.Key) bool { return k == input.KeyEnter || k == input.KeyPadEnter }

// submitsFrom is Enter on n, a check or a radio of a program: Space is what ticks it, and Enter
// submits its form, as in a field. It reports whether it has one; without, the key is the program's.
func (d *Document) submitsFrom(n *Node) bool {
	if dom.FormOf(n) == nil {
		return false
	}
	d.implicitSubmit(n)

	return true
}

// pageKey answers the key k, whose intent is i, for the focused n of a browser's page, whose
// machine is m, and reports whether it was taken. A key its control leaves scrolls the page, and
// never moves the focus: only a pad's does.
func (d *Document) pageKey(f inputfeed.Feed, n *Node, m any, i control.Intent, k input.Key) bool {
	if isEnter(k) && (checks(n) || slides(n) || d.isRadio(n)) {
		// Space is what checks: Enter submits the form, as in a field
		d.implicitSubmit(n)
		return true
	}

	if k == input.KeySpace && d.spaceDown(n) {
		return true
	}
	if slides(n) {
		i = d.rangeArrow(n, i)
	}

	overLink := isLink(n) && k == input.KeySpace // Enter is what follows a link
	if !overLink && d.intent(n, m, i) {
		return true
	}

	return d.scrollOrBack(f, n, i, k, true)
}

// scrollOrBack answers a key or a pad's button that the control of the focused n left: it scrolls
// what holds n, the arrows and Space too when free, as in a browser's page, and Back goes to the
// program. It reports whether it was taken.
func (d *Document) scrollOrBack(f inputfeed.Feed, n *Node, i control.Intent, k input.Key, free bool) bool {
	shift := f.RawDown(int(input.KeyShift))
	if d.scrollKey(n, i, k, free, shift) || free && d.scrollRound(i, k, shift) {
		f.CaptureKeys(int(scrollingKey(i, k)))
		return true
	}
	if i == control.Back {
		d.events = append(d.events, BackPressed{Node: n})
		return true
	}

	return false
}

// browserPage reports whether the keys of d are a browser's: d is a page written for one
// (BrowserSheets) whose viewport scrolls, whatever Document frames it, as a browser's own screen
// does.
func (d *Document) browserPage() bool { return d.browserSheets && d.scrollingViewport }

// scrollRound scrolls a page that d, itself a browser's page, is framed in by the key k that
// nothing of d took, as a browser hands a scroll on from a frame.
func (d *Document) scrollRound(i control.Intent, k input.Key, shift bool) bool {
	for f := d.framed; f != nil && f.host.browserPage(); f = f.host.framed {
		if f.host.scrollKey(f.n, i, k, true, shift) {
			return true
		}
	}

	return false
}

// keySet is the keys a frame took, all of them when a menu takes the typing.
type keySet struct {
	bits [int(input.KeyMenu)/64 + 1]uint64
	all  bool
}

func (s *keySet) add(k input.Key) {
	if k >= 0 && k <= input.KeyMenu {
		s.bits[k/64] |= 1 << (k % 64)
	}
}

func (s *keySet) has(k input.Key) bool { return s.all || s.bits[k/64]&(1<<(k%64)) != 0 }

// keysLeft reports the keys pressed this frame that nothing took as KeyPressed: on the
// focused element n, else the open modal dialog; with neither, they are the game's.
func (d *Document) keysLeft(in *input.State, n *Node, taken *keySet) {
	f := inputfeed.Of(in)
	if taken.all || !f.Changed() {
		return
	}
	if n == nil && len(d.modals) > 0 {
		n = d.modals[len(d.modals)-1]
	}
	if n == nil && d.framed != nil {
		n = d.unfocused()
	}
	if n == nil {
		return
	}
	text := string(in.Text())
	for k := input.Key(0); k <= input.KeyMenu; k++ {
		if taken.has(k) || modifier(k) || !f.RawPressed(int(k)) {
			continue
		}
		d.events = append(d.events, d.keyPressed(f, n, k, text))
		text = ""
	}
	for _, b := range keyPad {
		if f.RawGamepadPressed(int(b)) {
			d.events = append(d.events, KeyPressed{Node: n, Key: input.KeyUnknown, Pad: b})
		}
	}
}

// keyPressed is k pressed on n with the modifiers held, read from the feed
// since a focused field captures them from the window's input.
func (d *Document) keyPressed(f inputfeed.Feed, n *Node, k input.Key, text string) KeyPressed {
	e := KeyPressed{
		Node:    n,
		Key:     k,
		Text:    text,
		Shift:   f.RawDown(int(input.KeyShift)),
		Alt:     f.RawDown(int(input.KeyAlt)),
		Control: f.RawDown(int(input.KeyControl)),
		Super:   f.RawDown(int(input.KeySuper)),
		Repeat:  f.RawRepeated(int(k)) && !f.RawPressed(int(k)),
	}
	e.Command = e.Control
	if d.platform == textedit.Mac {
		e.Command = e.Super
	}
	return e
}

func modifier(k input.Key) bool { return k >= input.KeyLeftShift && k <= input.KeyRightSuper }

// currentPlatform is the platform whose key conventions the Document follows.
var currentPlatform = textedit.Current //nolint:gochecknoglobals // tests swap it to check other platforms' keys

// intent hands i to n's machine, reporting whether it took it.
func (d *Document) intent(n *Node, m any, i control.Intent) bool {
	type doer interface {
		Handles(control.Intent) bool
		Do(control.Intent) control.Events
	}
	if toggles(n) && i == control.Activate {
		d.click(n)
		return true
	}
	if isGrid(n) {
		return d.gridIntent(n, i)
	}
	if isSortHeader(n) {
		return d.titleIntent(n, i)
	}
	if isListbox(n) {
		return d.listboxIntent(n, i)
	}
	if isTab(n) {
		if i == control.Activate {
			d.click(n)
			return true
		}
		return d.tabArrow(n, i)
	}
	if d.isRadio(n) {
		if i == control.Activate {
			d.click(n)
			return true
		}
		return d.radioArrow(n, i)
	}
	if m == nil && i == control.Activate && pressable(n) {
		d.fire(n, control.Clicked)
		return true
	}
	if x, ok := m.(doer); ok && x.Handles(i) {
		e := x.Do(i)
		d.fire(n, e)
		if _, button := m.(*control.Button); button && e.Has(control.Clicked) {
			d.dialogClick(n)
			d.popoverClick(n)
			d.submitClick(n)
		}
		return true
	}
	return false
}

// enter types what the player typed in the text field n, whose text is t.
func (d *Document) enter(n *Node, t *control.Text, typed []rune) {
	for _, r := range typed {
		if num, ok := d.machine(n).(*control.Number); ok {
			d.fire(n, num.Type(string(r)))
			continue
		}
		d.fire(n, t.Type(string(r)))
		if r == ':' && isShortcodeField(n) {
			d.expandShortcode(n, t)
		}
	}
}

// edit hands a focused text field the typed text and the editing keys,
// once its OnKey callbacks heard them.
func (d *Document) edit(c *twod.Canvas, in *input.State, n *Node, t *control.Text) {
	f := inputfeed.Of(in)
	m := textedit.Mods{
		Shift:   f.RawDown(int(input.KeyShift)),
		Control: f.RawDown(int(input.KeyControl)),
		Alt:     f.RawDown(int(input.KeyAlt)),
		Super:   f.RawDown(int(input.KeySuper)),
	}
	traceFieldKeys(f, m)
	prevented, typed, stays := d.fieldKeys(c, in, n, t)
	if !stays {
		keytrace.Printf("ui: the field lost the focus to a key handler")
		return
	}
	if !m.Super && !m.Control {
		d.enter(n, t, typed)
	}
	if d.compose(in, n, t) {
		// its keys are the input method's until it ends
		return
	}
	if isShortcodeField(n) {
		defer d.suggest(n, t)
		if sg := d.suggests[n]; sg != nil && len(sg.matches) > 0 {
			f.CaptureGamepadButtons(navPad...)
		}
		if d.suggestionKeys(in, n, t) {
			return
		}
	}
	var clip textedit.Clipboard
	if w := c.Window(); w != nil {
		clip = w
	}
	if f.RawPressed(int(input.KeyEscape)) && !prevented.has(input.KeyEscape) {
		if t.Handles(control.Back) {
			d.fire(n, t.Do(control.Back))
		} else if !d.backFromTop() && !d.browserPage() {
			d.moveFocus(func() bool { d.focus.Blur(); return true })
		}
		return
	}
	d.editKeys(f, n, t, m, clip, prevented)
}

// editKeys has the focused text field n, whose text is t, act on the editing keys pressed with m
// held, but for those prevented.
func (d *Document) editKeys(
	f inputfeed.Feed,
	n *Node,
	t *control.Text,
	m textedit.Mods,
	clip textedit.Clipboard,
	prevented keySet,
) {
	for _, k := range textedit.Keys {
		if !f.RawPressed(int(k)) && !f.RawRepeated(int(k)) || prevented.has(k) {
			continue
		}
		if k == input.KeyTab {
			d.tab(m.Shift)
			return
		}
		if num, ok := d.machine(n).(*control.Number); ok && (k == input.KeyUp || k == input.KeyDown) {
			d.stepNumber(n, num, control.KeyIntent(k), m.Shift)
			continue
		}
		if textedit.Scrolls(d.platform, k, m) {
			d.scrollOrBack(f, n, control.KeyIntent(k), k, false)
			continue
		}
		a, extend := textedit.Resolve(d.platform, k, m)
		if a == textedit.None || d.pagesNoLine(a, t) {
			continue
		}
		if a == textedit.Submit || a == textedit.Newline {
			settle(d.machine(n))
		}
		d.fire(n, t.Key(a, extend, clip))
	}
}

// pagesNoLine reports whether a goes by a page in a field of one line, which on macOS has none.
func (d *Document) pagesNoLine(a textedit.Action, t *control.Text) bool {
	paged := a == textedit.PageUp || a == textedit.PageDown

	return paged && !t.Multiline() && d.platform == textedit.Mac
}

// fieldKeys tells the OnKey callbacks of the focused text field n and its
// ancestors each key pressed or repeated this frame, with the character it
// typed, before n acts on them (decision 0142). It returns the keys a
// callback prevented, the text left to type, without what those typed,
// and whether n still has the focus and t as its
// field: a callback may blur it or move the focus on.
func (d *Document) fieldKeys(c *twod.Canvas, in *input.State, n *Node, t *control.Text) (keySet, []rune, bool) {
	var prevented keySet
	typed := in.Text()
	var w *world.World
	if c != nil {
		w = c.World()
	}
	if w == nil || !d.heardKeys(n, EventKey) {
		return prevented, typed, true
	}
	stays := true
	prevented, typed = d.tellStrokes(w, inputfeed.Of(in), n, typed, func(input.Key) bool {
		stays = d.focused() == n && textOf(d.machine(n)) == t

		return stays
	})
	if !stays {
		return prevented, nil, false
	}

	return prevented, typed, true
}

// heardKeys reports whether a key on n, that goes down (EventKey) or comes up (EventKeyUp),
// reaches a callback: of n, of an ancestor, or of the Document round d from its iframe up.
func (d *Document) heardKeys(n *Node, t EventType) bool {
	if heardUp(n, t) {
		return true
	}
	f := d.framed
	return f != nil && f.host.heardKeys(f.n, t)
}

// heardUp reports whether n or an ancestor has a handler for t, the document node of a page
// given (Page) among them.
func heardUp(n *Node, t EventType) bool {
	for ; n != nil; n = n.Parent() {
		if handles(n, t) {
			return true
		}
	}
	return false
}

// states sets each element's hover, active and focus pseudo-classes. While
// another owns d's window (a modal of another Document), d's focused
// element keeps the focus but matches neither :focus nor :focus-visible
// (decision 0073), nor its ancestors :focus-within. An iframe holding
// the focus of its Document holds the page's, so the elements round it
// match :focus-within as in Chrome.
//
// Only the elements that held a state last frame or hold one now can
// change, so it visits those rather than the tree.
func (d *Document) states() {
	focused, takes := d.focused(), d.takes()
	d.forgetSpace()
	d.within = d.within[:0]
	for n, held := range d.pinned {
		if held&dom.Focus != 0 {
			d.within = ancestry(d.within, n)
		}
	}
	if focused != nil && takes {
		d.within = ancestry(d.within, focused)
	}
	set := func(n *Node) {
		held := d.pinned[n]
		dom.SetState(n, dom.Hover, contains(d.hovered, n) || held&dom.Hover != 0)
		dom.SetState(n, dom.Active, contains(d.pressed, n) || contains(d.spaced, n) || held&dom.Active != 0)
		parts := held & (dom.PartHover | dom.PartActive)
		if len(d.hovered) > 0 && d.hovered[0] == n {
			parts |= d.overParts
		}
		if len(d.pressed) > 0 && d.pressed[0] == n {
			parts |= d.pressedParts
		}
		dom.SetState(n, (dom.PartHover|dom.PartActive)&^parts, false)
		dom.SetState(n, parts, true)
		dom.SetState(n, dom.Focus, n == focused && takes || held&dom.Focus != 0)
		dom.SetState(n, dom.FocusVisible, n == focused && takes && d.focus.Active() || held&dom.FocusVisible != 0)
		dom.SetState(n, dom.FocusWithin, contains(d.within, n) || held&dom.FocusWithin != 0)
	}
	for _, n := range d.stated {
		set(n)
	}
	d.stated = d.stated[:0]
	add := func(n *Node) {
		if n != nil && !n.IsText() {
			d.stated = append(d.stated, n)
			set(n)
		}
	}
	for _, n := range d.hovered {
		add(n)
	}
	for _, n := range d.pressed {
		add(n)
	}
	for _, n := range d.spaced {
		add(n)
	}
	add(focused)
	for n := range d.pinned {
		add(n)
	}
	for _, n := range d.within {
		add(n)
	}
	forgetPast(d.within)
	forgetPast(d.stated)
	d.pin()
}

// ancestry is to with n and its ancestors added, those not in it yet.
func ancestry(to []*Node, n *Node) []*Node {
	for ; n != nil; n = dom.ParentOf(n) {
		if !contains(to, n) {
			to = append(to, n)
		}
	}
	return to
}

// pin sets the pseudo-classes a test page pinned on its nodes.
func (d *Document) pin() {
	for n, s := range d.pinned {
		dom.SetState(n, s, true)
	}
}

// dragThumb scrolls the container whose thumb the pointer, at at, drags; let go, it snaps.
func (d *Document) dragThumb(in *input.State, at geom.Vec2) {
	n := d.dragging
	b := d.scroller(n)
	if b == nil {
		d.dragging = nil
		return
	}

	s := d.scrolling(n)
	held := paint.Pointer{At: at, Down: d.leftHolds(in)}
	off, _ := s.Input(paint.BarsOf(b, origin(b)), held, d.lineStep(b))
	if d.letGoFurther {
		s.LetGo()
	}
	d.noteScrolled(d.scrollerOf(n), b.Scroll, off)
	d.setScroll(b, off)

	if !s.Dragging() {
		d.dragging = nil
		d.scrollBoxTo(b, b.Scroll, snapEnd, true, false)
	}
}

// scrollPointer scrolls by the pointer, before anything else takes it: a
// held thumb drags its container, a press on a bar takes the pointer for
// its container, and the wheel (Shift+wheel sideways) turns the innermost
// container under the pointer that can still scroll that way, else the
// next one out. It reports whether the bars took the pointer.
func (d *Document) scrollPointer(c *twod.Canvas, in *input.State, hit *box.Box) bool {
	if d.tree == nil {
		return false
	}
	at := d.mouse(c)
	if d.resizing != nil {
		d.dragResize(in, at)
		return true
	}
	if d.dragging != nil {
		d.dragThumb(in, at)
		return true
	}
	if d.trackHeld != nil {
		d.holdTrack(in, at)
		return true
	}
	held := scrollContainers(hit)
	if in.Pressed(input.MouseLeft) && (d.pressResizer(hit, at) || d.pressBars(held, at)) {
		return true
	}
	w := d.turned(in)
	if w == (geom.Vec2{}) {
		return false
	}
	if child := frameOf(firstOf(d.hovered)); child != nil && child.framed != nil && child.wheels(w) {
		return false
	}
	d.turn(held, w, in.WheelPrecise())

	return false
}

// pressBars has a press at at on a bar of one of held take the pointer:
// on a thumb to drag it, on a track to page it and, held, page on. It
// reports whether a bar took it.
func (d *Document) pressBars(held []*box.Box, at geom.Vec2) bool {
	for _, b := range held {
		bars := paint.BarsOf(b, origin(b))
		if !bars.Over(at) {
			continue
		}
		s := d.scrolling(b.Node)
		port := snapportOf(b)
		page := geom.V2(pageStep(port.X), pageStep(port.Y))
		off, _ := s.Input(bars, paint.Pointer{At: at, Pressed: true, Down: true, Page: page, Line: lineScroll},
			d.lineStep(b))
		if s.Dragging() {
			d.scrollerOf(b.Node).glide = nil
			d.setScroll(b, off)
			d.dragging = b.Node
		} else if by := off.Sub(bars.Scroll); by != (geom.Vec2{}) {
			from := d.userAim(b)
			d.userScroll(b, bars.Clamp(d.snap(b, from, bars.Clamp(from.Add(by)), snapPage)), byKeys)
			d.trackHeld = newTrackHold(b.Node, by, page, d.clock)
		}
		return true
	}
	return false
}

// scrollKey scrolls the innermost container holding n, n included, that
// can still move that way, as Chrome's keys: PageUp and PageDown by
// seven eighths of its snapport (pageStep), Home and End to its start or
// end and, where they are free to and the viewport scrolls, a page's, the
// arrows by 40 points and Space by a page, back with Shift: with nothing
// focused, or in a browser's page.
// The scroll glides from where a glide under way is going, unless the
// user's scrolls are instant. n is the focused element, whose own
// control left the key, or with nothing focused what is under the
// pointer, as a browser pages what the pointer is over. It reports
// whether it scrolled.
func (d *Document) scrollKey(n *Node, i control.Intent, k input.Key, free, shift bool) bool {
	if d.tree == nil || n == nil {
		return false
	}
	way, kind, ok := keyScroll(i, k, free && d.scrollingViewport, shift)
	if !ok {
		return false
	}
	for _, s := range scrollContainers(d.tree.Of[n]) {
		if d.scrollBox(s, way, kind, k) || overscrollContained(s, d.keyWay(s, way, kind, k)) {
			return true
		}
	}
	return false
}

// keyWay is the way the key k scrolls s for way.
func (d *Document) keyWay(s *box.Box, way geom.Vec2, kind snapKind, k input.Key) geom.Vec2 {
	if kind == snapPage && k == input.KeySpace || kind == snapEnd && d.platform == textedit.Mac {
		return alongBlocks(s, way)
	}

	return way
}

// scrollBox scrolls s by the key k, and reports whether it could go further that way.
func (d *Document) scrollBox(s *box.Box, way geom.Vec2, kind snapKind, k input.Key) bool {
	bars := paint.BarsOf(s, origin(s))
	from := d.userAim(s)
	off := from
	dir := d.keyWay(s, way, kind, k)
	switch kind {
	case snapEnd:
		off = toEnd(off, dir, bars.Start)
	case snapPage:
		port := snapportOf(s)
		off = off.Add(geom.V2(dir.X*pageStep(port.X), dir.Y*pageStep(port.Y)))
	case snapAhead, snapNext:
		off = off.Add(dir.Scale(lineScroll))
	}
	off = bars.Clamp(off)
	if off == from {
		return false
	}
	d.userScroll(s, bars.Clamp(d.snap(s, from, off, kind)), byKeys)

	return true
}

// alongBlocks is the way down, way, as Space, and Home and End on macOS,
// scroll s: along its blocks, as Chrome's, leftwards in a writing mode
// whose blocks start on the right. Page Up and Page Down, and Home and End
// elsewhere, scroll the page as they point whatever its writing mode. A
// viewport's blocks are its root's.
func alongBlocks(s *box.Box, way geom.Vec2) geom.Vec2 {
	mode := blocksOf(s)
	if !mode.Vertical() {
		return way
	}
	if mode.BlockFromRight() {
		return geom.V2(-way.Y, 0)
	}
	return geom.V2(way.Y, 0)
}

// blocksOf is the writing mode the blocks of the scroller s run in: its
// own, a viewport's its root's.
func blocksOf(s *box.Box) computed.WritingMode {
	st := s.Style
	if s.Kind == box.Viewport && len(s.Children) > 0 {
		st = s.Children[0].Style
	}
	if st == nil {
		return computed.HorizontalTB
	}
	return st.Mode
}

// toEnd is off taken to the start or the end of a scroller that starts at
// start, along the axis of way.
func toEnd(off, way, start geom.Vec2) geom.Vec2 {
	end := func(way, start, off float32) float32 {
		switch {
		case way < 0:
			return start
		case way > 0:
			return math.MaxFloat32
		}
		return off
	}
	return geom.V2(end(way.X, start.X, off.X), end(way.Y, start.Y, off.Y))
}

// keyScroll is the way the key k of intent i scrolls and how, as Chrome
// snaps it: by a line, a page or to an end. The arrows and Space scroll
// only where free.
func keyScroll(i control.Intent, k input.Key, free, shift bool) (geom.Vec2, snapKind, bool) {
	switch i {
	case control.PageUp:
		return geom.V2(0, -1), snapPage, true
	case control.PageDown:
		return geom.V2(0, 1), snapPage, true
	case control.Home:
		return geom.V2(0, -1), snapEnd, true
	case control.End:
		return geom.V2(0, 1), snapEnd, true
	case control.Activate:
		if free && k == input.KeySpace {
			if shift {
				return geom.V2(0, -1), snapPage, true
			}
			return geom.V2(0, 1), snapPage, true
		}
	case control.Up, control.Down, control.Left, control.Right:
		if free && k != input.KeyUnknown {
			return focusDir(i), snapNext, true
		}
	case control.None, control.Back:
	}
	return geom.Vec2{}, 0, false
}

// scrollingKey is the key k that scrolled for i, taken from the game only
// when it scrolled something: a pad's page intent takes its page key.
func scrollingKey(i control.Intent, k input.Key) input.Key {
	if k != input.KeyUnknown {
		return k
	}
	return pageKey(i)
}

// pageKey is the key that pages a scroll container for i.
func pageKey(i control.Intent) input.Key {
	switch i {
	case control.PageUp:
		return input.KeyPageUp
	case control.PageDown:
		return input.KeyPageDown
	case control.Home:
		return input.KeyHome
	case control.End:
		return input.KeyEnd
	case control.None, control.Activate, control.Back, control.Up, control.Down, control.Left, control.Right:
		// scrollKey pages only by the four above
	}
	return 0
}

// focusDir is the direction i moves the focus in, none for the intents that
// don't.
func focusDir(i control.Intent) geom.Vec2 {
	switch i {
	case control.Up:
		return geom.Vec2{Y: -1}
	case control.Down:
		return geom.Vec2{Y: 1}
	case control.Left:
		return geom.Vec2{X: -1}
	case control.Right:
		return geom.Vec2{X: 1}
	case control.None, control.Activate, control.Back, control.Home, control.End, control.PageUp, control.PageDown:
		// they don't move the focus
	}
	return geom.Vec2{}
}

// pointed is the innermost element under the pointer, the root when
// there is none.
func (d *Document) pointed() *Node {
	if len(d.hovered) > 0 {
		return d.hovered[0]
	}
	return d.top()
}

// reveal scrolls each container holding n, innermost first, by the least
// that brings n into its view: its nearest edge to the view's, or its
// start when it is bigger than the view. With start its block start goes
// to the view's, the top, or the right or left side of a container whose
// blocks run that way, as far as the container scrolls.
func (d *Document) reveal(n *Node, start bool) {
	if d.tree == nil {
		return
	}
	b := d.tree.Of[n]
	if b == nil {
		return
	}
	type move struct {
		b        *box.Box
		from, to geom.Vec2
	}
	var moves []move
	m := b.Style.Snap.Margin
	for _, s := range scrollContainersRound(b) {
		bars := paint.BarsOf(s, origin(s))
		r, v := b.Rect(), portOf(s, bars)
		r = geom.Rect{X: r.X - m.Left.At(0), Y: r.Y - m.Top.At(0), W: r.W + m.Left.At(0) + m.Right.At(0),
			H: r.H + m.Top.At(0) + m.Bottom.At(0)}
		if st := snapStyle(s); st != nil {
			p := st.Snap.Padding
			top, left := p.Top.At(v.H), p.Left.At(v.W)
			v = geom.Rect{X: v.X + left, Y: v.Y + top, W: v.W - left - p.Right.At(v.W), H: v.H - top - p.Bottom.At(v.H)}
		}
		off := bars.Scroll.Add(geom.V2(nearest(r.X, r.W, v.X, v.W), nearest(r.Y, r.H, v.Y, v.H)))
		if start {
			switch mode := blocksOf(s); {
			case mode.BlockFromRight():
				off.X = bars.Scroll.X + r.X + r.W - (v.X + v.W)
			case mode.Vertical():
				off.X = bars.Scroll.X + r.X - v.X
			default:
				off.Y = bars.Scroll.Y + r.Y - v.Y
			}
		}
		from := s.Scroll
		off = bars.Clamp(d.snap(s, from, bars.Clamp(off), snapEnd))
		moves = append(moves, move{s, from, off})
		// the containers further out are scrolled from where this one lands
		s.Scroll = off
	}
	for _, mv := range moves {
		mv.b.Scroll = mv.from
		st := snapStyle(mv.b)
		d.scrollerOf(mv.b.Node).wheeling = false
		d.glideTo(mv.b, d.scrollerOf(mv.b.Node), mv.from, mv.to, st != nil && st.Snap.Smooth)
	}
}

// nearest is how far a view from v of length vl moves for a thing from
// a of length al to show: its start or end to the view's nearest edge, 0
// when it already shows.
func nearest(a, al, v, vl float32) float32 {
	switch {
	case a < v || al > vl:
		return a - v
	case a+al > v+vl:
		return a + al - (v + vl)
	}
	return 0
}

func scrolls(o computed.Overflow) bool { return o == computed.Scroll || o == computed.OverflowAuto }

// scroller is the box whose scroll offset n keeps: n's own, or for the
// root element of a viewport that scrolls, the viewport's.
func (d *Document) scroller(n *Node) *box.Box {
	if root := d.tree.Root; root != nil && root.Kind == box.Viewport && root.Node == n {
		return root
	}
	return d.tree.Of[n]
}

// canScroll reports whether a container with bars still has room to
// scroll the way w turns.
func canScroll(bars paint.Bars, w geom.Vec2) bool {
	const eps = 0.01
	lo := bars.Start
	hi := bars.Clamp(geom.V2(math.MaxFloat32, math.MaxFloat32))
	return w.Y > 0 && bars.Scroll.Y < hi.Y-eps || w.Y < 0 && bars.Scroll.Y > lo.Y+eps ||
		w.X > 0 && bars.Scroll.X < hi.X-eps || w.X < 0 && bars.Scroll.X > lo.X+eps
}

func origin(b *box.Box) geom.Vec2 { r := b.Rect(); return geom.V2(r.X, r.Y) }

// lineStep is a wheel line in b: its font's line height.
func (d *Document) lineStep(b *box.Box) float32 {
	m := d.fonts.Metrics(b.Style.Font)
	return m.Ascent + m.Descent + m.LineGap
}

func (d *Document) scrolling(n *Node) *paint.Scrolling {
	if d.scrolls == nil {
		d.scrolls = map[*Node]*paint.Scrolling{}
	}
	s := d.scrolls[n]
	if s == nil {
		s = &paint.Scrolling{}
		d.scrolls[n] = s
	}
	return s
}

// setScroll scrolls b's node to off: kept on the node for later layouts,
// which clamp it, and on the box for this frame's paint.
func (d *Document) setScroll(b *box.Box, off geom.Vec2) {
	dom.Data(b.Node).SetScroll(off)
	b.Scroll = off
	d.noteMoved(b.Node)
	d.scrolled = true
}

// labelable reports whether a label can name n: a control, or what shows
// a value, as in HTML.
func labelable(n *Node) bool {
	t := dom.TagOf(n)

	return operated(n) || progresses(n) || t == dom.Input || t == dom.Meter
}

// labelled is the control label l names: the one its for attribute gives,
// else the first one inside it, as HTML's implicit label. A label is
// nothing a label can name, as in HTML, so no click goes round a loop.
func (d *Document) labelled(l *Node) *Node {
	if id, ok := l.Attr("for"); ok {
		named := d.byID(id)
		if named != nil && labels(named) {
			return nil
		}

		return named
	}
	var found *Node
	dom.Walk(l, func(n *Node) bool {
		if found != nil {
			return false
		}
		if labelable(n) {
			found = n
			return false
		}
		return true
	})
	return found
}

// clicking is how many clicks in a row n's Clicked counts: 2 or 3 for a
// pointer's second or third within 400ms, else 1.
func (d *Document) clicking(n *Node) int {
	if d.pointerClick != n {
		return 1
	}
	if d.lastClick == n && d.clock-d.lastClickAt <= 0.4 && d.clicks < 3 {
		d.clicks++
	} else {
		d.clicks = 1
	}
	d.lastClick, d.lastClickAt = n, d.clock
	return d.clicks
}

// crossed emits PointerLeft for the elements was held and now doesn't,
// innermost first, then PointerEntered for those now holds and was
// didn't, outermost first, as mouseleave and mouseenter.
func (d *Document) crossed(was, now []*Node) {
	for _, n := range was {
		if n != nil && !contains(now, n) {
			d.events = append(d.events, PointerLeft{n})
		}
	}
	for i := len(now) - 1; i >= 0; i-- {
		if n := now[i]; n != nil && !contains(was, n) {
			d.events = append(d.events, PointerEntered{n})
		}
	}
}

// traceFieldKeys traces, under EMBER_TRACE_KEYS, the keys a focused field
// sees pressed this frame and the modifiers held with them.
func traceFieldKeys(f inputfeed.Feed, m textedit.Mods) {
	if !keytrace.On() {
		return
	}
	var pressed []string
	for _, k := range textedit.Keys {
		if f.RawPressed(int(k)) || f.RawRepeated(int(k)) {
			pressed = append(pressed, k.String())
		}
	}
	if len(pressed) == 0 {
		return
	}
	keytrace.Printf(
		"ui: the focused field sees %v (super %t control %t shift %t alt %t)",
		pressed,
		m.Super,
		m.Control,
		m.Shift,
		m.Alt,
	)
}
