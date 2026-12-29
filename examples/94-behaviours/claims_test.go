package main

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/world"
)

// stage is a Document of the elements a claim is about, in a window of a
// running World, with no sheet: what an element does, not how it looks.
type stage struct {
	doc *ui.Document
	win *platform.Window
	w   *world.World
}

func stageOf(nodes ...*ui.Node) *stage {
	return stageWith(nil, nodes...)
}

// stageWith is a stage whose Document finds pictures in the example's own.
func stageWith(options []ui.DocumentOption, nodes ...*ui.Node) *stage {
	doc := usual.Document(options...)
	for _, n := range nodes {
		doc.Body().Append(n)
	}

	win := platform.NewWindow(platform.Size(windowWidth, windowHeight))
	win.Add(doc)

	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	return &stage{doc: doc, win: win, w: w}
}

func (s *stage) frames(n int) {
	s.w.RunFrames(n)
}

func (s *stage) click(n *ui.Node) {
	in := s.win.Input()
	in.SetMouse(s.doc.BorderBox(n).Center())
	s.w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(2)
}

func (s *stage) key(k input.Key) {
	in := s.win.Input()
	in.SetKey(k, true)
	s.w.RunFrames(1)
	in.SetKey(k, false)
	s.w.RunFrames(2)
}

// toLineEnd takes the caret of a field to the end of its line by the platform's keys.
func toLineEnd(in *input.State, key func(input.Key)) {
	if runtime.GOOS != "darwin" {
		key(input.KeyEnd)
		return
	}
	in.SetKey(input.KeyLeftSuper, true)
	key(input.KeyRight)
	in.SetKey(input.KeyLeftSuper, false)
}

func (s *stage) typed(text string) {
	for _, letter := range text {
		s.win.Input().AddText(letter)
	}
	s.w.RunFrames(2)
}

// matches reports whether the selector picks n once a frame has run.
func (s *stage) matches(sel selector.Selector, n *ui.Node) bool {
	s.frames(1)

	return sel.Matches(n)
}

// counter is a callback that counts its calls.
type counter struct{ n int }

func (c *counter) call() { c.n++ }

func TestAnElementHasOneBehaviourAndTheLastGivenHolds(t *testing.T) {
	button := html.Button(ui.Check())

	assert.Equal(t, "check", ui.BehaviourOf(button).String())
}

func TestATagAsksForItsBehaviourTheSameWay(t *testing.T) {
	assert.Equal(t, "press", ui.BehaviourOf(html.Button()).String())
	assert.Equal(t, "press", ui.BehaviourOf(ui.Element("card", ui.Press())).String())
}

func TestABehaviourGivesNoLook(t *testing.T) {
	card := ui.Element("shop-card", ui.Press())
	s := stageOf(card)

	display, _ := css.ComputedValue(s.doc, card, "display")

	assert.Equal(t, "inline", display)
}

func TestEachTagAsksForTheBehaviourTheTableSays(t *testing.T) {
	tests := []struct {
		name string
		node *ui.Node
		want string
	}{
		{"button", html.Button(), "press"},
		{"input button", html.Input(ui.Type("button")), "press"},
		{"input submit", html.Input(ui.Type("submit")), "press"},
		{"input reset", html.Input(ui.Type("reset")), "press"},
		{"input checkbox", html.Input(ui.Type("checkbox")), "check"},
		{"input range", html.Input(ui.Type("range")), "range"},
		{"label", html.Label(), "label"},
		{"input text", html.Input(ui.Type("text")), "edit-line"},
		{"input search", html.Input(ui.Type("search")), "edit-line"},
		{"input password", html.Input(ui.Type("password")), "edit-line"},
		{"input email", html.Input(ui.Type("email")), "edit-line"},
		{"input url", html.Input(ui.Type("url")), "edit-line"},
		{"input tel", html.Input(ui.Type("tel")), "edit-line"},
		{"input number", html.Input(ui.Type("number")), "edit-line"},
		{"input of a type HTML does not know", html.Input(ui.Type("lantern")), "edit-line"},
		{"textarea", html.Textarea(), "edit-text"},
		{"dialog", html.Dialog(), "modal"},
		{"select", html.Select(), "choice"},
		{"option", html.Option(), "option"},
		{"details", html.Details(), "disclosure"},
		{"summary", html.Summary(), "discloser"},
		{"progress", html.Progress(), "progress"},
		{"img", html.Img(), "picture"},
		{"input radio", html.Input(ui.Type("radio")), ""},
		{"input file", html.Input(ui.Type("file")), ""},
		{"input color", html.Input(ui.Type("color")), ""},
		{"div", html.Div(), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ui.BehaviourOf(tt.node).String())
		})
	}
}

func TestEachArgumentGivesItsBehaviour(t *testing.T) {
	tests := map[string]ui.Arg{
		"press":      ui.Press(),
		"check":      ui.Check(),
		"range":      ui.Range(),
		"label":      ui.Labels(),
		"edit-line":  ui.EditLine(),
		"edit-text":  ui.EditText(),
		"modal":      ui.Modal(),
		"choice":     ui.Choose(),
		"option":     ui.Option(),
		"disclosure": ui.Disclose(),
		"discloser":  ui.Discloser(),
		"progress":   ui.ShowProgress(),
		"picture":    ui.ShowPicture(),
	}
	for name, arg := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, name, ui.BehaviourOf(ui.Element("any", arg)).String())
		})
	}
}
