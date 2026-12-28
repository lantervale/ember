package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

func TestABorderImageHasFourWidthsAndOutsetsAtMost(t *testing.T) {
	t.Parallel()
	declarations := map[string]bool{
		"border-image: 1 / 1 2 3 4":                              true,
		"border-image: 1 / 1 2 3 4 / 1 2 3 4":                    true,
		"border-image: 1 fill / / 1 2 3 4":                       true,
		"border-image: 1 / 1 2 3 4 5":                            false,
		"border-image: 1 2% 3 4% / 1 2 3 4 5 / 2":                false,
		"border-image: 1 2% 3 4% fill / / 1 2 3 4 5":             false,
		"-webkit-mask-box-image: url(a.png) 1 / 1 2 3 4 5":       false,
		"-webkit-mask-box-image: url(a.png) 1 / 1px 2px 3px":     true,
		"border-image: linear-gradient(#000, #fff) 10 round":     true,
		"-webkit-mask-box-image: linear-gradient(#000, #fff) 10": false,
	}

	for text, accepted := range declarations {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			sheet, _ := css.Parse("a.css", "p { "+text+" }", css.Browser())

			assert.Equal(t, accepted, len(sheet.Rules) == 1 && len(sheet.Rules[0].Declarations()) == 1)
		})
	}
}
