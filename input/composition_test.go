package input_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/stretchr/testify/assert"
)

func TestACompositionShowsFromTheNextFrameUntilItEnds(t *testing.T) {
	in := &input.State{}
	begin(in)
	kana := input.Composition{Text: "にほん", From: 3, To: 3}

	in.SetComposition(kana)
	assert.Zero(t, in.Composition(), "not before a frame begins")

	begin(in)
	assert.Equal(t, kana, in.Composition())
	assert.Empty(t, in.Text(), "nothing is typed yet")

	begin(in)
	assert.Equal(t, kana, in.Composition(), "it stays while nothing changes")

	in.SetComposition(input.Composition{})
	in.AddText('日')
	in.AddText('本')
	begin(in)
	assert.Zero(t, in.Composition())
	assert.Equal(t, "日本", string(in.Text()), "the finished text comes as the composition goes")
}

func TestThePartBeingConvertedStaysInTheText(t *testing.T) {
	cases := map[string]struct {
		given, want input.Composition
	}{
		"a part": {
			input.Composition{Text: "日本語", From: 1, To: 2},
			input.Composition{Text: "日本語", From: 1, To: 2},
		},
		"past the end": {
			input.Composition{Text: "日本", From: 1, To: 9},
			input.Composition{Text: "日本", From: 1, To: 2},
		},
		"before the start": {
			input.Composition{Text: "日本", From: -4, To: -1},
			input.Composition{Text: "日本"},
		},
		"backwards": {
			input.Composition{Text: "日本", From: 2, To: 1},
			input.Composition{Text: "日本", From: 1, To: 2},
		},
		"of no text": {
			input.Composition{From: 1, To: 2},
			input.Composition{},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			in := &input.State{}

			in.SetComposition(c.given)
			begin(in)

			assert.Equal(t, c.want, in.Composition())
		})
	}
}

func TestAChangeOfTheCompositionIsInputFromTheKeyboard(t *testing.T) {
	in := &input.State{}
	in.SetMouseButton(input.MouseLeft, true)
	begin(in)
	begin(in)
	assert.Equal(t, input.MouseDevice, in.LastDevice())

	in.SetComposition(input.Composition{Text: "´", From: 1, To: 1})
	begin(in)
	assert.True(t, inputfeed.Of(in).Changed(), "it began")
	assert.Equal(t, input.KeyboardDevice, in.LastDevice())

	begin(in)
	assert.False(t, inputfeed.Of(in).Changed(), "it is held")

	in.SetComposition(input.Composition{})
	begin(in)
	assert.True(t, inputfeed.Of(in).Changed(), "it ended")
}

func TestTheTextsCaretHoldsThroughTheNextFrame(t *testing.T) {
	in := &input.State{}
	feed := inputfeed.Of(in)
	caret := geom.Rect{X: 40, Y: 12, W: 1, H: 18}
	begin(in)
	_, writing := feed.TextCaret()
	assert.False(t, writing, "no field has the keyboard")

	feed.SetTextCaret(caret)
	got, writing := feed.TextCaret()
	assert.True(t, writing)
	assert.Equal(t, caret, got)

	begin(in)
	got, writing = feed.TextCaret()
	assert.True(t, writing, "as a capture does")
	assert.Equal(t, caret, got)

	begin(in)
	_, writing = feed.TextCaret()
	assert.False(t, writing, "the field said nothing more")
}

func TestADroppedCompositionIsToldToTheBackendOnce(t *testing.T) {
	in := &input.State{}
	feed := inputfeed.Of(in)
	in.SetComposition(input.Composition{Text: "かな", From: 2, To: 2})
	begin(in)
	assert.False(t, feed.CompositionDropped())

	feed.DropComposition()
	assert.Zero(t, in.Composition(), "gone at once")
	assert.True(t, feed.CompositionDropped())
	assert.False(t, feed.CompositionDropped(), "taken")

	begin(in)
	assert.Zero(t, in.Composition(), "and it does not come back")

	feed.DropComposition()
	assert.False(t, feed.CompositionDropped(), "there was none to drop")
}
