package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestAGridWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()
	narrow := style.TrackOf(style.Px(118))
	content := style.TrackOf(style.MaxContent)
	share := style.Fr(1)
	shrinking := style.MinMax(style.Px(0), share)
	atMost := style.MinMax(style.MinContent, style.TrackOf(style.Px(200)))
	quarter := style.TrackOf(style.Percent(25))

	templates := map[string]style.TrackList{
		"none":                         style.NoTracks,
		"118px":                        style.Tracks(narrow),
		"118px 1.5fr":                  style.Tracks(narrow, style.Fr(1.5)),
		"max-content minmax(0px, 1fr)": style.Tracks(content, shrinking),
		"minmax(min-content, 200px)":   style.Tracks(atMost),
		"auto 25%":                     style.Tracks(style.TrackOf(style.Auto), quarter),
		"repeat(3, 1fr)":               style.Repeat(3, share),
		"repeat(2, 118px 1fr)":         style.Repeat(2, narrow, share),
		"repeat(auto-fill, 118px)":     style.AutoFill(narrow),
		"repeat(auto-fit, 118px)":      style.AutoFit(narrow),
	}
	declarations := map[string]style.Declaration{
		"grid-template-columns: inherit": style.GridTemplateColumns(style.Inherit),
		"grid-column-start: auto":        style.GridColumnStart(style.AutoLine),
		"grid-column-start: 1":           style.GridColumnStart(style.Line(1)),
		"grid-column-start: initial":     style.GridColumnStart(style.Initial),
		"grid-column-end: -1":            style.GridColumnEnd(style.Line(-1)),
		"grid-column-end: span 2":        style.GridColumnEnd(style.Span(2)),
	}
	for text, tracks := range templates {
		declarations["grid-template-columns: "+text] = style.GridTemplateColumns(tracks)
		declarations["grid-template-rows: "+text] = style.GridTemplateRows(tracks)
	}

	saysAsWritten(t, declarations)
}

// A sheet drops from Go the tracks it drops from a text, and keeps the others.
func TestASheetDropsTheTracksATextDoesNotTake(t *testing.T) {
	t.Parallel()
	share := style.Fr(1)
	nine := style.TrackOf(style.Px(9))
	negative := style.TrackOf(style.Px(-4))

	for text, tracks := range map[string]style.TrackList{
		"repeat(-1, 9px)":                     style.Repeat(-1, nine),
		"repeat(-2, 9px)":                     style.Repeat(-2, nine),
		"repeat(0, 1fr)":                      style.Repeat(0, share),
		"repeat(2, )":                         style.Repeat(2),
		"-1fr":                                style.Tracks(style.Fr(-1)),
		"0fr":                                 style.Tracks(style.Fr(0)),
		"-4px":                                style.Tracks(negative),
		"stretch":                             style.Tracks(style.TrackOf(style.Stretch)),
		"fit-content":                         style.Tracks(style.TrackOf(style.FitContent)),
		"minmax(-4px, 1fr)":                   style.Tracks(style.MinMax(style.Px(-4), share)),
		"minmax(9px, -4px)":                   style.Tracks(style.MinMax(style.Px(9), negative)),
		"minmax(1fr, 9px)":                    style.Tracks(style.MinMax(share.Min, nine)),
		"minmax(1fr, 2fr)":                    style.Tracks(style.MinMax(share.Min, style.Fr(2))),
		"repeat(auto-fill, 1fr)":              style.AutoFill(share),
		"repeat(auto-fill, auto)":             style.AutoFill(style.TrackOf(style.Auto)),
		"repeat(auto-fit, minmax(9px, 1fr))":  style.AutoFit(style.MinMax(style.Px(9), share)),
		"repeat(auto-fit, minmax(auto, 1fr))": style.AutoFit(style.MinMax(style.Auto, share)),
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, "grid-template-rows: "+text, style.GridTemplateRows(tracks))
		})
	}
}

func TestASheetDropsALineATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, line := range map[string]style.GridLine{
		"0":       style.Line(0),
		"-1":      style.Line(-1),
		"span 0":  style.Span(0),
		"span -1": style.Span(-1),
		"span 1":  style.Span(1),
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, "grid-column-start: "+text, style.GridColumnStart(line))
		})
	}
}

// assertKeptAsWritten holds a sheet to keep declaration when text is one CSS takes,
// and to drop it with a warning when it is not.
func assertKeptAsWritten(t *testing.T, text string, declaration style.Declaration) {
	t.Helper()
	written, _ := css.ParseInline(text)

	sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), declaration))

	kept := sheet.Rules[0].Declarations()
	assert.Len(t, kept, len(written), "as its text")
	assert.Len(t, warns, 1-len(kept))
}

func TestAnItemAcrossItsGridIsTheOneOfItsText(t *testing.T) {
	t.Parallel()
	written, warns := css.Parse("item.css", ".item { grid-column: 1 / -1 }")
	require.Empty(t, warns)
	across := style.GridColumn(style.Line(1), style.Line(-1))

	item, warns := cascade.SheetOf("item", style.Rule(selector.Class("item"), across))

	require.Empty(t, warns)
	assert.Equal(t, boxUnder(t, written), boxUnder(t, item))
	assert.NotEqual(t, boxUnder(t), boxUnder(t, item))
}
