package agent

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

func TestASizeAttributeReadsAsItsElementReadsIt(t *testing.T) {
	picture, table, line, drawing := dimension, tableDimension, lineWidth, svgLength

	tests := map[string]struct {
		read  func(value string) (style.Size, bool)
		value string
		want  style.Size
	}{
		"a number, whatever follows it":        {picture, " 7em", style.Px(7)},
		"a percentage":                         {picture, "12.5%;", style.Percent(12.5)},
		"a % after a space is not one":         {picture, "7 %", style.Px(7)},
		"no pixel for a picture":               {picture, "0", style.Px(0)},
		"a number that ends at its point":      {picture, "5.", style.Px(5)},
		"a table's":                            {table, "7", style.Px(7)},
		"a line of no pixel, a pixel":          {line, "0", style.Px(1)},
		"a line of less than one, a pixel":     {line, "0.5", style.Px(1)},
		"a line of a part of its container":    {line, "50%", style.Percent(50)},
		"a drawing's number":                   {drawing, "24", style.Px(24)},
		"a drawing's in the size of its text":  {drawing, "1.5EM", style.Em(1.5)},
		"a drawing's in that of the page":      {drawing, "2rem", style.Rem(2)},
		"a drawing's in points":                {drawing, "72pt", style.Px(96)},
		"a drawing's in inches":                {drawing, "1in", style.Px(96)},
		"a drawing's part of what contains it": {drawing, "100%", style.Percent(100)},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, given := test.read(test.value)

			assert.True(t, given)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestASizeAttributeThatIsNoSizeSaysNothing(t *testing.T) {
	tooLarge := strings.Repeat("9", 60)
	tests := map[string]struct {
		read   func(value string) (style.Size, bool)
		values []string
	}{
		"a picture": {dimension, []string{"", "auto", "-3", "+3", ".", "1.2.3", "%", tooLarge}},
		"a table":   {tableDimension, []string{"", "0", "0%", "0.0", "auto"}},
		"a line":    {lineWidth, []string{"", "0%", "auto"}},
		"a drawing": {svgLength, []string{"", "5.", "7vw", "7%x", "auto", "1e3", tooLarge}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			for _, value := range test.values {
				_, given := test.read(value)

				assert.False(t, given, "%q", value)
			}
		})
	}
}
