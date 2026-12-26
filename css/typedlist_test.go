package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestAMarkerWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"list-style-type: none":        style.ListStyleType(style.ListNone),
		"list-style-type: disc":        style.ListStyleType(style.ListDisc),
		"list-style-type: circle":      style.ListStyleType(style.ListCircle),
		"list-style-type: square":      style.ListStyleType(style.ListSquare),
		"list-style-type: decimal":     style.ListStyleType(style.ListDecimal),
		"list-style-type: lower-alpha": style.ListStyleType(style.ListLowerAlpha),
		"list-style-type: upper-alpha": style.ListStyleType(style.ListUpperAlpha),
		"list-style-type: lower-roman": style.ListStyleType(style.ListLowerRoman),
		"list-style-type: upper-roman": style.ListStyleType(style.ListUpperRoman),
		"list-style-type: thumbs":      style.ListStyleType(style.ListCounter("thumbs")),
		"list-style-type: inherit":     style.ListStyleType(style.Inherit),
	})
}

func TestAFontFamilyWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"font-family: Go":                        style.FontFamily("Go"),
		"font-family: monospace":                 style.FontFamily("monospace"),
		`font-family: "Go Mono", monospace`:      style.FontFamily([]string{"Go Mono", "monospace"}),
		`font-family: "1st \"Face\"", system-ui`: style.FontFamily([]string{`1st "Face"`, "system-ui"}),
		"font-family: inherit":                   style.FontFamily(style.Inherit),
	})
}

func TestASheetDropsAFontFamilyWithoutAName(t *testing.T) {
	t.Parallel()

	for name, families := range map[string][]string{
		"no family":        nil,
		"a family unnamed": {"Go", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), style.FontFamily(families)))

			require.Len(t, warns, 1)
			assert.Equal(t, `font-family does not take ""`, warns[0].Msg)
			assert.Empty(t, sheet.Rules[0].Declarations())
		})
	}
}
