package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func TestALogicalPropertysComputedValueIsItsPhysicalOnes(t *testing.T) {
	doc, one, _ := inspected(t)
	vertical := html.Div(css.Style("writing-mode: vertical-rl; direction: rtl; margin-top: 6px; width: 30px"))
	doc.Body().Append(vertical)

	cases := []struct {
		node              *ui.Node
		logical, physical string
	}{
		{one, "inline-size", "width"},
		{one, "padding-inline-start", "padding-left"},
		{one, "margin-block-start", "margin-top"},
		{one, "border-block-start-color", "border-top-color"},
		{vertical, "margin-inline-end", "margin-top"},
		{vertical, "block-size", "width"},
	}
	for _, c := range cases {
		got, ok := css.ComputedValue(doc, c.node, c.logical)
		want, _ := css.ComputedValue(doc, c.node, c.physical)

		assert.True(t, ok, c.logical)
		assert.NotEmpty(t, want, c.physical)
		assert.Equal(t, want, got, c.logical)
	}
}
