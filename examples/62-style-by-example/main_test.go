package main

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

type shown struct {
	t     *testing.T
	w     *world.World
	doc   *ui.Document
	input *input.State
}

func show(t *testing.T, name string, width int, dark bool) shown {
	t.Helper()

	win := platform.NewWindow(platform.Size(width, 300))
	doc := page(looks()[name], dark)
	win.Add(doc)

	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	return shown{t: t, w: w, doc: doc, input: win.Input()}
}

func (s shown) all(class string) []*ui.Node {
	var found []*ui.Node
	s.doc.Body().Walk(func(n *ui.Node) bool {
		if !n.IsText() && n.HasClass(class) {
			found = append(found, n)
		}

		return true
	})

	return found
}

func (s shown) one(class string) *ui.Node {
	s.t.Helper()

	found := s.all(class)
	if len(found) != 1 {
		s.t.Fatalf("%d nodes of class %s, want 1", len(found), class)
	}

	return found[0]
}

func (s shown) box(n *ui.Node) geom.Rect {
	box, _ := s.doc.BoxOf(n)

	return box
}

func (s shown) computed(n *ui.Node, property string) string {
	s.t.Helper()

	value, ok := css.ComputedValue(s.doc, n, property)
	if !ok {
		s.t.Fatalf("no property %s", property)
	}

	return value
}

func (s shown) expect(n *ui.Node, property, want string) {
	s.t.Helper()

	if got := s.computed(n, property); got != want {
		s.t.Errorf("%s is %q, want %q", property, got, want)
	}
}

func (s shown) hover(at geom.Vec2) {
	s.input.SetMouse(at)
	s.w.RunFrames(3)
}

func (s shown) frames(n int) { s.w.RunFrames(n) }

func near(got, want float32) bool {
	return got > want-1.5 && got < want+1.5
}

func TestEveryLookIsThereAndNamed(t *testing.T) {
	if got := len(names()); got != 20 {
		t.Fatalf("%d looks, want 20", got)
	}
	for _, name := range names() {
		s := show(t, name, 480, false)
		if len(s.doc.Body().Children()) == 0 {
			t.Errorf("look %s shows nothing", name)
		}
	}
}

func TestAColumnCentresItsThingsAcrossTheWindow(t *testing.T) {
	s := show(t, "column", 480, false)

	for _, thing := range s.one("stack").Children() {
		if middle := s.box(thing).Center().X; !near(middle, 240) {
			t.Errorf("%s is centred at %v, want 240", thing.TagName(), middle)
		}
	}
}

func TestACardIsRaisedByItsShadowAndKeepsItsWidth(t *testing.T) {
	s := show(t, "card", 480, false)
	raised := s.one("card")

	if width := s.box(raised).W; !near(width, 260-40) {
		t.Errorf("the card holds %v across, want 220: its 260 less the padding", width)
	}
	if got := s.computed(raised, "box-shadow"); got == "none" {
		t.Error("the card has no shadow")
	}
}

func TestAButtonChangesColourUnderThePointerAndRingsWithTheKeyboard(t *testing.T) {
	s := show(t, "button", 480, false)
	hovered, focused := s.doc.ByID("hover"), s.doc.ByID("focus")

	s.expect(hovered, "background-color", "#3b6ea5")
	s.hover(s.box(hovered).Center())
	s.expect(hovered, "background-color", "#4f86c2")
	s.expect(focused, "background-color", "#3b6ea5")

	s.expect(hovered, "outline-style", "none")
	s.expect(focused, "outline-style", "solid")
}

func TestAGridHasAsManyColumnsAsFitAndReflows(t *testing.T) {
	columns := func(width int) int {
		s := show(t, "grid", width, false)
		seen := map[float32]bool{}
		for _, tile := range s.all("tile") {
			seen[s.box(tile).X] = true
		}

		return len(seen)
	}

	if got := columns(480); got != 4 {
		t.Errorf("%d columns at 480, want 4", got)
	}
	if got := columns(260); got != 2 {
		t.Errorf("%d columns at 260, want 2", got)
	}
}

func TestALongLineEndsOnAnEllipsisInOneLine(t *testing.T) {
	s := show(t, "truncate", 480, false)
	row := s.one("row")

	s.expect(row, "text-overflow", "ellipsis")
	if height := s.box(row).H; height > 60 {
		t.Errorf("the row is %v high: it wrapped", height)
	}
	if width := s.box(row).W; !near(width, 220-24) {
		t.Errorf("the row holds %v across, want 196: its 220 less the padding", width)
	}
}

func TestAStickyHeaderStaysWhileTheListScrolls(t *testing.T) {
	s := show(t, "sticky", 480, false)
	header := s.doc.ByID("header")
	list := s.doc.ByID("list")

	before := s.box(header).Y
	last := s.box(list.Children()[len(list.Children())-1]).Y

	s.input.SetMouse(s.box(list).Center())
	s.frames(2)
	s.input.AddWheel(geom.V2(0, 6))
	s.frames(30)

	if after := s.box(header).Y; !near(after, before) {
		t.Errorf("the header moved from %v to %v", before, after)
	}
	if after := s.box(list.Children()[len(list.Children())-1]).Y; after >= last {
		t.Errorf("the list did not scroll: its last row is at %v, was %v", after, last)
	}
}

func TestADarkSystemTakesTheDarkColours(t *testing.T) {
	light := show(t, "dark", 480, false)
	night := show(t, "dark", 480, true)

	light.expect(light.doc.Body(), "background-color", "#f4efe6")
	night.expect(night.doc.Body(), "background-color", "#1b2230")
}

func TestABarMovesToItsWidthWhenTheyHoverIt(t *testing.T) {
	s := show(t, "transition", 480, false)
	bar := s.doc.ByID("bar")

	if width := s.box(bar).W; !near(width, 120) {
		t.Fatalf("the bar is %v wide, want 120", width)
	}
	s.hover(s.box(bar).Center())
	if width := s.box(bar).W; width <= 120 || width >= 320 {
		t.Errorf("the bar is %v wide a few frames after: it should be on its way", width)
	}
	s.frames(60)
	if width := s.box(bar).W; !near(width, 320) {
		t.Errorf("the bar ends %v wide, want 320", width)
	}
}

func TestAGlassPanelBlursWhatIsBehindIt(t *testing.T) {
	s := show(t, "blur", 480, false)

	s.expect(s.doc.ByID("glass"), "backdrop-filter", "blur(12px)")
}

func TestAnAvatarIsCutToACircle(t *testing.T) {
	s := show(t, "clip", 480, false)

	s.expect(s.doc.ByID("avatar"), "clip-path", "circle(70px at 80px 80px)")
}

func TestABadgeIsAsWideAsItsWord(t *testing.T) {
	s := show(t, "badge", 480, false)

	for _, pill := range s.all("pill") {
		if width := s.box(pill).W; width > 120 {
			t.Errorf("a pill is %v wide: it filled its line", width)
		}
	}
}

func TestTagsRunOnToTheNextLineWhenTheWindowIsNarrower(t *testing.T) {
	lines := func(width int) int {
		s := show(t, "wrap", width, false)
		seen := map[float32]bool{}
		for _, tag := range s.all("tag") {
			seen[s.box(tag).Y] = true
		}

		return len(seen)
	}

	wide, narrow := lines(480), lines(240)
	if wide >= narrow || wide < 2 {
		t.Errorf("%d lines at 480 and %d at 240", wide, narrow)
	}
}

func TestASidebarKeepsItsWidthAndTheRestTakesTheRest(t *testing.T) {
	s := show(t, "sidebar", 480, false)
	side, main := s.box(s.doc.ByID("side")), s.box(s.doc.ByID("main"))

	if !near(side.W, 140-32) || !near(main.X, 140+16) || !near(main.W, 340-32) {
		t.Errorf("the sidebar holds %v, the main starts at %v and holds %v", side.W, main.X, main.W)
	}
}

func TestAThumbnailKeepsItsShape(t *testing.T) {
	s := show(t, "ratio", 480, false)
	thumb := s.box(s.doc.ByID("thumb"))

	if !near(thumb.W, 320) || !near(thumb.H, 180) {
		t.Errorf("the thumbnail is %v by %v, want 320 by 180", thumb.W, thumb.H)
	}
}

func TestADotStandsOnTheCornerOfItsHolder(t *testing.T) {
	s := show(t, "overlay", 480, false)
	holder, dot := s.box(s.one("holder")), s.box(s.doc.ByID("dot"))

	if !near(dot.Y, holder.Y-8) || !near(dot.X+dot.W, holder.X+holder.W+8) {
		t.Errorf("the dot is at %v, its holder at %v", dot, holder)
	}
}

func TestAPulsingDotFadesAndComesBack(t *testing.T) {
	s := show(t, "pulse", 480, false)
	dot := s.doc.ByID("live")

	seen := map[string]bool{}
	for range 6 {
		seen[s.computed(dot, "opacity")] = true
		s.frames(12)
	}
	if len(seen) < 3 {
		t.Errorf("the dot's opacity took %d values over a pulse, want several", len(seen))
	}
}

func TestATitleIsFilledWithItsGradient(t *testing.T) {
	s := show(t, "gradient-text", 480, false)
	title := s.one("title")

	s.expect(title, "background-clip", "text")
	s.expect(title, "-webkit-text-fill-color", "#00000000")
}

func TestEveryOtherRowIsShaded(t *testing.T) {
	s := show(t, "zebra", 480, false)
	rows := s.all("row")

	s.expect(rows[0], "background-color", "transparent")
	s.expect(rows[1], "background-color", "#2a2f3a")
	s.expect(rows[2], "background-color", "transparent")
}

func TestAVariableGivenAnotherValueRepaintsWhatReadsIt(t *testing.T) {
	s := show(t, "theme", 480, false)

	s.expect(s.doc.ByID("first"), "background-color", "#3b6ea5")
	s.expect(s.doc.ByID("second"), "background-color", "#c0692b")
}

func TestAGlowIsTwoShadowsWithNoOffset(t *testing.T) {
	s := show(t, "glow", 480, false)

	s.expect(s.one("word"), "text-shadow", "#ffb23c 0px 0px 8px, #ff8a00 0px 0px 24px")
}

func TestCSSTextSitsBesideTheSheetsInGo(t *testing.T) {
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(frame()),
		css.CSS(`.page { display: grid; grid-template-areas: "header header" "side main"; }`),
	)
	page := html.Div(ui.Class("page"), html.Div(ui.Text("one")))
	doc.Body().Append(page)
	doc.Layout(geom.V2(480, 300))

	value, _ := css.ComputedValue(doc, page, "grid-template-areas")
	if value != `"header header" "side main"` {
		t.Errorf("grid-template-areas is %q: the text was not read", value)
	}
	if display, _ := css.ComputedValue(doc, page, "display"); display != "grid" {
		t.Errorf("display is %q: the text's other property was not read", display)
	}
}
