package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/ui"
)

// keysTold is a Document that hears its keys first, and what its body is told of them since the
// last call.
func keysTold(t *testing.T, nodes ...*ui.Node) (*live, func() []string) {
	t.Helper()
	l := liveDocWith(t, []ui.DocumentOption{ui.KeysFirst()}, nodes...)
	var told []string
	tell := func(e ui.Event) {
		line := "down "
		if e.Type == ui.EventKeyUp {
			line = "up "
		}
		line += fmt.Sprint(e.Key) + "@" + e.Node.TagName()
		if e.Shift {
			line += " shift"
		}
		if e.Repeat {
			line += " again"
		}
		told = append(told, line)
	}
	ui.OnKey(tell).Apply(l.doc.Body())
	ui.OnKeyUp(tell).Apply(l.doc.Body())

	return l, func() []string {
		all := told
		told = nil

		return all
	}
}

func (l *live) hold(k input.Key, down bool) {
	l.win.Input().SetKey(k, down)
	l.frames(1)
}

func TestAKeyIsToldAsItGoesDownAndAsItComesUp(t *testing.T) {
	for name, field := range map[string]*ui.Node{
		"input":    html.Input(),
		"textarea": html.Textarea(),
		"button":   html.Button(ui.Text("go")),
	} {
		t.Run(name, func(t *testing.T) {
			l, told := keysTold(t, field)
			l.doc.Focus(field)
			key := fmt.Sprint(input.KeyLeft) + "@" + name

			l.hold(input.KeyLeft, true)
			assert.Equal(t, []string{"down " + key}, told())

			inputfeed.Of(l.win.Input()).AddRepeat(int(input.KeyLeft))
			l.frames(1)
			assert.Equal(t, []string{"down " + key + " again"}, told())

			l.frames(3)
			assert.Empty(t, told(), "it is held")

			l.hold(input.KeyLeft, false)
			assert.Equal(t, []string{"up " + key}, told())
		})
	}
}

func TestTheModifiersAreToldToo(t *testing.T) {
	field := html.Input()
	l, told := keysTold(t, field)
	l.doc.Focus(field)

	l.hold(input.KeyLeftShift, true)
	l.hold(input.KeyRight, true)
	l.hold(input.KeyRight, false)
	l.hold(input.KeyLeftShift, false)

	shift, right := fmt.Sprint(input.KeyLeftShift), fmt.Sprint(input.KeyRight)
	assert.Equal(t, []string{
		"down " + shift + "@input shift",
		"down " + right + "@input shift",
		"up " + right + "@input shift",
		"up " + shift + "@input",
	}, told())
}

func TestAKeyThatMovesTheFocusComesUpWhereItWent(t *testing.T) {
	first, second := html.Input(), html.Button(ui.Text("go"))
	l, told := keysTold(t, first, second)
	l.doc.Focus(first)

	l.hold(input.KeyTab, true)
	l.hold(input.KeyTab, false)

	tab := fmt.Sprint(input.KeyTab)
	assert.Equal(t, []string{"down " + tab + "@input", "up " + tab + "@button"}, told())
}

func TestALetterPreventedFindsNoOption(t *testing.T) {
	for _, prevented := range []bool{false, true} {
		choice := html.Select(html.Option(ui.Text("tea")), html.Option(ui.Text("coffee")))
		l, _ := keysTold(t, choice)
		ui.OnKey(func(e ui.Event) {
			if prevented {
				e.PreventDefault()
			}
		}).Apply(choice)
		l.doc.Focus(choice)

		l.win.Input().AddText('c')
		l.hold(input.KeyC, true)

		want := "coffee"
		if prevented {
			want = "tea"
		}
		assert.Equal(t, want, l.doc.Value(choice))
	}
}

// A slow frame sees several letters typed. Each is told with its key, and one that is prevented
// takes nothing from the others.
func TestEachLetterOfASlowFrameIsToldAndPreventedAlone(t *testing.T) {
	field := html.Input()
	l, _ := keysTold(t, field)
	var told []string
	ui.OnKey(func(e ui.Event) {
		told = append(told, fmt.Sprint(e.Key)+" "+e.Text)
		if e.Text == "b" || e.Text == "é" {
			e.PreventDefault()
		}
	}).Apply(field)
	l.doc.Focus(field)

	for _, k := range []input.Key{input.Key3, input.KeyB, input.Key2, input.KeySemicolon} {
		l.win.Input().SetKey(k, true)
	}
	for _, character := range "2b3é2" {
		l.win.Input().AddText(character)
	}
	l.frames(1)

	assert.Equal(t, []string{"2 2", "B b", "3 3", fmt.Sprint(input.KeySemicolon) + " é", "2 2"}, told)
	assert.Equal(t, "232", l.doc.Value(field))
}
