package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

const keyboard = 336

// form is a page as high as a phone with a field near its top and one near its bottom,
// nothing in it scrolling.
type form struct {
	doc    *ui.Document
	win    *platform.Window
	w      *world.World
	finger *touched
	auto   *automation.Automation

	high, low *ui.Node
}

func newForm(t *testing.T, extra ...ui.DocumentOption) form {
	t.Helper()
	options := append([]ui.DocumentOption{css.CSS(`
		input {
			position: fixed;
			box-sizing: border-box;
			left: 20px;
			width: 200px;
			height: 40px;
		}

		#high {
			top: 100px;
		}

		#low {
			top: 700px;
		}
	`)}, extra...)
	doc := usual.Document(options...)
	high := html.Input(ui.ID("high"))
	low := html.Input(ui.ID("low"))
	doc.Body().Append(high, low)
	win := platform.NewWindow(
		platform.Size(400, 800),
		platform.FramesOnDemand(),
	)
	win.Add(doc)
	auto := automation.New(automation.Recording())
	w := ember.New(ember.Automation(auto)).AddEntities(win)
	w.RunFrames(2)

	return form{
		auto:   auto,
		doc:    doc,
		win:    win,
		w:      w,
		finger: &touched{in: win.Input(), w: w},
		high:   high,
		low:    low,
	}
}

// keyboardShows has the phone's keyboard cover height of the window, and waits for the page.
func (f form) keyboardShows(height float32) {
	f.win.SyncSafeArea(platform.SafeArea{Keyboard: height})
	f.w.RunFrames(40)
}

// caret is where the window is told that text goes.
func (f form) caret(t *testing.T) geom.Rect {
	t.Helper()
	caret, writing := inputfeed.Of(f.win.Input()).TextCaret()
	assert.True(t, writing)

	return caret
}

func TestAFieldUnderTheKeyboardSlidesClearOfIt(t *testing.T) {
	f := newForm(t)
	f.finger.tap(f.doc.BorderBox(f.low).Center())
	f.w.RunFrames(2)
	before := f.caret(t)

	f.keyboardShows(keyboard)

	after := f.caret(t)
	assert.Less(t, after.Y+after.H, float32(800-keyboard), "over the keyboard")
	assert.Greater(t, after.Y, float32(800-keyboard-60), "and no further than it has to")

	f.keyboardShows(0)
	assert.InDelta(t, before.Y, f.caret(t).Y, 0.01, "back once the keyboard is gone")
}

func TestATapLandsOnWhatTheSlideBroughtUnderIt(t *testing.T) {
	f := newForm(t)
	clicks := 0
	send := html.Button(
		ui.Text("Send"),
		ui.OnClick(func() { clicks++ }),
		css.Style("position: fixed; top: 700px; left: 240px; height: 40px; width: 80px"),
	)
	f.doc.Body().Append(send)
	f.finger.tap(f.doc.BorderBox(f.low).Center())
	f.keyboardShows(keyboard)

	f.finger.tap(geom.V2(280, f.caret(t).Center().Y))

	assert.Equal(t, 1, clicks)
}

func TestAFieldTheKeyboardLeavesClearStaysInPlace(t *testing.T) {
	f := newForm(t)
	f.finger.tap(f.doc.BorderBox(f.high).Center())
	f.w.RunFrames(2)
	before := f.caret(t)

	f.keyboardShows(keyboard)

	assert.InDelta(t, before.Y, f.caret(t).Y, 0.01)
}

func TestAPageThatStandsOnTheKeyboardByItselfIsNotMovedTwice(t *testing.T) {
	f := newForm(t, css.CSS(`
		#low {
			top: auto;
			bottom: calc(20px + env(keyboard-inset-height));
		}
	`))
	f.finger.tap(f.doc.BorderBox(f.low).Center())

	f.keyboardShows(keyboard)

	at := f.caret(t).Center()
	assert.InDelta(t, 800-keyboard-20-20, at.Y, 1)
}

func TestTheSlideTakesAMoment(t *testing.T) {
	f := newForm(t)
	f.finger.tap(f.doc.BorderBox(f.low).Center())
	f.w.RunFrames(2)
	before := f.caret(t).Y
	f.win.SyncSafeArea(platform.SafeArea{Keyboard: keyboard})

	f.w.RunFrames(6)
	between := f.caret(t).Y
	f.w.RunFrames(40)

	assert.Less(t, between, before)
	assert.Greater(t, between, f.caret(t).Y)
}

func TestThePageHoldsStillUnderAFinger(t *testing.T) {
	f := newForm(t)
	f.finger.tap(f.doc.BorderBox(f.low).Center())
	f.w.RunFrames(2)
	before := f.caret(t)

	f.finger.down(f.doc.BorderBox(f.low).Center())
	f.keyboardShows(keyboard)
	assert.InDelta(t, before.Y, f.caret(t).Y, 0.01, "a page that moves under a finger looks like a scroll")

	f.finger.up()
	f.w.RunFrames(40)
}

func TestAWindowThatDrawsOnDemandDrawsTheWholeSlide(t *testing.T) {
	f := newForm(t)
	f.finger.tap(f.doc.BorderBox(f.low).Center())
	f.w.RunFrames(20)
	f.win.TakeFrameRequest()
	f.win.SyncSafeArea(platform.SafeArea{Keyboard: keyboard})

	drawn := 0
	for asked := true; asked && drawn < 100; drawn++ {
		f.w.RunFrames(1)
		asked, _ = f.win.TakeFrameRequest()
	}

	caret := f.caret(t)
	assert.Less(t, caret.Y+caret.H, float32(800-keyboard), "over the keyboard")
	assert.Greater(t, drawn, 5)
	assert.Less(t, drawn, 60, "and then no more frames")
}

func TestAProgramIsToldWhereASlidFieldShows(t *testing.T) {
	f := newForm(t)
	f.finger.tap(f.doc.BorderBox(f.low).Center())
	f.keyboardShows(keyboard)

	shown, ok := f.doc.BoxOf(f.low)
	assert.True(t, ok)
	assert.True(t, shown.Contains(f.caret(t).Center()), "%v", shown)
	assert.Same(t, f.low, f.doc.ElementAt(shown.Center()))

	boxes, ok := f.doc.BoxesOf(f.low)
	assert.True(t, ok)
	assert.Equal(t, shown, boxes.Content)
	assert.True(t, boxes.Border.Contains(shown.Center()))

	var recorded geom.Rect
	_, elements := f.auto.Snapshot("", "")
	for _, element := range elements {
		if strings.HasSuffix(element.ID, "low") {
			recorded = element.Bounds
		}
	}
	assert.True(t, recorded.Contains(shown.Center()), "automation: %v", recorded)
}

// framedForm is a form with a field, 40 high, in an iframe that is in the iframe of outer:
// its middle is 180 down in outer, which is 500 down in the form.
func framedForm(t *testing.T) (form, *ui.Document) {
	t.Helper()
	f := newForm(t)

	inner := usual.Document(css.CSS("input { position: fixed; top: 60px; left: 0 }"))
	inner.Body().Append(html.Input(css.Style("box-sizing: border-box; height: 40px")))
	outer := usual.Document()
	outer.Body().Append(html.Iframe(
		inner,
		css.Style("position: fixed; top: 100px; left: 0; border: 0"),
	))
	f.doc.Body().Append(html.Iframe(
		outer,
		css.Style("position: fixed; top: 500px; left: 0; height: 290px; border: 0"),
	))
	f.w.RunFrames(3)

	return f, outer
}

func TestAFieldInAnIframeSlidesClearOfTheKeyboard(t *testing.T) {
	f, _ := framedForm(t)
	f.finger.tap(geom.V2(40, 500+180))
	f.w.RunFrames(2)
	before := f.caret(t)
	assert.InDelta(t, 500+180, before.Center().Y, 2)

	f.keyboardShows(keyboard)
	assert.InDelta(t, 800-keyboard-12-20, f.caret(t).Center().Y, 2, "its field stands over the keyboard")

	f.keyboardShows(0)
	assert.InDelta(t, before.Y, f.caret(t).Y, 0.01, "back once the keyboard is gone")
}

func TestAFieldInAnIframeSlidesClearAtEachZoom(t *testing.T) {
	const page, within = 0.8, 1.5
	f, outer := framedForm(t)
	f.doc.SetZoom(page)
	outer.SetZoom(within)
	f.w.RunFrames(3)
	middle := float32(page * (500 + within*180))
	f.finger.tap(geom.V2(40, middle))
	f.w.RunFrames(2)
	assert.InDelta(t, middle, f.caret(t).Center().Y, 2)

	f.keyboardShows(keyboard)

	assert.InDelta(t, 800-keyboard-12-page*within*20, f.caret(t).Center().Y, 2)
}

func TestAnIframeWithNoFieldWrittenInMovesNothing(t *testing.T) {
	f := newForm(t)
	button := html.Button(ui.Text("Send"))
	child := usual.Document()
	child.Body().Append(button)
	frame := html.Iframe(child, css.Style("position: fixed; top: 700px; left: 0; border: 0"))
	f.doc.Body().Append(frame)
	f.w.RunFrames(3)
	before, _ := f.doc.BoxOf(frame)
	f.finger.tap(geom.V2(before.X, before.Y).Add(child.BorderBox(button).Center()))

	f.keyboardShows(keyboard)

	after, _ := f.doc.BoxOf(frame)
	assert.Equal(t, before, after)
}
