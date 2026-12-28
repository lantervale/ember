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

func TestWhatAnElementHoldsStandsInItsMiddle(t *testing.T) {
	t.Parallel()
	small := func() *ui.Node {
		return html.Div(ui.Styled(
			style.Width(style.Px(40)),
			style.Height(style.Px(20)),
		))
	}
	left, right := small(), small()
	above, below := small(), small()
	size := style.Group{
		style.Width(style.Px(300)),
		style.Height(style.Px(200)),
	}
	row := html.Div(
		ui.Styled(size, style.CenterChildren()),
		left,
		right,
	)
	column := html.Div(
		ui.Styled(size, style.CenterChildren(), style.FlexDirection(style.FlexColumn)),
		above,
		below,
	)

	doc := usual.Document()
	doc.Body().Append(row)
	doc.Body().Append(column)
	doc.Layout(geom.V2(640, 480))

	middle := row.Box().Center()
	assert.Equal(t, middle, left.Box().Center().Add(geom.V2(20, 0)))
	assert.Equal(t, middle, right.Box().Center().Sub(geom.V2(20, 0)))

	middle = column.Box().Center()
	assert.Equal(t, middle, above.Box().Center().Add(geom.V2(0, 10)))
	assert.Equal(t, middle, below.Box().Center().Sub(geom.V2(0, 10)))
}
