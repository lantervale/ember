//go:build chrome

package ui_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui/style"
)

// layoutUnit is a little over the 1/64 of a pixel Chrome rounds what it lays out to.
const layoutUnit = 0.016

// lengthsOf are the lengths of value, as many as it has: none for "none".
func lengthsOf(t *testing.T, value string) []float64 {
	t.Helper()
	if value == "none" {
		return nil
	}

	var lengths []float64
	for _, written := range strings.Fields(value) {
		length, err := strconv.ParseFloat(strings.TrimSuffix(written, "px"), 64)
		require.NoError(t, err)
		lengths = append(lengths, length)
	}

	return lengths
}

// Chrome is given the page's text, var() where a function's variable stands, and
// settles it by itself.
func TestValuesMadeOfAVariableSettleAsInChrome(t *testing.T) {
	gap := style.Custom("gap", style.Px(12))
	tone := style.Custom("tone", style.Hex("#ffce76"))
	columns := func(width style.Size) style.TrackList {
		return style.Tracks(style.MinMax(width, style.TrackOf(style.MaxContent)), style.Fr(1))
	}
	compared := []string{"height", "margin-left", "padding-left", "box-shadow"}
	laidOut := []string{"width", "grid-template-columns"}

	for name, c := range map[string]struct {
		outer []style.Setting
		sheet string
	}{
		"the first values":      {},
		"set above":             {outer: []style.Setting{style.Set(gap, style.Px(40)), style.Set(tone, style.RGB(9, 9, 9))}},
		"set above, in em":      {outer: []style.Setting{style.FontSize(style.Px(10)), style.Set(gap, style.Em(2))}},
		"set above, in percent": {outer: []style.Setting{style.Set(gap, style.Percent(25))}},
		"set by a sheet":        {sheet: ".outer { --gap: calc(10% + 1em); --tone: blue }"},
		"below zero":            {outer: []style.Setting{style.Set(gap, style.Px(-20))}},
		"a keyword":             {outer: []style.Setting{style.Set(gap, style.Auto)}},
		"a keyword of a sheet":  {sheet: ".outer { --gap: max-content }"},
	} {
		t.Run(name, func(t *testing.T) {
			set := append([]style.Setting{style.Width(style.Px(400))}, c.outer...)
			p := newVariablePage(
				sheetOf(
					style.Rule(outer(), set...),
					style.Rule(inner(),
						style.Display(style.DisplayGrid),
						style.Height(style.Sum(style.Em(1), style.Px(8))),
						style.MinHeight(style.Sum(style.Px(10), style.Px(-40))),
						style.PaddingLeft(style.VarInto(gap, plus8)),
						style.Width(style.Sum(style.Percent(50), style.Px(-40))),
						style.MarginLeft(style.VarInto(gap, plus8)),
						style.BoxShadow(style.VarInto(tone, ringIn)),
						style.GridTemplateColumns(style.VarInto(gap, columns)),
					),
				),
				css.CSS(c.sheet),
			)

			styles, err := uichrome.Styles(p.doc, geom.V2(640, 400), append(laidOut, compared...))

			require.NoError(t, err)
			require.Len(t, styles, 4, "html, body and the two boxes")
			for _, property := range compared {
				got := p.computed(p.inner, property)
				if colour, rest, shadow := strings.Cut(got, " "); shadow && property == "box-shadow" {
					got = inRGB(colour) + " " + rest
				}
				assert.Equal(t, styles[3][property], got, property)
			}

			width := lengthsOf(t, styles[3]["width"])
			require.Len(t, width, 1)
			assert.InDelta(t, width[0], p.doc.BorderBox(p.inner).W, layoutUnit, "width")

			tracks := lengthsOf(t, styles[3]["grid-template-columns"])
			ours := lengthsOf(t, p.computed(p.inner, "grid-template-columns"))
			require.Len(t, ours, len(tracks), "grid-template-columns")
			for i := range tracks {
				assert.InDelta(t, tracks[i], ours[i], layoutUnit, "column %d", i)
			}
		})
	}
}
