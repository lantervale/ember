package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uitest"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // made once, shared by the tests
var (
	placeholderInk = style.Custom("test-placeholder-ink", style.Hex("#008000"))

	fieldStyle = style.New(
		style.Color(style.Hex("#000000")),

		style.Placeholder(
			style.Color(style.Hex("#ff0000")),
		),
		style.When(
			style.Focused,
			style.Placeholder(style.Color(style.Var(placeholderInk))),
		),
	)
)

func fieldOf(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{ui.Type("text"), ui.Placeholder("Name")}

	return html.Input(append(own, args...)...)
}

func placeholderColor(t *testing.T, doc *ui.Document, field *ui.Node) string {
	t.Helper()
	doc.Layout(geom.V2(300, 200))
	value, known := css.ComputedPseudoValue(doc, field, "placeholder", "color")
	require.True(t, known)

	return value
}

func TestAStyleGivesAnEmptyFieldsTextItsOwn(t *testing.T) {
	t.Parallel()
	for how, given := range map[string]ui.Arg{
		"a base style": ui.BaseStyle(fieldStyle),
		"its own":      ui.Styled(fieldStyle),
	} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			field := fieldOf(given)
			doc := usual.Document()
			doc.Body().Append(field)

			assert.Equal(t, "#ff0000", placeholderColor(t, doc, field))
			value, _ := css.ComputedValue(doc, field, "color")
			assert.Equal(t, "#000000", value, "the field's own text")

			uitest.Pin(doc, field, dom.Focus)
			assert.Equal(t, "#008000", placeholderColor(t, doc, field), "focused")

			ui.SetStyled(field, style.Set(placeholderInk, style.Hex("#0000ff")))
			assert.Equal(t, "#0000ff", placeholderColor(t, doc, field), "its variable set")
		})
	}
}

func TestAPlaceholdersRuleStandsBetweenABaseStyleAndTheFieldsOwn(t *testing.T) {
	t.Parallel()
	based, own := fieldOf(ui.BaseStyle(fieldStyle)), fieldOf(ui.Styled(fieldStyle))
	doc := usual.Document(css.CSS(`::placeholder { color: #0000ff }`))
	doc.Body().Append(based, own)

	assert.Equal(t, "#0000ff", placeholderColor(t, doc, based), "a rule wins over a base style")
	assert.Equal(t, "#ff0000", placeholderColor(t, doc, own), "and loses to what the field alone is given")
}

func TestAPlaceholderFadesByItsOpacity(t *testing.T) {
	t.Parallel()
	faint := style.New(style.Placeholder(style.Color(style.Hex("#000000")), style.Opacity(0.5)))
	field := fieldOf(ui.BaseStyle(faint))
	doc := usual.Document()
	doc.Body().Append(field)
	doc.Layout(geom.V2(300, 200))

	computed := dom.Data(field).Style

	assert.True(t, computed.HasPlaceholder)
	assert.InDelta(t, 0.5, computed.PlaceholderColor.A, 0.01)
	assert.InDelta(t, 1, computed.Opacity, 0, "the field itself does not")
}

func TestASettingAPlaceholderDoesNotTakeIsRefusedWithAWarning(t *testing.T) {
	t.Parallel()
	wide := style.New(style.Placeholder(style.Width(style.Px(50))))
	field := fieldOf(ui.BaseStyle(wide))
	doc := usual.Document()
	doc.Body().Append(field)
	doc.Layout(geom.V2(300, 200))

	require.Len(t, doc.Warnings(), 1)
	assert.Contains(t, doc.Warnings()[0].Error(), "a placeholder does not take width")
	assert.Greater(t, doc.BorderBox(field).W, float32(60), "the field's width is its own")
}
