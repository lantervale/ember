package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestMarginTrimReadsBackInTheFewestWords(t *testing.T) {
	t.Parallel()

	for written, want := range map[string]string{
		"none":                  "none",
		"block":                 "block",
		"block-start":           "block-start",
		"Block-End":             "block-end",
		"block-start block-end": "block",
		"block-end block-start": "block",
	} {
		div := html.Div(css.Style("margin-trim: " + written))
		d := usual.Document()
		d.Body().Append(div)
		d.Layout(geom.V2(100, 100))

		got, _ := css.ComputedValue(d, div, "margin-trim")
		assert.Equal(t, want, got, written)
	}
}

func TestMarginTrimRefusesTheInlineEdgesAndAnEdgeTwice(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"auto", "left", "inline", "inline-start", "block inline", "none block",
		"block block", "block-start block-start", "block-start block-end block", "block 10px",
	} {
		_, warnings := css.Parse("t.css", "div { margin-trim: "+value+"; }")
		assert.NotEmpty(t, warnings, value)
	}
}
