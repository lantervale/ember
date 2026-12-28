package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

func TestARowOrAColumnCollapsedAfterALayoutGivesItsRoomBack(t *testing.T) {
	const side = 100
	cell := func() *ui.Node {
		return html.Td(ui.Styled(
			style.Width(style.Px(side)),
			style.Height(style.Px(side)),
			style.Padding(style.Px(0)),
		))
	}
	row, column := html.Tr(cell(), cell()), html.Col()
	table := html.Table(
		ui.Styled(style.BorderSpacing(style.Px(0))),
		html.Colgroup(column, html.Col()),
		html.Tbody(row, html.Tr(cell(), cell())),
	)
	tests := map[string]struct {
		part     *ui.Node
		narrowed geom.Vec2
	}{
		"a row":    {row, geom.V2(2*side, side)},
		"a column": {column, geom.V2(side, 2*side)},
	}
	doc := usual.Document()
	doc.Body().Append(table)
	size := func() geom.Vec2 {
		doc.Layout(geom.V2(800, 600))
		box := doc.BorderBox(table)

		return geom.V2(box.W, box.H)
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, geom.V2(2*side, 2*side), size())

			ui.SetStyled(tt.part, style.Visibility(style.VisibilityCollapse))
			assert.Equal(t, tt.narrowed, size())

			ui.SetStyled(tt.part, style.Visibility(style.VisibilityVisible))
			assert.Equal(t, geom.V2(2*side, 2*side), size())
		})
	}
}
