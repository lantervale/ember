//go:build darwin

package desktop //nolint:testpackage // tests the unexported AppKit text bridge

import (
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
)

// The codes of keys on a Mac's keyboard.
const (
	codeE      = 0x0e
	codeReturn = 0x24
	codeLeft   = 0x7b
	codeSpace  = 0x31
)

// composed is a hidden window whose input the tests read, and the keys it gave the game.
type composed struct {
	h    *glfw.Window
	in   *input.State
	keys []input.Key
}

// frame is what the input holds once a frame begins.
func (c *composed) frame() (input.Composition, string) {
	inputfeed.Of(c.in).BeginFrame()

	return c.in.Composition(), string(c.in.Text())
}

// inAWindow runs test on the main thread with a window that listens to text.
func inAWindow(t *testing.T, test func(c *composed)) {
	t.Helper()
	woken(t)
	var failed error
	main(func() {
		if err := glfw.Init(); err != nil {
			failed = err
			return
		}
		glfw.WindowHint(glfw.Visible, glfw.False)
		glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
		h, err := glfw.CreateWindow(200, 100, "composition", nil, nil)
		if err != nil {
			failed = err
			return
		}
		defer h.Destroy()

		c := &composed{h: h, in: &input.State{}}
		h.SetKeyCallback(func(_ *glfw.Window, k glfw.Key, _ int, _ glfw.Action, _ glfw.ModifierKey) {
			c.keys = append(c.keys, input.Key(k))
		})
		listenText(h, c.in)
		defer forgetText(h)
		test(c)
	})
	if failed != nil {
		t.Skipf("no window here: %v", failed)
	}
}

func TestTextBeingComposedReachesTheInput(t *testing.T) {
	tests := map[string]struct {
		text            string
		selected, thick [2]int
		want            input.Composition
	}{
		"kana, the caret at their end": {
			"にほん", [2]int{3, 0}, [2]int{},
			input.Composition{Text: "にほん", From: 3, To: 3},
		},
		"a part selected": {
			"日本語", [2]int{1, 2}, [2]int{},
			input.Composition{Text: "日本語", From: 1, To: 3},
		},
		"a part underlined thick": {
			"日本語", [2]int{3, 0}, [2]int{0, 2},
			input.Composition{Text: "日本語", From: 0, To: 2},
		},
		"characters of two UTF-16 units": {
			"𠮷野", [2]int{2, 1}, [2]int{},
			input.Composition{Text: "𠮷野", From: 1, To: 2},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			inAWindow(t, func(c *composed) {
				compose(c.h, tt.text, tt.selected, tt.thick)

				composition, text := c.frame()
				assert.Equal(t, tt.want, composition)
				assert.Empty(t, text)
			})
		})
	}
}

func TestTheFinishedTextTakesTheCompositionsPlace(t *testing.T) {
	inAWindow(t, func(c *composed) {
		compose(c.h, "にほん", [2]int{3, 0}, [2]int{})
		c.frame()

		insert(c.h, "日本")

		composition, text := c.frame()
		assert.Zero(t, composition)
		assert.Equal(t, "日本", text)
		assert.False(t, composing(c.h))
	})
}

func TestAKeyWithCommandTypesOnlyWhatItFinishes(t *testing.T) {
	inAWindow(t, func(c *composed) {
		insertAtCommand(c.h, "s")
		_, text := c.frame()
		assert.Empty(t, text, "a shortcut types nothing")

		compose(c.h, "´", [2]int{1, 0}, [2]int{})
		c.frame()
		insertAtCommand(c.h, "´")

		composition, text := c.frame()
		assert.Zero(t, composition)
		assert.Equal(t, "´", text)
		assert.False(t, composing(c.h))
	})
}

func TestACompositionEndedAsItStandsIsTyped(t *testing.T) {
	inAWindow(t, func(c *composed) {
		compose(c.h, "かな", [2]int{2, 0}, [2]int{})
		c.frame()

		endComposition(c.h)
		endComposition(c.h)

		composition, text := c.frame()
		assert.Zero(t, composition)
		assert.Equal(t, "かな", text, "once")
	})
}

func TestADroppedCompositionLeavesNothingBehind(t *testing.T) {
	inAWindow(t, func(c *composed) {
		compose(c.h, "かな", [2]int{2, 0}, [2]int{})
		c.frame()

		inputfeed.Of(c.in).DropComposition()
		dropCompositions()

		composition, text := c.frame()
		assert.False(t, composing(c.h), "the system forgot it too")
		assert.Zero(t, composition)
		assert.Empty(t, text)
	})
}

func TestAKeyPressedWhileComposingIsTheInputMethodsAlone(t *testing.T) {
	inAWindow(t, func(c *composed) {
		pressKey(c.h, codeReturn, "\r")
		assert.Equal(t, []input.Key{input.KeyEnter}, c.keys, "nothing is composed")

		c.keys = nil
		compose(c.h, "にほん", [2]int{3, 0}, [2]int{})
		pressKey(c.h, codeReturn, "\r")
		assert.Empty(t, c.keys)

		insert(c.h, "日本")
		pressKey(c.h, codeReturn, "\r")
		assert.Equal(t, []input.Key{input.KeyEnter}, c.keys, "the composition is over")
	})
}

func TestAPlainKeyIsTyped(t *testing.T) {
	inAWindow(t, func(c *composed) {
		pressKey(c.h, codeSpace, " ")

		composition, text := c.frame()
		assert.Zero(t, composition)
		assert.Equal(t, " ", text)
		assert.Equal(t, []input.Key{input.KeySpace}, c.keys)
	})
}

func TestADeadKeyComposesAnAccent(t *testing.T) {
	found := false
	inAWindow(t, func(c *composed) {
		found = pressDeadKey(c.h)
		if !found {
			return
		}
		composition, text := c.frame()
		assert.NotEmpty(t, composition.Text)
		assert.Empty(t, text)

		c.keys = nil
		pressForInput(c.h, codeE)

		composition, text = c.frame()
		assert.Zero(t, composition)
		assert.NotEmpty(t, text)
		assert.NotEqual(t, "e", text, "with its accent")
		assert.Empty(t, c.keys, "the letter is the input method's")
	})
	if !found {
		t.Skip("this keyboard has no dead key")
	}
}

func TestTheCandidatesGoToTheCaret(t *testing.T) {
	inAWindow(t, func(c *composed) {
		caret := geom.Rect{X: 40, Y: 12, W: 1, H: 18}
		inputfeed.Of(c.in).SetTextCaret(caret)

		assert.Equal(t, caret, candidatesAt(c.h))
	})
}

func TestAKeyThatEndsACompositionAndMovesIsTheGamesToo(t *testing.T) {
	inAWindow(t, func(c *composed) {
		compose(c.h, "´", [2]int{1, 0}, [2]int{})
		c.frame()

		pressFinishing(c.h, codeLeft)

		composition, text := c.frame()
		assert.Zero(t, composition)
		assert.Equal(t, "´", text, "typed once, though the key goes through GLFW after")
		assert.Equal(t, []input.Key{input.KeyLeft}, c.keys)
	})
}
