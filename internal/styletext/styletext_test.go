package styletext_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/styletext"
)

type fixed struct{ width float32 }

func (f fixed) SlotWidth(string, conditions.Media, float32) float32 { return f.width }

func (fixed) MediaHolds(string, conditions.Media) bool { return false }

func (fixed) WrappingStyle(*computed.Computed, color.Color) any { return nil }

func (fixed) CopiedStyle(styletext.Copied) string { return "" }

func (fixed) WrappedTextStyle(any) string { return "" }

func (fixed) Redeclared(text, _, _ string) (string, bool) { return text, true }

func (fixed) RefusedText(*rules.Declaration) string { return "7px" }

// Not parallel: the one language of the process is replaced and put back.
func TestWithoutALanguageHTMLHasNoCSS(t *testing.T) {
	t.Cleanup(func() { styletext.Plug(nil) })
	m := conditions.Media{Width: 640}

	none := styletext.Current()
	assert.InDelta(t, 640, none.SlotWidth("(max-width: 500px) 100px, 50vw", m, -1), 0, "the slot is the viewport")
	assert.True(t, none.MediaHolds("(max-width: 10px)", m), "every media holds")
	assert.Nil(t, none.WrappingStyle(nil, color.Color{}), "a copy writes no style")
	assert.Empty(t, none.CopiedStyle(styletext.Copied{Wraps: true, KeepFloat: true}))
	assert.Empty(t, none.WrappedTextStyle(nil))
	_, written := none.Redeclared("", "width", "1px")
	assert.False(t, written, "no one reads a style attribute")
	assert.Empty(t, none.RefusedText(nil), "a warning does not name the value")

	styletext.Plug(fixed{width: 7})
	assert.InDelta(t, 7, styletext.Current().SlotWidth("", m, -1), 0)
	assert.False(t, styletext.Current().MediaHolds("", m))

	styletext.Plug(nil)
	assert.InDelta(t, 640, styletext.Current().SlotWidth("", m, -1), 0, "nil puts HTML without CSS back")
}
