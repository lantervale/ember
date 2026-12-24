package cascade //nolint:testpackage // reads the initial style

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The initial style, whose text group the root starts from, is never
// written.
func TestTheInitialStyleIsNeverWritten(t *testing.T) {
	text := style.Rule(
		selector.Tag("html"),
		style.Color(style.Hex("#36c")),
		style.FontSize(style.Px(20)),
		style.FontWeight(style.WeightBold),
		style.FontFamily("monospace"),
		style.TextAlign(style.TextAlignCenter),
		style.WhiteSpace(style.WhiteSpacePre),
	)
	boxes := style.Rule(
		selector.Tag("div"),
		style.Border(style.Px(2), style.BorderSolid, style.CurrentColor),
		style.Outline(style.Px(1), style.OutlineSolid, style.Hex("#d33")),
		style.Margin(style.Em(1)),
		style.Padding(style.Px(4)),
		style.Width(style.Px(100)),
		style.Opacity(0.5),
		style.BackgroundColor(style.Hex("#f8f9fa")),
	)
	put := style.Rule(
		selector.Tag("span"),
		style.Color(style.Initial),
		style.FontSize(style.Initial),
		style.FontWeight(style.Unset),
		style.Float(style.FloatRight),
	)
	sheet, warns := SheetOf("page", text, boxes, put)
	require.Empty(t, warns)
	root := page(with(el(dom.Div, ""), el(dom.Span, "")), el(dom.Span, ""))
	styles := NewTransitions()

	styles.Compute(root, []*rules.Sheet{sheet})

	assert.Empty(t, differing(initialStyle(), initial))
}
