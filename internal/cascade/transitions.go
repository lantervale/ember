package cascade

import (
	"iter"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ease"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/counterstyles"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// Transitions runs CSS transitions: Compute starts them where a style
// change is covered by the element's transition list, and Step advances
// them. Paint reads dom.Data(n).Shown, which is Style itself while nothing
// runs on n.
type Transitions struct {
	nodes map[*dom.Node]*nodeAnim
	root  *dom.Node
	// given is the sheets the last Compute had, all the same behind the
	// default's, kept so a frame like the last allocates nothing.
	given, all []*rules.Sheet
	// hintings are what attributes say by the hints of all.
	hintings []*hinting
	// start is the sheet under every other (StartFrom), nil for none.
	start *rules.Sheet
	// defaults are the sheets given at the default's rank (AddDefault).
	defaults []prepared
	// defaultCount is how many of all stand at the default's rank, the first ones.
	defaultCount int
	changed      func(n *dom.Node, old, next *computed.Computed)
	// watcher is called with each element Compute restyles, for the
	// Document to know what changed in a frame (Tell).
	watcher func(n *dom.Node)
	m, pm   matcher
	// computed counts the elements restyled, for tests.
	computed   int
	recustomed int
	restyles   Restyles
	// shows is whether the last Compute may have changed what is drawn.
	shows bool
	// stylesQueried is set when a container rule reads style (customspass.go).
	stylesQueried bool
	// cache answers an element like one restyled before (stylecache.go),
	// and inlines keeps the parsed style attributes.
	cache   styleCache
	inlines inlineCache
	vars    varsCache
	// inspected counts the cascades set up for an element's computed
	// values (cascaded), and setUps keeps them, for as long as neither
	// the tree nor what t holds changes (changes, touch).
	inspected int
	// numberings counts the times the page was numbered (Numberings).
	numberings int
	// mixed counts the styles worked out again for a colour that moves (mixedIn).
	mixed int
	// aside are the styles worked out for a program under an element that hides them.
	aside    aside
	setUps   map[*dom.Node]*InspectedElement
	setUpAt  [2]uint64
	changes  uint64
	copying  copying
	overlay  bool
	viewport bool
	browser  bool
	exact    bool
	shown    func(text *dom.Node) string
	// media is what @media rules are answered for, off the rules of each
	// sheet they leave out, and ranks the sheets' cascade layers.
	media conditions.Media
	off   [][]bool
	ranks [][]int32
	// startOff is off with the rules of @starting-style on, when some
	// sheet has one (starts).
	startOff [][]bool
	starts   bool
	// back is set while Compute styles what was put in again (restyler.back), and returns is
	// how many were when it last ran.
	back    bool
	returns uint64
	// stale is set once media has changed which rules apply, or what a
	// unit some length is in stands for: the next Compute restyles the
	// whole tree.
	stale bool
	// why says why the next Compute restyles the whole tree, the first
	// cause since the last; wholes are the causes of the whole restyles
	// Compute ran since WholeRestyles last took them.
	why    string
	wholes []string
	// reaches are what the sheets added or removed since the last Compute
	// can restyle, while not stale: their elements alone restyle.
	reaches []reach
	// env is what lengths are measured against: the fonts, and media's
	// viewport, and the containers' boxes.
	env measures
	// queries are the sheets' @container rules, and queried the
	// viewport Requery last answered them in.
	queries []*conditions.ContainerRule
	queried [2]float32
	// styles are the sheets' counter styles, worked out again once the
	// sheets or which of their @counter-style rules hold (stylesOn)
	// change.
	styles   *counterstyles.Set
	stylesOn []bool
	// definedOn is which @property and @function rules put under media
	// query lists stand.
	definedOn []bool
	// anims are the animations of the elements whose style has an
	// animation list, events what they did since Events, and frames the
	// @keyframes rules by name, worked out again once rekey is set.
	anims  map[*dom.Node]*nodeAnims
	events []AnimationEvent
	frames map[string]*rules.Keyframes
	// frameless are the names of animations no sheet has keyframes for, warned of once,
	// and unframed the warnings Compute has not given yet.
	frameless map[string]bool
	unframed  []rules.Warning
	// told are what the transitions did since TransitionEvents.
	told  []TransitionEvent
	rekey bool
	// settling is set while settle restyles what the animations set.
	settling bool
	// pass counts the Computes, and stopped are what the animations of a node moved until this
	// one or the Step before it, and move no more (changesOf).
	pass    uint64
	stopped map[*dom.Node][]moved
	// rounds is how many times settle restyled in the last Compute.
	rounds int
	// resheeted is set when the sheets are not those Compute last restyled by.
	resheeted bool
	// visited counts the nodes Compute has looked at.
	visited int
	// km and kpm match the elements whose keyframes are worked out,
	// probed counting them.
	km, kpm matcher
	probed  int
	// scratch is where a transition's ends are tried for interpolating.
	scratch *computed.Computed
	// defined is what the page's scripts registered (DefineProperty), the
	// language's list, kept as redefine is given it.
	defined any
	// variables are the variables of Go its rules and its elements name.
	variables learnedVariables
}

// nodeAnim is one element's running transitions and the style it shows.
type nodeAnim struct {
	shown *computed.Computed
	// runs are the transitions by their longhand's place in longhands.
	runs map[int]*run
	// touched is set once a refresh made shown, and built once one ever did.
	touched, built bool
	// tint is the colour it shows by inheritance, where an ancestor's moves (carry): tinted.
	tint   color.Color
	tinted bool
	// carried are the longhands that only paint and that it takes from above, where they
	// move (carryPaints).
	carried uint16
	// after is the style its transitions on Style run to, while ending
	// is set.
	after  *computed.Computed
	ending bool
	// held is set while they have the element hold fixed boxes, which their end has it give back.
	held bool
	// customs are the transitions of custom properties, by name.
	customs map[string]*run
}

// run is one transition, between the values of its longhand in two
// styles.
type run struct {
	// pass is the Compute it began in.
	pass                   uint64
	from, to, reverseStart *computed.Computed
	factor                 float32
	elapsed                float32
	delay, length          float32
	easing                 ease.Func
	// started and ended are set once its events told of them.
	started, ended bool
	// passed is the last style that came while an animation moved the same, nil for none. The
	// run goes on to where it went until another comes, as in Chrome.
	passed *computed.Computed
}

func NewTransitions() *Transitions {
	return &Transitions{nodes: map[*dom.Node]*nodeAnim{}, anims: map[*dom.Node]*nodeAnims{}}
}

// OverlayScrollbars has every box that shows scrollbars keep no gutter
// for them (ScrollbarWidth 0, ScrollbarOverlay set), from the next
// element styled: set it before the first Compute.
func (t *Transitions) OverlayScrollbars() {
	t.touch()
	t.overlay = true
}

// ScrollingViewport has the viewport take the root's overflow, or body's
// while the root's is visible, as a browser's does: that element's own
// Overflow is visible, and the root's Viewport (body's, when it gave its
// overflow) is the viewport's style, which scrolls unless the overflow it
// took is hidden. Set it before the first Compute.
func (t *Transitions) ScrollingViewport() {
	t.touch()
	t.viewport = true
}

// BrowserSheets has the sheets start from a browser's own
// (BrowserDefault after Default) and style attributes read as a
// browser's (Browser). Set it before the first Compute.
func (t *Transitions) BrowserSheets() {
	t.touch()
	t.browser = true
}

// ExactNames has attr() look for a name as written on every element, those of HTML too, as in
// an XML document. Set it before the first Compute.
func (t *Transitions) ExactNames() {
	t.touch()
	t.exact = true
}

// StartFrom has the cascade read sheet at the default's rank, under every set
// AddDefault adds. Give it before the first Compute.
func (t *Transitions) StartFrom(sheet *rules.Sheet) {
	t.touch()
	t.start = sheet
}

// AddDefault has the cascade read set at the default's rank, under every author's
// rule, after the sheet of StartFrom and the sets added before. Add it
// before the first Compute. The warnings are what the set gets wrong.
func (t *Transitions) AddDefault(set rules.Stylesheet) []rules.Warning {
	t.touch()
	made := preparedOf(set)
	t.defaults = append(t.defaults, made)

	return made.warns
}

// Defaults are the sheets of the sets AddDefault added, in the order they are
// applied: a set's family before it where the Document has none of its own, and
// after them all what they keep for a Document read as a browser's.
func (t *Transitions) Defaults() []*rules.Sheet {
	var sheets, browsers []*rules.Sheet
	for _, set := range t.defaults {
		if set.family != nil && t.env.initial == nil {
			sheets = append(sheets, set.family)
		}
		sheets = append(sheets, set.sheet)
		if set.browsers != nil && t.browser {
			browsers = append(browsers, set.browsers)
		}
	}

	return append(sheets, browsers...)
}

// defaultSheets are every sheet at the default's rank: that of StartFrom, then those
// of the sets added. It is never nil, which would say that nothing was styled yet.
func (t *Transitions) defaultSheets() []*rules.Sheet {
	sheets := []*rules.Sheet{}
	if t.start != nil {
		sheets = append(sheets, t.start)
	}

	return append(sheets, t.Defaults()...)
}

// ShowText has a ::first-letter take its letter from what shown says a
// text node shows, a translation of its text, in place of its text.
func (t *Transitions) ShowText(shown func(text *dom.Node) string) {
	t.touch()
	t.shown = shown
}

// SetMedia answers the sheets' @media rules for m from now on, and
// reports whether the next Compute restyles anything: the caller then
// flags the root DirtyStyle. A change of which rules apply restyles the
// whole tree; a viewport resized across no rule's boundary restyles only
// the elements that read its units, and costs only the queries where
// none did.
func (t *Transitions) SetMedia(m conditions.Media) bool {
	if m == t.media {
		return false
	}
	t.touch()
	t.media, t.env.media = m, m
	resized := t.env.width != m.Width || t.env.height != m.Height
	flipped := t.env.dark != m.Dark
	rescaled := t.env.dppx != m.Resolution
	blurred := t.env.inactive != m.Inactive
	t.env.width, t.env.height, t.env.dark, t.env.dppx, t.env.inactive = m.Width, m.Height, m.Dark, m.Resolution,
		m.Inactive
	if t.all == nil {
		return false
	}
	if on := counterStylesOn(t.all, m); !slices.Equal(on, t.stylesOn) {
		t.stylesOn, t.styles = on, nil
		t.restyleWhole(WholeCounterStyles)
	}
	if on := RegistrarPlug.On(t.all, holdsFor(m)); !slices.Equal(on, t.definedOn) {
		t.definedOn = on
		t.env.props = t.register()
		t.rekey = true
		t.restyleWhole(WholeProperty)
	}
	if off := mediaOff(t.all, m); !sameOff(off, t.off) {
		t.restyleFlipped(off)
		t.off, t.rekey = off, true
		t.startOff = rulesOff(t.all, m, true)
	}
	if why := t.environmentWhy(resized, flipped, rescaled, blurred); why != "" {
		t.restyleWhole(why)
	} else if resized && len(t.env.viewportReaders) > 0 {
		t.restyleViewportReaders()
		return true
	}
	return t.stale || len(t.reaches) > 0
}

// restyleFlipped has the next Compute restyle what the rules the media
// turned on or off reach, off the rules off from now on; the whole tree
// where a flipped rule reaches beyond its keys.
func (t *Transitions) restyleFlipped(off [][]bool) {
	if t.stale {
		return
	}
	reaches, ok := flippedReach(t.all, t.off, off)
	if !ok {
		t.restyleWhole(WholeMedia)
		return
	}
	t.reaches = append(t.reaches, reaches...)
}

// restyleViewportReaders flags DirtyStyle the elements whose style read a
// unit of the viewport, as Chrome restyles only those when it resizes,
// forgetting those no longer in the tree.
func (t *Transitions) restyleViewportReaders() {
	for n := range t.env.viewportReaders {
		if !t.attached(n) {
			delete(t.env.viewportReaders, n)
			continue
		}
		restyle(n)
	}
}

// SetTitleBarArea gives env(titlebar-area-*) the window's title bar area,
// and reports whether the next Compute restyles the tree: one that read
// them since it was last styled whole, when the area changed.
func (t *Transitions) SetTitleBarArea(a conditions.TitleBarArea) bool {
	if a == t.env.titleBar {
		return false
	}
	t.touch()
	t.env.titleBar = a
	if t.env.titleBarRead {
		t.restyleWhole(WholeTitleBar)
	}
	return t.stale
}

// SetSafeArea gives env(safe-area-inset-*) and env(keyboard-inset-height) what
// the phone and its keyboard cover, and reports
// whether the next Compute restyles the tree: one that read them since it was
// last styled whole, when the area changed.
func (t *Transitions) SetSafeArea(a conditions.SafeArea) bool {
	if a == t.env.safe {
		return false
	}

	t.touch()
	t.env.safe = a
	if t.env.safeRead {
		t.restyleWhole(WholeSafeArea)
	}

	return t.stale
}

// MeasureFonts has the units that read a font (ex, ch, cap, ic, lh and
// the root's) ask font what they stand for; without it they are CSS's
// fallbacks off the font size. Set it before the first Compute.
func (t *Transitions) MeasureFonts(font func(computed.Font) conditions.FontUnits) {
	t.touch()
	t.env.font = font
}

// SetInitialFamily makes family font-family's initial value, what the
// root inherits and initial gives back, in place of sans-serif, and
// leaves html's family out of the user-agent sheet, as Chrome's names
// none. Set it before the first Compute.
func (t *Transitions) SetInitialFamily(family []string) {
	t.touch()
	c := initial.Clone()
	c.Font.Family = family
	t.env.initial = c
}

// MeasureInk has a drop cap (initial-letter) ask ink where its glyphs
// draw, as Chrome sizes the box round their ink; without it the box is
// as long as the letters' advance, and ends at their baseline.
func (t *Transitions) MeasureInk(
	ink func(f computed.Font, text string, o computed.TextOrientation) (computed.Ink, bool),
) {
	t.touch()
	t.env.ink = ink
}

// FontsChanged tells that what MeasureFonts answers may have changed, a
// font having landed, and reports whether some length reads it: the
// caller then flags the root DirtyStyle, and the next Compute restyles
// the whole tree.
func (t *Transitions) FontsChanged() bool {
	t.touch()
	if t.env.used&values.FontUnits == 0 {
		return false
	}
	t.restyleWhole(WholeFonts)
	return true
}

// SetSheets has the cascade read sheets, the author's, from now on:
// what Matched and Computed answer from at once, and what the next
// Compute styles the whole tree again from when they are not those it
// had. Compute calls it with its own.
func (t *Transitions) SetSheets(sheets []*rules.Sheet) {
	t.touch()
	if slices.Equal(t.given, sheets) && t.all != nil {
		return
	}
	if t.all != nil && !t.stale {
		if reaches, ok := sheetsReach(t.given, sheets); ok {
			t.reaches = append(t.reaches, reaches...)
		} else {
			t.restyleWhole(WholeSheets)
		}
	}
	t.rekey = true
	t.resheeted = t.all != nil
	t.given = slices.Clone(sheets)
	all := t.defaultSheets()
	t.defaultCount = len(all)
	all = append(all, sheets...)
	t.all = all
	t.hintings = hintingsOf(t.all)
	t.styles, t.stylesOn = nil, counterStylesOn(t.all, t.media)
	t.off, t.ranks, t.queries = mediaOff(t.all, t.media), LayerRanks(t.all), containerQueries(t.all)
	t.stylesQueried = slices.ContainsFunc(t.queries, (*conditions.ContainerRule).ReadsStyle)
	t.starts = startingRules(t.all)
	t.startOff = rulesOff(t.all, t.media, true)
	t.definedOn = RegistrarPlug.On(t.all, holdsFor(t.media))
	t.env.variables = &t.variables
	t.variables.learnSheets(t.all)
	t.env.props = t.register()
}

// Compute restyles root as css.Compute does, starting a transition for
// each changed property its new style's transitions cover.
// Nothing is done while root and its tree are clean.
func (t *Transitions) Compute(root *dom.Node, sheets []*rules.Sheet) []rules.Warning {
	t.touch()
	t.root = root
	dirty := dom.DirtyStyle | dom.DirtyTree | dom.DirtyState | dom.DirtyDescendant
	if d := dom.Data(root); d.Style != nil && d.Dirty&dirty == 0 && !t.stale {
		return nil
	}
	t.SetSheets(sheets)
	t.pass++
	defer func() { clear(t.stopped) }() // the map may be made meanwhile
	t.restyles, t.shows = Restyles{}, false
	t.m.defaults, t.pm.defaults = t.defaultCount, t.defaultCount
	t.m.off, t.pm.off, t.m.ranks, t.pm.ranks, t.m.env, t.pm.env = t.off, t.off, t.ranks, t.ranks, &t.env, &t.env
	if t.changed == nil {
		t.changed = t.restyled
	}
	if t.styles == nil {
		t.styles = authorStyles(t.all, t.media)
	}
	r := restyler{
		sheets:        t.all,
		hintings:      t.hintings,
		styles:        t.styles,
		changed:       t.changed,
		again:         t.recounted,
		hid:           t.hid,
		inPage:        t.inPage,
		back:          &t.back,
		starts:        t.starts,
		drew:          t.copying.visit,
		redrawn:       t.watcher,
		m:             &t.m,
		pm:            &t.pm,
		over:          t.overrides,
		transit:       t.transition,
		transits:      t.Running,
		afterChange:   t.after,
		computed:      &t.computed,
		numberings:    &t.numberings,
		retaken:       &t.recustomed,
		stylesQueried: t.stylesQueried,
		overlay:       t.overlay,
		viewport:      t.viewport,
		browser:       t.browser,
		exactNames:    t.exact,
		shown:         t.shown,
		env:           &t.env,
		cache:         &t.cache,
		inlines:       &t.inlines,
		vars:          &t.vars,
		resheeted:     t.resheeted,
	}
	t.resheeted = false
	if t.cache.open(t.all, t.stale) {
		t.vars.clear()
	}
	defer t.cache.sweep()
	if !t.stale && len(t.reaches) > 0 {
		invalidate(root, t.reaches)
	}
	t.reaches = nil
	if t.stale {
		t.wholes = append(t.wholes, t.cause())
	}
	t.endReturned()
	r.learnBelow(root, false)
	learned := t.registerLearned()
	before := t.stale || learned || t.rekey
	// What styles the whole page again, as the medium, a font that landed or
	// the scale, may be read by any keyframe.
	t.rekey = t.rekey || t.stale || learned
	r.run(root, t.stale || learned)
	t.restyles = r.restyles
	t.stale = false
	if len(t.anims) > 0 || t.rekey {
		t.settle(func() { r.run(root, false) })
	}
	t.shows = before || r.shows
	t.visited += r.visited
	t.refresh()
	t.copyUses()

	unframed := t.unframed
	t.unframed = nil

	return slices.Concat(t.variables.warnings(), r.warns, unframed)
}

// Why a Compute restyles the whole tree, as WholeRestyles names them.
const (
	// WholeMedia: a media query answers otherwise, a rule on or off.
	WholeMedia = "media"
	// WholeCounterStyles: a @counter-style's media answers otherwise.
	WholeCounterStyles = "counter-styles"
	// WholeMediaRead: a computed value had read the media, through if()
	// or a custom function.
	WholeMediaRead = "media-read"
	// WholeViewport: the viewport changed and a value reads it where the
	// element cannot be told.
	WholeViewport = "viewport"
	// WholePreferences: the colour scheme or the motion preference flipped
	// and a value had read it.
	WholePreferences = "preferences"
	// WholeScale: the device pixel ratio changed.
	WholeScale = "scale"
	// WholeFocus: the window's focus changed and a value had read it.
	WholeFocus = "focus"
	// WholeTitleBar: the title bar area changed and a value had read it.
	WholeTitleBar = "title-bar"
	// WholeSafeArea: what the phone covers changed and a value had read it.
	WholeSafeArea = "safe-area"
	// WholeFonts: a font landed and a length reads one.
	WholeFonts = "fonts"
	// WholeSheets: the sheets changed further than their keys reach.
	WholeSheets = "sheets"
	// WholeProperty: a property was registered, or the media of a rule
	// defining one answers otherwise.
	WholeProperty = "property"
	// WholeUnsaid: a cause no one named.
	WholeUnsaid = "unsaid"
)

// restyleWhole has the next Compute restyle the whole tree, for why: the
// first cause since the last whole restyle is the one it is named by.
func (t *Transitions) restyleWhole(why string) {
	t.stale = true
	if t.why == "" {
		t.why = why
	}
}

// cause takes the cause of the whole restyle about to run.
func (t *Transitions) cause() string {
	why := t.why
	t.why = ""
	if why == "" {
		return WholeUnsaid
	}
	return why
}

// environmentWhy says why a change of the media restyles the whole tree
// without a rule going on or off, "" when it need not: a value had read
// the media, the viewport resized where a reader cannot be told, the
// preferences flipped and were read, the scale changed, or the focus
// changed and was read.
func (t *Transitions) environmentWhy(resized, flipped, rescaled, blurred bool) string {
	switch {
	case t.env.mediaRead:
		return WholeMediaRead
	case resized && t.env.viewportUnplaced:
		return WholeViewport
	case flipped && t.env.prefersRead:
		return WholePreferences
	case rescaled:
		return WholeScale
	case blurred && t.env.inactiveRead:
		return WholeFocus
	}
	return ""
}

// WholeRestyles are the causes of the restyles of the whole tree Compute
// ran since they were last taken, in order, each a Whole… constant; nil
// for none. Nothing is kept beyond them: a profiler takes them each
// frame.
func (t *Transitions) WholeRestyles() []string {
	wholes := t.wholes
	t.wholes = nil
	return wholes
}

// Restyled is how many elements Compute has worked the style of out so
// far: what a change cost, for tests and tools.
func (t *Transitions) Restyled() int { return t.computed }

// Mixed is how many styles were worked out again so far because a colour that moves is read
// in an expression, as a color-mix() of currentcolor: for tests and tools.
func (t *Transitions) Mixed() int { return t.mixed }

// Numberings is how many times the lists, counters and quotes of the page were numbered so far:
// each is a walk of all of it, for tests and tools.
func (t *Transitions) Numberings() int { return t.numberings }

// Restyles is why the elements the last Compute worked out were: for
// tools reading what a change cost.
func (t *Transitions) Restyles() Restyles { return t.restyles }

// Recustomed is how many elements took their old style with the custom
// properties their parent passed down, worked out again for nothing else
// (customspass.go).
func (t *Transitions) Recustomed() int { return t.recustomed }

// Shows reports whether the last Compute may have changed what is drawn: not where the pointer
// came over elements, or left them, and no style is another for it.
func (t *Transitions) Shows() bool { return t.shows }

// Visited counts the nodes Compute has looked at so far, restyled or not.
func (t *Transitions) Visited() int { return t.visited }

// Cached is how many of them its cache answered (decision 0285).
func (t *Transitions) Cached() int { return t.cache.hits }

// touch is a change of what t holds that a computed value may read: the
// cascades set up for elements are set up again.
func (t *Transitions) touch() { t.changes++ }

// Changes counts those changes: while it and dom.Changes stand still, so do the styles.
func (t *Transitions) Changes() uint64 { return t.changes }

// Step advances every transition and animation by dt seconds and writes
// their painted values into Shown. One that moves what Style holds flags
// its element DirtyStyle for the next Compute. It reports whether any
// still runs.
func (t *Transitions) Step(dt float32) bool {
	t.touch()
	t.moveClocks(dt)
	running := false
	for n, a := range t.anims {
		if !t.live(n) {
			t.cancel(n, a.list)
			delete(t.anims, n)
			continue
		}
		t.update(n, a)
		running = running || slices.ContainsFunc(a.list, (*animation).running)
	}
	for n, a := range t.nodes {
		if !t.attached(n) {
			t.cancelAll(n, a)
			delete(t.nodes, n)
			continue
		}
		for i, r := range a.runs {
			t.advanced(n, longhands[i].name, r)
			switch {
			case longhands[i].prop.anim.kind != painted:
				restyle(n)
			case r.over():
				delete(a.runs, i)
				if a.held {
					restyle(n)
				}
			}
		}
		if len(a.customs) > 0 {
			restyle(n)
		}
	}
	t.refresh()
	for _, a := range t.nodes {
		running = running || len(a.runs) > 0 || len(a.customs) > 0
	}
	return running
}

// moveClocks moves all animations and transitions on by dt seconds before any element is worked
// out: one may read the colour that another shows (colourShown), and they come in no order.
func (t *Transitions) moveClocks(dt float32) {
	for _, a := range t.anims {
		for _, an := range a.list {
			if !an.Paused && !an.taken && !an.atEnd {
				an.elapsed += dt
			}
		}
	}
	for _, a := range t.nodes {
		for _, r := range a.runs {
			r.elapsed += dt
		}
		for _, r := range a.customs {
			r.elapsed += dt
		}
	}
}

// Running reports whether n shows a transition.
func (t *Transitions) Running(n *dom.Node) bool { return t.nodes[n] != nil }

// Active reports whether a transition or an animation runs, which Step
// moves on in the frames to come: what a frame that started one must
// tell the loop.
func (t *Transitions) Active() bool {
	for _, a := range t.anims {
		if slices.ContainsFunc(a.list, (*animation).running) {
			return true
		}
	}
	for _, a := range t.nodes {
		if len(a.runs) > 0 || len(a.customs) > 0 {
			return true
		}
	}

	return false
}

// Moving are the nodes whose transitions or animations move what they
// show (Shown) rather than their Style: what a paint alone draws again.
func (t *Transitions) Moving() iter.Seq[*dom.Node] { return maps.Keys(t.nodes) }

// endReturned ends what moves on the elements put in again after they were taken out, and on
// those they hold, which are then styled as new: an animation of theirs starts anew.
func (t *Transitions) endReturned() {
	if t.returns == dom.Returns() {
		return
	}
	t.returns = dom.Returns()

	var moving []*dom.Node
	for n := range t.nodes {
		moving = append(moving, n)
	}
	for n := range t.anims {
		moving = append(moving, n)
	}
	for _, n := range moving {
		if returned(n) {
			t.hid(n)
			dom.Data(n).Style = nil
			restyle(n)
		}
	}
}

// returned reports whether n, or an element that holds it, was put in again since it was
// styled.
func returned(n *dom.Node) bool {
	for ; n != nil; n = dom.ParentOf(n) {
		if dom.Data(n).Returned() {
			return true
		}
	}

	return false
}

func (t *Transitions) attached(n *dom.Node) bool { return isUnder(t.root, n) }

func (t *Transitions) inPage(n *dom.Node) bool { return isInPage(t.root, n) }

// isInPage reports whether n stands under root, or in the page of a Document.
func isInPage(root, n *dom.Node) bool {
	for n != root && dom.ParentOf(n) != nil {
		n = dom.ParentOf(n)
	}

	return n == root || dom.Data(n).Root()
}

// isUnder reports whether n is root, or stands under it.
func isUnder(root, n *dom.Node) bool {
	for ; n != nil; n = dom.ParentOf(n) {
		if n == root {
			return true
		}
	}

	return false
}

// restyled watches n's animation list, and shows next while nothing runs
// on n.
func (t *Transitions) restyled(n *dom.Node, old, next *computed.Computed) {
	if t.watcher != nil {
		t.watcher(n)
	}
	t.watch(n, next)
	if old == nil || t.nodes[n] == nil {
		setShown(n, next)
	}
}

// starting is the style n, which showed no box, starts from: its
// starting style. It transitions nothing without one, nor from one that
// shows no box either.
func (t *Transitions) starting(n *dom.Node, next *computed.Computed) (*computed.Computed, bool) {
	if !t.starts || next.Display == computed.DisplayNone || !anyTransition(next.Transitions) {
		return nil, false
	}
	start := t.probeIn(n, nil, t.startOff)
	if start.Display == computed.DisplayNone {
		return nil, false
	}
	return start, true
}

// transition starts, retargets or cancels n's transitions as its style
// goes to next, worked out with its animations and without its
// transitions, and returns what those running on Style set on it now. What an
// animation moves meanwhile is as that has it, as in Chrome: a transition of it
// neither starts nor shows.
func (t *Transitions) transition(n *dom.Node, next *computed.Computed) []override {
	old := dom.Data(n).Style
	if t.back {
		old = nil
	}
	a := t.nodes[n]
	if t.vanishes(n, a, next) {
		return nil
	}
	if old == nil || old.Display == computed.DisplayNone {
		t.cancelAll(n, a)
		delete(t.nodes, n)
		a = nil
		starting, ok := t.starting(n, next)
		if !ok {
			return nil
		}
		old = starting
	}
	if a == nil && !anyTransition(next.Transitions) {
		return nil
	}
	shown := old
	if a != nil && a.built {
		shown = a.shown
	}
	a = t.longhandTransitions(n, a, shown, next)
	a = t.customTransitions(n, a, old, next)
	if a == nil {
		return nil
	}
	var over []override
	for _, i := range moving {
		r := a.runs[i]
		if r == nil || longhands[i].prop.anim.kind == painted {
			continue
		}
		if !t.animated(n, i) {
			over = append(over, r.override(i))
		}
		if r.over() {
			t.advanced(n, longhands[i].name, r)
			delete(a.runs, i)
		}
	}
	colour := func() color.Color { return t.colourShown(n, next, a.runs[colorIndex]) }
	for name, r := range a.customs {
		if !t.animatedCustom(n, name) {
			over = append(over, r.customOverride(t, name, colour))
		}
		if r.over() {
			delete(a.customs, name)
		}
	}
	if next.Display == computed.DisplayNone && a.runs[displayIndex] == nil {
		// Its transition of display kept the box, and is over.
		t.cancelAll(n, a)
		delete(t.nodes, n)

		return nil
	}
	if a.ending = len(over) > 0; a.ending {
		computed.Set(&a.after, next)
	}

	return a.holding(over, next)
}

// longhandTransitions starts, retargets or cancels the transitions of n's longhands as they go
// from shown to next. It returns a, made when a transition starts.
func (t *Transitions) longhandTransitions(n *dom.Node, a *nodeAnim, shown, next *computed.Computed) *nodeAnim {
	var to *computed.Computed
	for _, i := range moving {
		var r *run
		if a != nil {
			r = a.runs[i]
		}
		sameAs := func(s *computed.Computed) bool { return t.same(i, s, next) }
		if t.leaves(n, moved{index: i}, r, next, sameAs) {
			continue
		}
		nr, keep := t.retarget(i, r, shown, next, &to)
		if !keep {
			a = t.replace(n, a, i, r, nr)
		}
	}

	return a
}

// replace puts nr in r's place as the transition of the longhand at
// place i of longhands, r canceled and nr told of; nil nr stops it. It
// returns a, made when nr is n's first.
func (t *Transitions) replace(n *dom.Node, a *nodeAnim, i int, r, nr *run) *nodeAnim {
	name := longhands[i].name
	t.canceled(n, name, r)
	if nr == nil {
		delete(a.runs, i)
		return a
	}
	if a == nil {
		a = &nodeAnim{runs: map[int]*run{}}
		t.nodes[n] = a
	}
	nr.pass = t.pass
	a.runs[i] = nr
	t.tell(n, name, nr, TransitionRun)

	return a
}

// vanishes reports n made display: none by next, its transitions then
// canceled, unless display itself moves under allow-discrete, which
// keeps the box to the end. An animation of display leaves it no transition.
func (t *Transitions) vanishes(n *dom.Node, a *nodeAnim, next *computed.Computed) bool {
	if next.Display != computed.DisplayNone {
		return false
	}
	tr, ok := transitionFor(next.Transitions, "display", properties.FlowOf(next))
	if ok && tr.Discrete && !t.animated(n, displayIndex) {
		return false
	}
	t.cancelAll(n, a)
	delete(t.nodes, n)

	return true
}

// customTransitions starts, retargets or cancels the transitions of
// the custom properties next's transition list names, as their values
// go from old's, or from where a running one shows them, to next's: a
// registered property of a type that moves interpolates, any other
// flips halfway, under allow-discrete only. One that runs goes on under
// all too, which starts none here. It returns a, made when a
// transition starts.
func (t *Transitions) customTransitions(n *dom.Node, a *nodeAnim, old, next *computed.Computed) *nodeAnim {
	for _, name := range a.customsNamed(next) {
		var r *run
		if a != nil {
			r = a.customs[name]
		}
		tr, ok := transitionFor(next.Transitions, name, properties.Flow{})
		toCustom, toOK := next.Customs.Get(name)
		to, toTainted := toCustom.Value, toCustom.Tainted
		sameAs := func(s *computed.Computed) bool { return sameVar(s, name, to, toOK, toTainted) }
		switch {
		case t.leaves(n, moved{index: -1, custom: name}, r, next, sameAs):
			continue
		case r != nil && sameVar(r.to, name, to, toOK, toTainted):
			continue
		case r == nil && sameVar(old, name, to, toOK, toTainted):
			continue
		}
		fromCustom, fromOK := old.Customs.Get(name)
		from, fromTainted := fromCustom.Value, fromCustom.Tainted
		if r != nil {
			o := r.customOverride(t, name, nil)
			from, fromOK, fromTainted = o.value, !o.unset, o.tainted
		}
		moves := false
		if fromOK && toOK {
			start, end := computed.CustomEnd{Value: from, On: old}, computed.CustomEnd{Value: to, On: next}
			_, moves = t.customMotion(name)(start, end, 0.5)
		}
		if !ok || !moves && !tr.Discrete {
			if a != nil {
				delete(a.customs, name)
			}
			continue
		}
		start := old.Clone()
		start.Customs = computed.NewCustoms(map[string]any{}, nil)
		if fromOK {
			start.Customs = computed.NewCustoms(map[string]any{name: from}, taintedName(name, fromTainted))
		}
		end := next.Clone()
		nr := &run{
			from:   start,
			to:     end,
			factor: 1,
			delay:  tr.Delay,
			length: tr.Duration,
			easing: tr.Easing.Func(),
			pass:   t.pass,
		}
		if a == nil {
			a = &nodeAnim{runs: map[int]*run{}}
			t.nodes[n] = a
		}
		if a.customs == nil {
			a.customs = map[string]*run{}
		}
		a.customs[name] = nr
	}
	return a
}

// customsNamed are the custom properties next's transition list names, and those a runs that it
// names by all; a's others end.
func (a *nodeAnim) customsNamed(next *computed.Computed) []string {
	var names []string
	for _, tr := range next.Transitions {
		if strings.HasPrefix(tr.Property, "--") && !slices.Contains(names, tr.Property) {
			names = append(names, tr.Property)
		}
	}
	if a != nil {
		for name := range a.customs {
			if slices.Contains(names, name) {
				continue
			}
			if _, named := transitionNamed(next.Transitions, name, properties.Flow{}); named {
				names = append(names, name)
			} else {
				delete(a.customs, name)
			}
		}
	}

	return names
}

// sameVar reports whether s's custom property name is v, or unset as v,
// and tainted as v is.
func sameVar(s *computed.Computed, name string, v any, ok, tainted bool) bool {
	w, has := s.Customs.Get(name)
	return has == ok && computed.SameCustom(w.Value, v) && w.Tainted == tainted
}

// customOverride is what r, a transition of the custom property name on an element that shows
// colour, nil for that of the two styles,
// sets on Style now: its start while it waits out its delay.
func (r *run) customOverride(t *Transitions, name string, colour func() color.Color) override {
	e := float32(0)
	if r.elapsed >= r.delay {
		e = r.easing(r.progress())
	}
	from, to := customOf(name, r.from).showing(colour), customOf(name, r.to).showing(colour)
	given, _ := t.customOverride(name, from, to, e)

	return given
}

// after is the style n's transitions on Style run to, nil while none
// runs.
func (t *Transitions) after(n *dom.Node) *computed.Computed {
	if a := t.nodes[n]; a != nil && a.ending {
		return a.after
	}
	return nil
}

// retarget is the transition of the longhand at place i of longhands as
// the style goes to next from shown, r running on it: keep when r runs
// on, or none starts or stops; else the one that starts, nil when r stops,
// as it does once the list names its longhand no more, whatever its time, and
// once the style goes back to what still shows.
// to is next's copy the transitions that start end at, made by the first.
func (t *Transitions) retarget(i int, r *run, shown, next *computed.Computed, to **computed.Computed) (*run, bool) {
	l := &longhands[i]
	an := &l.prop.anim
	tr, named := transitionNamed(next.Transitions, l.name, properties.FlowOf(next))
	ok := named && tr.Duration+tr.Delay > 0
	switch {
	case r == nil && (!ok || an.kind == discrete && !tr.Discrete):
		return nil, true
	case r != nil && !named:
		return nil, false
	case r != nil && t.same(i, r.to, next):
		return r, true
	case !ok:
		return nil, false
	case r == nil && t.same(i, shown, next):
		return nil, true
	}
	from := shown
	if r != nil {
		from = r.now(i, shown)
		if t.same(i, from, next) {
			return nil, false
		}
	}
	if !tr.Discrete && !t.interpolates(i, from, next) {
		return nil, r == nil
	}
	if *to == nil {
		*to = next.Clone()
	}
	if r == nil {
		// what is shown now is written anew each frame
		from = shown.Clone()
	}
	nr := &run{from: from, to: *to, reverseStart: from, factor: 1,
		delay: tr.Delay, length: tr.Duration, easing: tr.Easing.Func()}
	if r != nil && t.same(i, r.reverseStart, next) {
		nr.reverseStart = r.to
		nr.factor = clamp01f(r.easing(r.progress())*r.factor + 1 - r.factor)
		nr.length *= nr.factor
		if nr.delay < 0 {
			nr.delay *= nr.factor
		}
	}
	if nr.delay+nr.length <= 0 {
		return nil, r == nil
	}
	return nr, false
}

// same reports whether a and b hold the same value of the longhand at
// place i of longhands.
func (t *Transitions) same(i int, a, b *computed.Computed) bool {
	p := &longhands[i].prop
	if p.anim.equal != nil {
		return p.anim.equal(a, b)
	}
	computed.Set(&t.scratch, b)
	p.inherit(t.scratch, a)
	return t.scratch.Equal(b)
}

// interpolates reports whether the longhand at place i of longhands moves
// between a's value and b's, where it would otherwise flip.
func (t *Transitions) interpolates(i int, a, b *computed.Computed) bool {
	an := &longhands[i].prop.anim
	t.scratch = computed.Ensure(t.scratch)
	return an.kind != discrete && an.lerp != nil && an.lerp(t.scratch, a, b, 0.5)
}

// anyTransition reports whether list runs a transition on some property.
func anyTransition(list []computed.Transition) bool {
	return slices.ContainsFunc(list, func(t computed.Transition) bool { return t.Duration+t.Delay > 0 })
}

// refresh rebuilds every animated element's Shown, then carries down what
// moves to the descendants that inherit it: the colour first, which other
// values are given as.
func (t *Transitions) refresh() {
	for _, a := range t.nodes {
		a.touched, a.carried, a.tinted = false, 0, false
	}
	for n, a := range t.anims {
		if a.shows() && t.nodes[n] == nil {
			t.nodes[n] = &nodeAnim{runs: map[int]*run{}}
		}
	}
	for n, a := range t.nodes {
		if t.own(n, a) {
			t.build(n, a)
		}
	}
	for n, a := range t.nodes {
		if t.ownColor(n, a) {
			t.carry(n, a.shown.Color)
		}
	}
	for n, a := range t.nodes {
		if t.own(n, a) {
			t.carryPaints(n, t.paintsMoving(n, a))
		}
	}
	for n, a := range t.nodes {
		if a.touched && a.shown.TextDecoration.Line != 0 {
			t.carryDecorations(n, a.shown)
		}
	}
	for n, a := range t.nodes {
		if !a.touched && !t.own(n, a) {
			delete(t.nodes, n)
			setShown(n, dom.Data(n).Style)
		}
	}
	t.drawShapes()
}

// shows reports whether a has something on Shown, which Style does not have.
func (a *nodeAnims) shows() bool { return a != nil && (len(a.paints) > 0 || a.stacks) }

// own reports whether n shows a transition or an animation of its own.
func (t *Transitions) own(n *dom.Node, a *nodeAnim) bool {
	return len(a.runs) > 0 || len(a.customs) > 0 || t.anims[n].shows()
}

// ownColor reports whether n shows a colour transition or animation of
// its own.
func (t *Transitions) ownColor(n *dom.Node, a *nodeAnim) bool {
	_, ok := a.runs[colorIndex]
	return ok || t.animated(n, colorIndex)
}

// build shows n's style with its animations' painted values over it,
// then its transitions' over those, as CSS's cascade has them: its colour
// first, its own or the one that moves above it, which the others given as
// currentColor follow.
func (t *Transitions) build(n *dom.Node, a *nodeAnim) {
	computed.Set(&a.shown, dom.Data(n).Style)
	var paints []paintValue
	if an := t.anims[n]; an != nil {
		paints = an.paints
		a.shown.Stacks = an.stacks
	}
	if a.carried != 0 {
		above := dom.Data(dom.DrawnIn(n)).Shown
		a.showCarried(above)
		paints = slices.Clone(paints)
		for i, p := range paints {
			paints[i] = p.under(above, a.carried)
		}
	}
	var current *color.Color
	if t.showColor(n, a, paints) && len(paints) > 0 {
		moving := a.shown.Color
		current = &moving
	}
	t.mixAgain(n, a)
	for _, p := range paints {
		if p.index != colorIndex {
			p.from = t.endIn(n, p.index, p.from, p.ofFrom, current)
			p.to = t.endIn(n, p.index, p.to, p.ofTo, current)
			p.on(a.shown, current)
		}
	}
	for _, p := range paints {
		if p.index != colorIndex {
			longhands[p.index].prop.held(a.shown)
		}
	}
	for i, r := range a.runs {
		if i != colorIndex && longhands[i].prop.anim.kind == painted && !t.animated(n, i) {
			r.on(a.shown, i)
		}
	}
	ownDecorationColour(a.shown)
	a.touched, a.built = true, true
	setShown(n, a.shown)
}

// carryDecorations has the elements in n draw its lines, those of shown, the style it
// shows, in the colour they have now, whatever colour their own text is. One is compared
// as this refresh has it: what it showed the frame before may be right and still let go.
func (t *Transitions) carryDecorations(n *dom.Node, shown *computed.Computed) {
	for k := range dom.Drawn(n) {
		now := dom.Data(k).Style
		if k.IsText() || now == nil {
			continue
		}
		a := t.nodes[k]
		if a != nil && a.touched {
			now = a.shown
		}
		if !drawsOtherwise(shown, now) {
			continue
		}

		if a == nil {
			a = &nodeAnim{runs: map[int]*run{}}
			t.nodes[k] = a
		}
		if !a.touched {
			t.build(k, a)
		}
		decorationColoursOf(shown, a.shown)
		t.carryDecorations(k, a.shown)
	}
}

// showColor has a show the colour that moves, among paints and its transitions or above
// n, and in it what n's style has as currentColor. It reports whether one moves.
func (t *Transitions) showColor(n *dom.Node, a *nodeAnim, paints []paintValue) bool {
	switch {
	case t.ownColor(n, a):
		for _, p := range paints {
			if p.index == colorIndex {
				p.on(a.shown, nil)
			}
		}
		longhands[colorIndex].prop.held(a.shown)
		if r, ok := a.runs[colorIndex]; ok && !t.animated(n, colorIndex) {
			r.on(a.shown, colorIndex)
		}
	case a.tinted:
		a.shown.Color = a.tint
	default:
		return false
	}
	followCurrent(a.shown, a.shown.Color)

	return true
}

// carry shows c as the colour of n's children that inherit it, and of
// theirs, its ::marker's among them.
func (t *Transitions) carry(n *dom.Node, c color.Color) {
	for k := range dom.Drawn(n) {
		t.carryTo(k, c)
	}
	if g := dom.Data(n).MarkerNode(); g != nil {
		t.carryTo(g, c)
	}
}

// carryTo is carry for k, drawn in the element that shows c.
func (t *Transitions) carryTo(k *dom.Node, c color.Color) {
	if k.IsText() {
		return
	}
	s := dom.Data(k).Style
	if s == nil || !s.ColorInherited && s.MixesCurrent&mixesColour == 0 {
		return
	}
	if !s.ColorInherited {
		c = t.mixedIn(k, nil, nil).Color
	}
	a := t.nodes[k]
	if a == nil {
		a = &nodeAnim{runs: map[int]*run{}}
		t.nodes[k] = a
	}
	if t.ownColor(k, a) {
		return
	}
	a.tint, a.tinted = c, true
	t.build(k, a)
	t.carry(k, c)
}

// setShown points n and its text nodes at s, but for one n hides, which has no style.
func setShown(n *dom.Node, s *computed.Computed) {
	dom.Data(n).Shown = s
	for k := range dom.ChildrenOf(n) {
		if k.IsText() && dom.Data(k).Style != nil {
			dom.Data(k).Shown = s
		}
	}
}

// over reports whether r has run its course. One on Style ends at the
// restyle after, which sets its last value: the value the next change
// starts from.
func (r *run) over() bool { return r.elapsed >= r.delay+r.length }

func (r *run) progress() float32 {
	if r.length <= 0 {
		if r.elapsed >= r.delay {
			return 1
		}
		return 0
	}
	return clamp01f((r.elapsed - r.delay) / r.length)
}

// on writes the value r gives the longhand i now into dst: its start
// while it waits out its delay.
func (r *run) on(dst *computed.Computed, i int) {
	p := &longhands[i].prop
	if r.elapsed < r.delay {
		p.inherit(dst, r.from)
		return
	}
	p.blend(dst, r.from, r.to, r.easing(r.progress()))
	p.held(dst)
}

// now is under with the value r gives the longhand i now.
func (r *run) now(i int, under *computed.Computed) *computed.Computed {
	s := under.Clone()
	r.on(s, i)
	return s
}

// override is what r sets on Style now.
func (r *run) override(i int) override {
	if r.elapsed < r.delay {
		return override{index: i, src: r.from}
	}
	return override{index: i, src: r.from, to: r.to, t: r.easing(r.progress())}
}

func clamp01f(v float32) float32 { return min(max(v, 0), 1) }

// transitionFor finds the transition the list gives property name
// (transitionNamed), false for one that takes no time too.
func transitionFor(list []computed.Transition, name string, f properties.Flow) (computed.Transition, bool) {
	tr, named := transitionNamed(list, name, f)

	return tr, named && tr.Duration+tr.Delay > 0
}

// transitionNamed finds the last entry of the list naming the property
// name, a shorthand of it or all, a logical name the physical one it
// stands for, on the right under rtl.
func transitionNamed(list []computed.Transition, name string, f properties.Flow) (computed.Transition, bool) {
	for _, tr := range slices.Backward(list) {
		p := properties.Physical(tr.Property, f)
		if p == name || p == computed.WordAll || slices.Contains(properties.Shorthands[p], name) {
			return tr, true
		}
	}
	return computed.Transition{}, false
}

//nolint:gochecknoglobals // derived from the longhands
var (
	// colorIndex is color's place in longhands.
	colorIndex = properties.Index["color"]
	// displayIndex is display's.
	displayIndex = properties.Index[computed.PropDisplay]
	// moving are the places in longhands of those that transition, in
	// their order: the discrete ones under allow-discrete.
	moving = func() []int {
		var out []int
		for i, l := range longhands {
			if l.prop.anim.moves() || l.prop.anim.kind == discrete {
				out = append(out, i)
			}
		}
		return out
	}()
)

// identity is the neutral function of op's kind.
func identity(op computed.TransformOp) computed.TransformOp {
	switch op.Kind {
	case computed.Translate:
		return computed.TransformOp{Kind: computed.Translate, X: computed.Px(0), Y: computed.Px(0)}
	case computed.ScaleOp:
		return computed.TransformOp{Kind: computed.ScaleOp, A: [6]float32{1, 1}}
	case computed.Matrix:
		return computed.TransformOp{Kind: computed.Matrix, A: [6]float32{1, 0, 0, 1, 0, 0}}
	case computed.Rotate:
		return computed.TransformOp{Kind: computed.Rotate, Axis: op.Axis}
	case computed.Matrix3D:
		return computed.TransformOp{Kind: computed.Matrix3D, M: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}}
	case computed.Skew, computed.Perspective:
		// zero angles and no perspective, as below
	}
	return computed.TransformOp{Kind: op.Kind}
}

// lerpTransform interpolates as CSS Transforms 2 says and Chrome does:
// the shorter list (none being one of no functions) takes the identities
// of the longer one's last functions, the functions both lists start with
// alike interpolate one by one, and what follows the first that differ as
// decomposed matrices. Where a matrix can't be made (a percentage
// translation), the lists switch at the end.
func lerpTransform(a, b []computed.TransformOp, t float32) []computed.TransformOp {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	pa, pb := padded(a, b), padded(b, a)
	same := 0
	for same < len(pa) && pa[same].Kind == pb[same].Kind {
		same++
	}
	out := make([]computed.TransformOp, same, same+1)
	for i := range same {
		out[i] = lerpOp(pa[i], pb[i], t)
	}
	if same == len(pa) {
		return out
	}
	if !flatLists(pa[same:], pb[same:]) {
		return append(out, lerpLists3D(pa, pb, same, t)...)
	}
	ma, okA := toMatrix(pa[same:])
	mb, okB := toMatrix(pb[same:])
	if !okA || !okB {
		if t < 1 {
			return pa
		}
		return pb
	}
	m := recompose(decompose(ma).lerp(decompose(mb), t))
	return append(out, computed.TransformOp{Kind: computed.Matrix, A: m})
}

// padded is a with the identities of other's functions past its end.
func padded(a, other []computed.TransformOp) []computed.TransformOp {
	if len(a) >= len(other) {
		return a
	}
	return append(slices.Clone(a), identities(other[len(a):])...)
}

func identities(ops []computed.TransformOp) []computed.TransformOp {
	out := make([]computed.TransformOp, len(ops))
	for i, op := range ops {
		out[i] = identity(op)
	}
	return out
}

func sameKinds(a, b []computed.TransformOp) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Kind != b[i].Kind {
			return false
		}
	}
	return true
}

func lerpOp(a, b computed.TransformOp, t float32) computed.TransformOp {
	switch a.Kind {
	case computed.Translate:
		x, _ := lerpLength(a.X, b.X, t, false)
		y, _ := lerpLength(a.Y, b.Y, t, false)
		depth := lerpf(a.Depth, b.Depth, t)
		return computed.TransformOp{Kind: computed.Translate, X: x, Y: y, Depth: depth}
	case computed.Matrix:
		return computed.TransformOp{Kind: computed.Matrix, A: recompose(decompose(a.A).lerp(decompose(b.A), t))}
	case computed.Rotate:
		return lerpTurn(a, b, t)
	case computed.Perspective:
		return lerpPerspective(a, b, t)
	case computed.Matrix3D:
		return lerpMatrix3D(a, b, t)
	case computed.ScaleOp, computed.Skew:
		// argument by argument, as below
	}
	out := computed.TransformOp{Kind: a.Kind, Depth: lerpf(a.Depth, b.Depth, t)}
	for i := range out.A {
		out.A[i] = lerpf(a.A[i], b.A[i], t)
	}
	return out
}

// toMatrix multiplies a list into one matrix(a, b, c, d, e, f), false
// when a translation has a percentage.
func toMatrix(ops []computed.TransformOp) ([6]float32, bool) {
	m, ok := computed.ListMatrix(ops)
	if !ok {
		return [6]float32{}, false
	}
	entries := [6]float32{
		float32(m[0]), float32(m[1]),
		float32(m[4]), float32(m[5]),
		float32(m[12]), float32(m[13]),
	}
	return entries, true
}

// decomposed is a 2D matrix as Chrome decomposes it: translate · rotate
// (angle) · skewX (k, as a tangent) · scale(sx, sy).
type decomposed struct {
	tx, ty, angle, sx, sy, k float64
}

func decompose(m [6]float32) decomposed {
	a, b, c, d := float64(m[0]), float64(m[1]), float64(m[2]), float64(m[3])
	sx := math.Hypot(a, b)
	angle := math.Atan2(b, a)
	cs, sn := math.Cos(angle), math.Sin(angle)
	shear, sy := cs*c+sn*d, -sn*c+cs*d
	k := 0.0
	if sy != 0 {
		k = shear / sy
	}
	return decomposed{tx: float64(m[4]), ty: float64(m[5]), angle: angle, sx: sx, sy: sy, k: k}
}

func (x decomposed) lerp(y decomposed, t float32) decomposed {
	if d := y.angle - x.angle; d > math.Pi {
		x.angle += 2 * math.Pi
	} else if d < -math.Pi {
		y.angle += 2 * math.Pi
	}
	f := func(a, b float64) float64 { return a + (b-a)*float64(t) }
	return decomposed{f(x.tx, y.tx), f(x.ty, y.ty), f(x.angle, y.angle), f(x.sx, y.sx), f(x.sy, y.sy), f(x.k, y.k)}
}

func recompose(x decomposed) [6]float32 {
	cs, sn := math.Cos(x.angle), math.Sin(x.angle)
	shear := x.k * x.sy
	return [6]float32{
		float32(cs * x.sx), float32(sn * x.sx),
		float32(cs*shear - sn*x.sy), float32(sn*shear + cs*x.sy),
		float32(x.tx), float32(x.ty),
	}
}

// MovesOnlyBy reports whether what n shows moves by the longhand called
// name alone: every transition it runs is of that longhand, none of a
// custom property or followed from an ancestor, and no animation runs
// on it. A paint keeps such an element's drawing and places it when the
// longhand is its transform (decision 0286).
func (t *Transitions) MovesOnlyBy(n *dom.Node, name string) bool {
	a := t.nodes[n]
	if a == nil || a.tinted || a.carried != 0 || len(a.customs) > 0 || len(a.runs) == 0 {
		return false
	}
	if anims := t.anims[n]; anims != nil && (len(anims.list) > 0 || len(anims.scripted) > 0) {
		return false
	}
	i, known := properties.Index[name]
	if !known {
		return false
	}
	for j := range a.runs {
		if j != i {
			return false
		}
	}

	return true
}

// Tell has f called with each element Compute works the style of out, as
// it does: what a frame's changes touched, for the paint to draw again
// only the chunks that hold them (decision 0286).
func (t *Transitions) Tell(f func(n *dom.Node)) { t.watcher = f }

// taintedName is the taint of one custom property, name, tainted or not.
func taintedName(name string, tainted bool) map[string]bool {
	if !tainted {
		return nil
	}

	return map[string]bool{name: true}
}
