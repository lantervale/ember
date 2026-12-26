package css_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func named(name string) style.KeyframeSet {
	return style.Keyframes(name,
		style.Frame(0, style.Opacity(1)),
		style.Frame(1, style.Opacity(0)),
	)
}

const severalAnimations = "animation: pulse 1s linear -0.5s 2.5 alternate-reverse both paused, " +
	"none, fade 0.06s steps(3) reverse"

// animations are animations written in Go, by the text of each.
func animations() map[string]style.Group {
	return map[string]style.Group{
		"animation: none": style.Animation(),
		"animation: pulse 0s": style.Animation(
			style.AnimationPart{Keyframes: named("pulse")},
		),
		"animation: pulse 0.8s ease-in-out infinite": style.Animation(style.AnimationPart{
			Keyframes:  named("pulse"),
			Duration:   0.8,
			Easing:     style.Easing{Kind: style.EaseInOut},
			Iterations: float32(math.Inf(1)),
		}),
		severalAnimations: style.Animation(
			style.AnimationPart{
				Keyframes:  named("pulse"),
				Duration:   1,
				Easing:     style.Easing{Kind: style.Linear},
				Delay:      -0.5,
				Iterations: 2.5,
				Direction:  style.AnimateAlternateReverse,
				Fill:       style.FillBoth,
				Paused:     true,
			},
			style.AnimationPart{},
			style.AnimationPart{
				Keyframes: named("fade"),
				Duration:  0.06,
				Easing:    style.Steps(3, style.JumpEnd),
				Direction: style.AnimateReverse,
			},
		),
		`animation: "two words" 1s forwards`: style.Animation(
			style.AnimationPart{Keyframes: named("two words"), Duration: 1, Fill: style.FillForwards},
		),
		`animation: "none" 1s backwards`: style.Animation(
			style.AnimationPart{Keyframes: named("none"), Duration: 1, Fill: style.FillBackwards},
		),
		`animation: "revert" 1s alternate`: style.Animation(
			style.AnimationPart{Keyframes: named("revert"), Duration: 1, Direction: style.AnimateAlternate},
		),
		`animation: "a\\b\"c" 1s`: style.Animation(
			style.AnimationPart{Keyframes: named(`a\b"c`), Duration: 1},
		),
	}
}

// An animation written in Go gives each longhand what the shorthand's text gives it, and
// animation-composition, which the shorthand has no word for.
func TestAnAnimationWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	for text, group := range animations() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			written, warns := css.ParseInline(text)
			require.Empty(t, warns)
			require.Len(t, written, 1)
			require.Len(t, group, 9)

			for _, declaration := range group[:8] {
				value, read := declaration.Specified()
				writtenValue, _ := written[0].SpecifiedFor(declaration.Name())

				assert.True(t, read, declaration.Name())
				assert.Equal(t, writtenValue, value, declaration.Name())
			}
			assert.Equal(t, computed.PropAnimationComposition, group[8].Name())
		})
	}
}

// The text an animation written in Go is copied as reads back as the same one.
func TestAnAnimationWrittenInGoIsWrittenInText(t *testing.T) {
	t.Parallel()

	for text, group := range animations() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			inGo, warns := cascade.SheetOf("sheet", style.Rule(selector.Tag("p"), group))
			require.Empty(t, warns)
			said, err := css.RuleText(inGo.Rules[0].Rule)
			require.NoError(t, err)

			copied, copyWarns := css.Parse("sheet", said)
			inText, _ := css.Parse("sheet", "p { "+text+" }")

			require.Empty(t, copyWarns, said)
			for _, declaration := range group {
				name := declaration.Name()
				assert.Equal(t, computedUnder(inGo, name), computedUnder(copied, name), said)
				if name != computed.PropAnimationComposition {
					assert.Equal(t, computedUnder(inText, name), computedUnder(inGo, name))
				}
			}
		})
	}
}

func TestAnAnimationsValuesCombineAsItSays(t *testing.T) {
	t.Parallel()

	for word, composite := range map[string]style.Composite{
		"replace":    style.ComposeReplace,
		"add":        style.ComposeAdd,
		"accumulate": style.ComposeAccumulate,
	} {
		group := style.Animation(style.AnimationPart{Keyframes: named("pulse"), Composite: composite})
		sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Tag("p"), group))
		require.Empty(t, warns)

		assert.Equal(t, word, computedUnder(sheet, computed.PropAnimationComposition))
	}
}

// An animation a sheet cannot run is dropped whole, as its text is, and the one before
// it stays.
func TestASheetDropsAnAnimationItCannotRunWhole(t *testing.T) {
	t.Parallel()

	pulse := named("pulse")
	notANumber, infinite := float32(math.NaN()), float32(math.Inf(1))

	for said, part := range map[string]style.AnimationPart{
		"animation-duration does not take -1s":                      {Duration: -1},
		"animation-duration does not take calc(infinity * 1s)":      {Duration: infinite},
		"animation-delay does not take calc(NaN * 1s)":              {Delay: notANumber},
		"animation-delay does not take calc(-infinity * 1s)":        {Delay: -infinite},
		"animation-iteration-count does not take -1":                {Iterations: -1},
		"animation-iteration-count does not take calc(NaN)":         {Iterations: notANumber},
		"animation-timing-function does not take steps(0)":          {Easing: style.Steps(0, style.JumpEnd)},
		"animation-direction does not take the value it is given":   {Direction: 9},
		"animation-fill-mode does not take the value it is given":   {Fill: 9},
		"animation-composition does not take the value it is given": {Composite: 9},
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			part.Keyframes = pulse
			before := style.Animation(style.AnimationPart{Keyframes: named("before"), Duration: 2})

			sheet, warns := cascade.SheetOf("sheet", style.Rule(
				selector.Tag("p"),
				before,
				style.Animation(part),
			))

			require.Len(t, warns, 1)
			assert.Equal(t, said, warns[0].Msg)
			require.Len(t, sheet.Rules[0].Declarations(), len(before))
			assert.Equal(t, "before", computedUnder(sheet, computed.PropAnimationName))
			assert.Equal(t, "2s", computedUnder(sheet, computed.PropAnimationDuration))
		})
	}
}
