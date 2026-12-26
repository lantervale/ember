//go:build chrome

package ui_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // the properties compared, a test table
var variableReaders = []string{
	"--gap",
	"--tone",
	"font-size",
	"margin-left",
	"padding-left",
	"color",
	"background-color",
}

// Chrome registers each variable with @property's own rules, so it settles by itself
// what the elements and the sheets say.
func TestVariablesSettleAsChromesProperties(t *testing.T) {
	gap := style.Custom("gap", style.Px(12))
	tone := style.Custom("tone", style.Hex("#ffce76"))
	read := []style.Setting{
		style.Width(style.Var(gap)),
		style.MarginLeft(style.Var(gap)),
		style.BackgroundColor(style.Var(tone)),
	}

	for name, c := range map[string]struct {
		outer, inner []style.Setting
		sheet        string
	}{
		"the first values":     {},
		"set above, in pixels": {outer: []style.Setting{style.Set(gap, style.Px(40))}},
		"set above, in em": {
			outer: []style.Setting{style.FontSize(style.Px(10)), style.Set(gap, style.Em(2))},
			inner: []style.Setting{style.FontSize(style.Px(30))},
		},
		"set above, in rem":     {outer: []style.Setting{style.Set(gap, style.Rem(2))}},
		"set above, in percent": {outer: []style.Setting{style.Set(gap, style.Percent(25))}},
		"a keyword":             {outer: []style.Setting{style.Set(gap, style.Auto)}},
		"below zero":            {outer: []style.Setting{style.Set(gap, style.Px(-5))}},
		"on the reader, in its em": {
			inner: []style.Setting{style.FontSize(style.Px(10)), style.Set(gap, style.Em(3))},
		},
		"a font size of its own em": {
			inner: []style.Setting{style.Set(gap, style.Em(2)), style.FontSize(style.Var(gap))},
		},
		"a font size of its own em, read in text": {
			inner: []style.Setting{style.Set(gap, style.Em(2))},
			sheet: ".inner { font-size: var(--gap) }",
		},
		"a font size of its own em, set in text": {
			inner: []style.Setting{style.FontSize(style.Var(gap))},
			sheet: ".inner { --gap: 2em }",
		},
		"a font size from above": {
			outer: []style.Setting{style.FontSize(style.Px(10)), style.Set(gap, style.Em(2))},
			inner: []style.Setting{style.FontSize(style.Var(gap))},
		},
		"a colour":              {outer: []style.Setting{style.Set(tone, style.Hex("#123456"))}},
		"a colour seen through": {outer: []style.Setting{style.Set(tone, style.RGBA(255, 0, 0, 0.4))}},
		"the current colour": {
			outer: []style.Setting{style.Color(style.Hex("#111111")), style.Set(tone, style.CurrentColor)},
			inner: []style.Setting{style.Color(style.Hex("#222222"))},
		},
		"set by a sheet": {sheet: ".outer { font-size: 10px; --gap: 2em; --tone: blue } .inner { font-size: 30px }"},
		"read by a sheet": {
			outer: []style.Setting{style.Set(gap, style.Px(40))},
			sheet: ".inner { padding-left: var(--gap) }",
		},
		"text of another kind": {
			outer: []style.Setting{style.Set(gap, style.Px(40))},
			sheet: ".inner { --gap: #ff0000; --tone: 3px }",
		},
		"keywords of the cascade": {
			outer: []style.Setting{style.Set(gap, style.Px(40)), style.Set(tone, style.Hex("#123456"))},
			sheet: ".inner { --gap: initial; --tone: unset }",
		},
		"a sum in a sheet": {sheet: ".outer { --gap: calc(10% + 1em) }"},
		"a style query": {
			outer: []style.Setting{style.Set(gap, style.Px(40))},
			sheet: ".inner { padding-left: 1px } @container style(--gap: 40px) { .inner { padding-left: 33px } }",
		},
		"before a flip": {
			sheet: ".outer { animation: flip 4s linear -1s both paused } " +
				"@keyframes flip { from { --gap: 60px } to { --gap: auto } }",
		},
		"after a flip": {
			sheet: ".outer { animation: flip 4s linear -3s both paused } " +
				"@keyframes flip { from { --gap: 60px } to { --gap: auto } }",
		},
		"in a move": {
			sheet: ".outer { animation: move 4s linear -1s both paused } " +
				"@keyframes move { from { --gap: 60px; --tone: #000000 } to { --gap: 20px; --tone: #ffffff } }",
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newVariablePage(css.CSS(c.sheet))
			ui.SetStyled(p.outer, append([]style.Setting{style.Width(style.Px(400))}, c.outer...)...)
			ui.SetStyled(p.inner, append(append([]style.Setting{}, read...), c.inner...)...)
			w := p.frames()
			w.RunFrames(2)

			styles, err := uichrome.Styles(p.doc, geom.V2(640, 400), append([]string{"width"}, variableReaders...))

			require.NoError(t, err)
			require.Len(t, styles, 4, "html, body and the two boxes")
			for i, n := range []*ui.Node{p.outer, p.inner} {
				for _, property := range variableReaders {
					assert.Equal(t, styles[i+2][property], inRGB(p.computed(n, property)), "%s of box %d", property, i)
				}
			}
			width, err := strconv.ParseFloat(strings.TrimSuffix(styles[3]["width"], "px"), 64)
			require.NoError(t, err)
			assert.InDelta(t, width, p.inner.Box().W, 0.01, "the inner box's width")
		})
	}
}

// inRGB is value, a colour's digits written as getComputedStyle does.
func inRGB(value string) string {
	if value == "transparent" {
		return "rgba(0, 0, 0, 0)"
	}

	var r, g, b, a uint8
	if n, _ := fmt.Sscanf(value, "#%02x%02x%02x%02x", &r, &g, &b, &a); n == 4 {
		return fmt.Sprintf("rgba(%d, %d, %d, %.3g)", r, g, b, float64(a)/255)
	}
	if n, _ := fmt.Sscanf(value, "#%02x%02x%02x", &r, &g, &b); n == 3 {
		return fmt.Sprintf("rgb(%d, %d, %d)", r, g, b)
	}

	return value
}
