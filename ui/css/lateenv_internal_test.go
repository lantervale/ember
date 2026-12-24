package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/media"
)

// environment is an element that is only a table of environment variables,
// with no custom property.
type environment map[string]string

func (environment) Custom(string) (any, bool) { return nil, false }

func (environment) Attribute(string) (string, bool) { return "", false }

func (environment) SiblingPlace() (int, int) { return 1, 1 }

func (e environment) Environment(name string) (any, bool) {
	text, defined := e[name]
	if !defined {
		return nil, false
	}

	return parsedVar(text), true
}

func TestALateWidthAsksTheElementItsEnvironment(t *testing.T) {
	t.Parallel()

	settled, ok := lateWidth(t, "width: env(titlebar-area-width)").For(environment{"titlebar-area-width": "300px"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "300px"), settled.Specified)

	_, ok = lateWidth(t, "width: env(titlebar-area-width)").For(environment{})
	assert.False(t, ok, "undefined, no fallback: invalid on this element")

	fallback, ok := lateWidth(t, "width: env(titlebar-area-width, 50px)").For(environment{})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "50px"), fallback.Specified)

	calc, ok := lateWidth(t, "width: calc(env(titlebar-area-y, 3px) * 2)").For(environment{"titlebar-area-y": "4px"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "calc(4px * 2)"), calc.Specified)

	_, ok = lateWidth(t, "width: env(titlebar-area-width,)").For(environment{})
	assert.False(t, ok, "an empty fallback is nothing")

	defined := environment{"safe-area-inset-left": "0px"}
	_, ok = lateWidth(t, "width: env(safe-area-inset-left 1, 7px)").For(defined)
	assert.False(t, ok, "anything but a comma after the name is refused before the name is looked up")
	_, ok = lateWidth(t, "width: env(safe-area-inset-left 1)").For(defined)
	assert.False(t, ok)

	_, ok = lateWidth(t, "width: env(nope)").For(environment{})
	assert.False(t, ok, "a name nothing defines is late all the same, invalid without a fallback")
}

func TestAnEnvironmentWidthComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	widths := widthsUnder(t, `
		#a { width: env(safe-area-inset-left, 7px) }
		#b { width: env(nonsense, 7px) }
		#c { width: env(nonsense) }
		#d { width: env(KEYBOARD-INSET-TOP, 1px) }
		#e { width: calc(env(safe-area-inset-left) + 5px) }
		#f { width: env(titlebar-area-width) }
		#g { width: env(safe-area-inset-left 1, 7px) }
		#h { width: calc(env(safe-area-inset-left 1) + 1px) }
	`, "a", "b", "c", "d", "e", "f", "g", "h")

	assert.Equal(t, float32(0), widths["a"].Px, "a desktop has no notch: 0px, not the fallback")
	assert.Equal(t, computed.Fixed, widths["a"].Kind)
	assert.Equal(t, float32(7), widths["b"].Px, "the fallback")
	assert.Equal(t, computed.Auto, widths["c"].Kind, "undefined and no fallback: unset")
	assert.Equal(t, float32(1), widths["d"].Px, "a name in another case is another name")
	assert.Equal(t, float32(5), widths["e"].Px)
	assert.Equal(t, computed.Auto, widths["f"].Kind, "no title bar area: undefined")
	assert.Equal(t, computed.Auto, widths["g"].Kind, "a word after the name: refused, the fallback unread")
	assert.Equal(t, computed.Auto, widths["h"].Kind, "the same inside calc()")
}

func TestATitleBarWidthFollowsTheWindowsTitleBar(t *testing.T) {
	sh, warns := Parse("env.css", ".bar { width: env(titlebar-area-width) }", Browser())
	require.Empty(t, warns)
	settled := countingWidth(t, sh)
	bars := []*dom.Node{el(dom.Div, "a", "bar"), el(dom.Div, "b", "bar")}
	root := page(bars...)
	tr := NewTransitions()

	tr.Compute(root, []*Sheet{sh})
	assert.Equal(t, computed.Auto, styleOf(bars[0]).Size.Width.Kind, "no title bar yet")

	tr.SetTitleBarArea(media.TitleBarArea{Width: 300, Height: 28})
	tr.Compute(root, []*Sheet{sh})
	for _, bar := range bars {
		assert.Equal(t, float32(300), styleOf(bar).Size.Width.Px, "the width read it, so the change restyled")
	}

	assert.Equal(t, 2, *settled, "once a Compute: the second bar takes the first's whole style, as before")
	for _, e := range tr.vars.subs.entries {
		assert.False(t, e.isSettled, "an answer of the environment is kept for no other element")
	}
}

// What the environment answers is a number; the reader gets it as the text of
// a length, "0px" for a notch no desktop has.
func TestTheEnvironmentAnswersALengthOfItsVariables(t *testing.T) {
	x := &ctx{c: computed.Blank(), env: &measures{}}
	x.env.titleBar = media.TitleBarArea{X: 78, Y: 0, Width: 500.5, Height: 28}

	for name, want := range map[string]string{
		"safe-area-inset-top":    "0px",
		"keyboard-inset-height":  "0px",
		"titlebar-area-x":        "78px",
		"titlebar-area-y":        "0px",
		"titlebar-area-width":    "500.5px",
		"titlebar-area-height":   "28px",
		"titlebar-area-depth":    "",
		"Safe-Area-Inset-Top":    "",
		"viewport-segment-width": "",
	} {
		value, ok := x.Environment(name)

		got := ""
		if ok {
			got = join(value.([]Component))
		}
		if got != want {
			t.Errorf("env(%s) is %q, want %q", name, got, want)
		}
	}
}

func TestATitleBarNotDrawnHasNoArea(t *testing.T) {
	x := &ctx{c: computed.Blank(), env: &measures{}}

	_, ok := x.Environment("titlebar-area-height")

	if ok {
		t.Error("env(titlebar-area-height) is defined with no title bar area")
	}
	if !x.env.titleBarRead {
		t.Error("the title bar was asked about, and it is not noted")
	}
}
