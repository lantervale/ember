package css_test

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// layerDeclarations are how the layers of a background are placed, seen and mixed, by
// the text of each.
func layerDeclarations() map[string]style.Declaration {
	clips := style.Layered(style.BackgroundText, style.BackgroundPaddingBox)
	origins := style.Layered(style.BackgroundContentBox, style.BackgroundBorderBox)
	attachments := style.Layered(style.AttachToWindow, style.AttachToBox)
	blends := style.Layered(style.BlendMultiply, style.BlendNormal)

	return map[string]style.Declaration{
		"background-clip: border-box":        style.BackgroundClip(style.BackgroundBorderBox),
		"background-clip: padding-box":       style.BackgroundClip(style.BackgroundPaddingBox),
		"background-clip: content-box":       style.BackgroundClip(style.BackgroundContentBox),
		"background-clip: text":              style.BackgroundClip(style.BackgroundText),
		"background-clip: text, padding-box": style.BackgroundClip(clips),
		"background-clip: inherit":           style.BackgroundClip(style.Inherit),

		"background-origin: border-box":              style.BackgroundOrigin(style.BackgroundBorderBox),
		"background-origin: padding-box":             style.BackgroundOrigin(style.BackgroundPaddingBox),
		"background-origin: content-box":             style.BackgroundOrigin(style.BackgroundContentBox),
		"background-origin: content-box, border-box": style.BackgroundOrigin(origins),
		"background-origin: initial":                 style.BackgroundOrigin(style.Initial),

		"background-attachment: scroll":        style.BackgroundAttachment(style.AttachToBox),
		"background-attachment: fixed":         style.BackgroundAttachment(style.AttachToWindow),
		"background-attachment: local":         style.BackgroundAttachment(style.AttachToContent),
		"background-attachment: fixed, scroll": style.BackgroundAttachment(attachments),
		"background-attachment: unset":         style.BackgroundAttachment(style.Unset),

		"background-blend-mode: screen":           style.BackgroundBlendMode(style.BlendScreen),
		"background-blend-mode: multiply, normal": style.BackgroundBlendMode(blends),
		"background-blend-mode: inherit":          style.BackgroundBlendMode(style.Inherit),
	}
}

// blendDeclarations are how an element mixes with what is under it, by the text of each.
func blendDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"mix-blend-mode: normal":       style.MixBlendMode(style.BlendNormal),
		"mix-blend-mode: multiply":     style.MixBlendMode(style.BlendMultiply),
		"mix-blend-mode: screen":       style.MixBlendMode(style.BlendScreen),
		"mix-blend-mode: overlay":      style.MixBlendMode(style.BlendOverlay),
		"mix-blend-mode: darken":       style.MixBlendMode(style.BlendDarken),
		"mix-blend-mode: lighten":      style.MixBlendMode(style.BlendLighten),
		"mix-blend-mode: color-dodge":  style.MixBlendMode(style.BlendColorDodge),
		"mix-blend-mode: color-burn":   style.MixBlendMode(style.BlendColorBurn),
		"mix-blend-mode: hard-light":   style.MixBlendMode(style.BlendHardLight),
		"mix-blend-mode: soft-light":   style.MixBlendMode(style.BlendSoftLight),
		"mix-blend-mode: difference":   style.MixBlendMode(style.BlendDifference),
		"mix-blend-mode: exclusion":    style.MixBlendMode(style.BlendExclusion),
		"mix-blend-mode: hue":          style.MixBlendMode(style.BlendHue),
		"mix-blend-mode: saturation":   style.MixBlendMode(style.BlendSaturation),
		"mix-blend-mode: color":        style.MixBlendMode(style.BlendColor),
		"mix-blend-mode: luminosity":   style.MixBlendMode(style.BlendLuminosity),
		"mix-blend-mode: plus-lighter": style.MixBlendMode(style.BlendPlusLighter),
		"mix-blend-mode: inherit":      style.MixBlendMode(style.Inherit),

		"isolation: auto":    style.Isolation(style.IsolationAuto),
		"isolation: isolate": style.Isolation(style.IsolationIsolate),
		"isolation: initial": style.Isolation(style.Initial),
	}
}

// paintedTextDeclarations are how the letters of a text are painted, by the text of
// each.
func paintedTextDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"-webkit-text-fill-color: rgb(241, 90, 43)": style.TextFillColor(style.RGB(241, 90, 43)),
		"-webkit-text-fill-color: transparent":      style.TextFillColor(style.Transparent),
		"-webkit-text-fill-color: currentcolor":     style.TextFillColor(style.CurrentColor),
		"-webkit-text-fill-color: inherit":          style.TextFillColor(style.Inherit),

		"-webkit-text-stroke-color: rgb(29, 29, 27)": style.TextStrokeColor(style.RGB(29, 29, 27)),
		"-webkit-text-stroke-color: currentcolor":    style.TextStrokeColor(style.CurrentColor),
		"-webkit-text-stroke-color: unset":           style.TextStrokeColor(style.Unset),

		"-webkit-text-stroke-width: 2px":    style.TextStrokeWidth(style.Px(2)),
		"-webkit-text-stroke-width: 0.1em":  style.TextStrokeWidth(style.Em(0.1)),
		"-webkit-text-stroke-width: thin":   style.TextStrokeWidth(style.BorderThin),
		"-webkit-text-stroke-width: medium": style.TextStrokeWidth(style.BorderMedium),
		"-webkit-text-stroke-width: thick":  style.TextStrokeWidth(style.BorderThick),
		"-webkit-text-stroke-width: revert": style.TextStrokeWidth(style.Revert),
	}
}

// shapedBoxDeclarations are the ratio of a box and where the items of a grid stand
// across their columns, by the text of each.
func shapedBoxDeclarations() map[string]style.Declaration {
	return map[string]style.Declaration{
		"aspect-ratio: auto":        style.AspectRatio(style.RatioAuto),
		"aspect-ratio: 16 / 9":      style.AspectRatio(style.RatioOf(16, 9)),
		"aspect-ratio: 1.5 / 1":     style.AspectRatio(style.RatioOf(1.5, 1)),
		"aspect-ratio: 0 / 1":       style.AspectRatio(style.RatioOf(0, 1)),
		"aspect-ratio: auto 16 / 9": style.AspectRatio(style.RatioOrOwn(16, 9)),
		"aspect-ratio: inherit":     style.AspectRatio(style.Inherit),

		"justify-items: normal":   style.JustifyItems(style.AlignNormal),
		"justify-items: stretch":  style.JustifyItems(style.AlignStretch),
		"justify-items: start":    style.JustifyItems(style.AlignStart),
		"justify-items: end":      style.JustifyItems(style.AlignEnd),
		"justify-items: center":   style.JustifyItems(style.AlignCenter),
		"justify-items: baseline": style.JustifyItems(style.AlignBaseline),
		"justify-items: inherit":  style.JustifyItems(style.Inherit),
	}
}

func TestHowAnElementIsBlendedAndClippedInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, layerDeclarations())
	saysAsWritten(t, blendDeclarations())
	saysAsWritten(t, paintedTextDeclarations())
	saysAsWritten(t, shapedBoxDeclarations())
}

// refusedBlending are values the types let these properties be given that CSS has no
// text for, by a text CSS refuses in their place.
func refusedBlending() map[string]style.Declaration {
	origins := style.Layered(style.BackgroundBorderBox, style.BackgroundText)
	blends := style.Layered(style.BlendNormal, style.BlendKind(17))
	infinite := float32(math.Inf(1))
	notANumber := float32(math.NaN())

	return map[string]style.Declaration{
		"background-origin: text":             style.BackgroundOrigin(style.BackgroundText),
		"background-origin: border-box, text": style.BackgroundOrigin(origins),
		"background-attachment: 3":            style.BackgroundAttachment(style.BackgroundAttachmentKind(3)),
		"background-blend-mode: plus-lighter": style.BackgroundBlendMode(style.BlendPlusLighter),
		"background-blend-mode: normal, 17":   style.BackgroundBlendMode(blends),
		"mix-blend-mode: 17":                  style.MixBlendMode(style.BlendKind(17)),
		"-webkit-text-stroke-width: 10%":      style.TextStrokeWidth(style.Percent(10)),
		"-webkit-text-stroke-width: -1px":     style.TextStrokeWidth(style.Px(-1)),
		"-webkit-text-stroke-width: auto":     style.TextStrokeWidth(style.Auto),
		"aspect-ratio: -16 / 9":               style.AspectRatio(style.RatioOf(-16, 9)),
		"aspect-ratio: auto 16 / -9":          style.AspectRatio(style.RatioOrOwn(16, -9)),
		"aspect-ratio: infinite / 9":          style.AspectRatio(style.RatioOf(infinite, 9)),
		"aspect-ratio: 16 / none":             style.AspectRatio(style.RatioOf(16, notANumber)),
		"justify-items: auto":                 style.JustifyItems(style.AlignAuto),
		"justify-items: space-between":        style.JustifyItems(style.AlignSpaceBetween),
		"justify-items: space-around":         style.JustifyItems(style.AlignSpaceAround),
		"justify-items: space-evenly":         style.JustifyItems(style.AlignSpaceEvenly),
	}
}

func TestASheetDropsFromGoTheBlendingATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedBlending() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}

// With no layer, or a zero BackgroundBox, each property has its initial value.
func TestABackgroundOfNoLayerHasTheInitialBox(t *testing.T) {
	t.Parallel()

	for text, declaration := range map[string]style.Declaration{
		"background-clip: border-box":     style.BackgroundClip(style.Layered[style.BackgroundBox]()),
		"background-origin: padding-box":  style.BackgroundOrigin(style.Layered[style.BackgroundBox]()),
		"background-attachment: scroll":   style.BackgroundAttachment(style.Layered[style.BackgroundAttachmentKind]()),
		"background-blend-mode: normal":   style.BackgroundBlendMode(style.Layered[style.BlendKind]()),
		"background-clip:  border-box":    style.BackgroundClip(style.BackgroundBox{}),
		"background-origin:  padding-box": style.BackgroundOrigin(style.BackgroundBox{}),
	} {
		said, err := css.RuleText(style.Rule(selector.Any(), declaration))

		require.NoError(t, err)
		assert.Equal(t, "* { "+strings.ReplaceAll(text, ":  ", ": ")+"; }", said)
	}
}
