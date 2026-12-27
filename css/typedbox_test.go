package css_test

import (
	"testing"

	"github.com/lantervale/ember/ui/style"
)

func TestABoxWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"box-sizing: border-box":  style.BoxSizing(style.BorderBox),
		"box-sizing: content-box": style.BoxSizing(style.ContentBox),
		"max-width: none":         style.MaxWidth(style.NoLimit),
		"max-width: 100%":         style.MaxWidth(style.Percent(100)),
		"max-height: 580px":       style.MaxHeight(style.Px(580)),
		"max-height: min-content": style.MaxHeight(style.MinContent),
		"max-height: inherit":     style.MaxHeight(style.Inherit),
		"overflow-x: visible":     style.OverflowX(style.OverflowVisible),
		"overflow-x: hidden":      style.OverflowX(style.OverflowHidden),
		"overflow-x: clip":        style.OverflowX(style.OverflowClip),
		"overflow-y: scroll":      style.OverflowY(style.OverflowScroll),
		"overflow-y: auto":        style.OverflowY(style.OverflowAuto),
		"overflow-y: inherit":     style.OverflowY(style.Inherit),
	})
}

func TestHowAnElementIsDrawnWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"visibility: visible":        style.Visibility(style.VisibilityVisible),
		"visibility: hidden":         style.Visibility(style.VisibilityHidden),
		"visibility: collapse":       style.Visibility(style.VisibilityCollapse),
		"visibility: inherit":        style.Visibility(style.Inherit),
		"z-index: auto":              style.ZIndex(style.ZIndexAuto),
		"z-index: 200":               style.ZIndex(200),
		"z-index: -1":                style.ZIndex(-1),
		"z-index: 0":                 style.ZIndex(0),
		"z-index: initial":           style.ZIndex(style.Initial),
		"opacity: 0":                 style.Opacity(0),
		"opacity: 0.35":              style.Opacity(0.35),
		"opacity: 1":                 style.Opacity(1),
		"opacity: unset":             style.Opacity(style.Unset),
		"caret-color: currentcolor":  style.CaretColor(style.CurrentColor),
		"caret-color: rgb(1, 2, 3)":  style.CaretColor(style.RGB(1, 2, 3)),
		"caret-color: initial":       style.CaretColor(style.Initial),
		"color-scheme: normal":       style.ColorScheme(style.ColorSchemeNormal),
		"color-scheme: light":        style.ColorScheme(style.ColorSchemeLight),
		"color-scheme: dark":         style.ColorScheme(style.ColorSchemeDark),
		"color-scheme: light dark":   style.ColorScheme(style.ColorSchemeLight | style.ColorSchemeDark),
		"color-scheme: only dark":    style.ColorScheme(style.ColorSchemeOnly | style.ColorSchemeDark),
		"color-scheme: revert-layer": style.ColorScheme(style.RevertLayer),
	})
}

func TestALineOfTextWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"font-style: normal":        style.FontStyle(style.FontStyleNormal),
		"font-style: italic":        style.FontStyle(style.FontStyleItalic),
		"font-style: oblique":       style.FontStyle(style.FontStyleOblique),
		"font-style: inherit":       style.FontStyle(style.Inherit),
		"text-overflow: clip":       style.TextOverflow(style.TextOverflowClip),
		"text-overflow: ellipsis":   style.TextOverflow(style.TextOverflowEllipsis),
		"text-overflow: initial":    style.TextOverflow(style.Initial),
		"overflow-wrap: normal":     style.OverflowWrap(style.OverflowWrapNormal),
		"overflow-wrap: break-word": style.OverflowWrap(style.OverflowWrapBreakWord),
		"overflow-wrap: anywhere":   style.OverflowWrap(style.OverflowWrapAnywhere),
		"overflow-wrap: inherit":    style.OverflowWrap(style.Inherit),
	})
}
