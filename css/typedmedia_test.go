package css_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/media"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func mediaConditions() map[string]media.Condition {
	narrow, dark := media.MaxWidth(880), media.Dark()

	return map[string]media.Condition{
		"(min-width: 880.5px)":                                      media.MinWidth(880.5),
		"(max-width: 880px)":                                        narrow,
		"(min-height: 600px)":                                       media.MinHeight(600),
		"(max-height: 600px)":                                       media.MaxHeight(600),
		"(prefers-color-scheme: dark)":                              dark,
		"(prefers-reduced-motion: reduce)":                          media.ReducedMotion(),
		"(forced-colors: active)":                                   media.ForcedColors(),
		"(pointer: coarse)":                                         media.CoarsePointer(),
		"(any-hover: hover)":                                        media.CanHover(),
		"(max-width: 880px) and (prefers-color-scheme: dark)":       media.All(narrow, dark),
		"(max-width: 880px) or (prefers-color-scheme: dark)":        media.Any(narrow, dark),
		"not (prefers-color-scheme: dark)":                          media.Not(dark),
		"not ((max-width: 880px) or (prefers-color-scheme: dark))":  media.Not(media.Any(narrow, dark)),
		"(not (prefers-color-scheme: dark)) and (max-width: 880px)": media.All(media.Not(dark), narrow),
		"((max-width: 880px) or (forced-colors: active)) and (min-height: 1px)": media.All(
			media.Any(narrow, media.ForcedColors()),
			media.MinHeight(1),
		),
		"(max-width: 880px) and (max-height: 880px)": media.All(
			media.All(narrow),
			media.Any(media.MaxHeight(880)),
		),
		"(min-width: 0px)":                              media.All(),
		"not (min-width: 0px)":                          media.Any(),
		"(max-width: 880px) and (not (min-width: 0px))": media.All(narrow, media.Any()),
		"(max-width: 880px) and (min-width: 0px)":       media.All(narrow, media.All()),
		"(max-width: calc(infinity * 1px))":             media.MaxWidth(math.Inf(1)),
	}
}

// A condition written in Go is written as the query that holds for the same media.
func TestAMediaConditionWrittenInGoHoldsWhereItsTextDoes(t *testing.T) {
	t.Parallel()
	mediums := []css.Media{
		{Width: 400, Height: 300},
		{Width: 880, Height: 600, Dark: true},
		{Width: 880.25, Height: 600.5},
		{Width: 881, Height: 900, Dark: true, ReducedMotion: true},
		{Width: 1200, Height: 0, ForcedColors: true},
	}

	for text, condition := range mediaConditions() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			rule := style.Rule(selector.Class("side"), style.Opacity(0)).When(condition)

			said, err := css.RuleText(rule)
			require.NoError(t, err)
			inText, warns := css.Parse("sheet", said)
			inGo, _ := cascade.SheetOf("sheet", rule)

			assert.Equal(t, "@media "+text+" { .side { opacity: 0; } }", said)
			assert.Empty(t, warns)
			assert.Equal(t, css.SheetText(inText), css.SheetText(inGo))
			for _, medium := range mediums {
				assert.Equal(t,
					conditions.MatchesMedium(inText.Media[0], medium),
					conditions.MatchesMedium(inGo.Media[0], medium),
					medium,
				)
			}
		})
	}
}

// A rule holds while its condition does, as the window changes.
func TestARuleHoldsWhileItsMediaConditionDoes(t *testing.T) {
	t.Parallel()
	side := selector.Class("side")
	sheet := style.Sheet("sheet",
		style.Rule(side, style.Width(style.Px(200))),
		style.Rule(side, style.Width(style.Px(50))).When(media.MaxWidth(880)),
		style.Rule(side, style.Height(style.Px(7))),
		style.Rule(side, style.Height(style.Px(9))).When(media.MaxWidth(880)).When(media.MaxHeight(600)),
	)
	box := html.Div(ui.Class("side"))
	doc := usual.Document(ui.Styles(sheet))
	doc.Body().Append(box)

	for _, c := range []struct{ viewport, want geom.Vec2 }{
		{geom.V2(1000, 500), geom.V2(200, 7)},
		{geom.V2(880, 700), geom.V2(50, 7)},
		{geom.V2(880, 600), geom.V2(50, 9)},
		{geom.V2(881, 600), geom.V2(200, 7)},
	} {
		doc.Layout(c.viewport)

		width, _ := css.ComputedValue(doc, box, "width")
		height, _ := css.ComputedValue(doc, box, "height")
		assert.Equal(t, pixelsWritten(c.want.X), width, c.viewport)
		assert.Equal(t, pixelsWritten(c.want.Y), height, c.viewport)
	}
	assert.Empty(t, doc.Warnings())
}

func pixelsWritten(length float32) string {
	return strconv.FormatFloat(float64(length), 'f', -1, 32) + "px"
}

// The inspector names the condition of a rule written in Go.
func TestAMatchedRuleWrittenInGoNamesItsMediaCondition(t *testing.T) {
	t.Parallel()
	narrow := media.MaxWidth(880)
	sheet := style.Sheet("sheet", style.Rule(selector.Class("side"), style.Opacity(0)).When(narrow))
	box := html.Div(ui.Class("side"))
	doc := usual.Document(ui.Styles(sheet))
	doc.Body().Append(box)
	doc.Layout(geom.V2(400, 300))

	var named []string
	for _, match := range css.MatchedRules(doc, box) {
		if match.Selector == ".side" {
			named = match.Media
		}
	}

	assert.Equal(t, []string{"(max-width: 880px)"}, named)
}

// A run of rules in a medium keeps it round the condition one of its rules has.
func TestARunsMediumStandsRoundARulesOwnCondition(t *testing.T) {
	t.Parallel()
	forced := conditions.Is(conditions.ForcedColors, "active")
	side := style.Rule(selector.Class("side"), style.Opacity(0))

	sheet, _ := cascade.SheetOfRuns("sheet", []rules.Run{
		{Rules: []rules.Rule{side.When(media.MaxWidth(1))}},
		{
			Media: conditions.NewList("(forced-colors: active)", conditions.NewQuery(&forced)),
			Rules: []rules.Rule{side, side.When(media.MaxWidth(2))},
		},
		{Rules: []rules.Rule{side}},
	})

	assert.Equal(t, `@media (max-width: 1px) { .side { opacity: 0; } }
@media (forced-colors: active) { .side { opacity: 0; } }
@media (forced-colors: active) { @media (max-width: 2px) { .side { opacity: 0; } } }
.side { opacity: 0; }
`, css.SheetText(sheet))
}
