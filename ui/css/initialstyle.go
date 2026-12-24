//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

//nolint:gochecknoglobals // built once and shared by every Document
var initial = initialStyle()

// initialStyle is style.Initial with the initial values it leaves out:
// border widths are medium, used only under a border-style (finish),
// outline-width is medium whatever outline-style says, as in Chrome,
// corners are 0, the transform and object origins are percentages, and
// the gap rules' insets 0px.
func initialStyle() *computed.Computed {
	c := computed.Initial()
	c.Border = computed.Sides[float32]{Top: 3, Right: 3, Bottom: 3, Left: 3}
	c.BorderWidth = c.Border
	c.OutlineWidth = 3
	c.ColumnRuleWidth = 3
	c.RowRuleWidth = 3
	c.OwnGrid().Lanes.Normal = true
	c.OwnGrid().FitTolerance.Normal = true
	zero := computed.Size[computed.Length]{Width: computed.Px(0), Height: computed.Px(0)}
	c.Radius = computed.Corners[computed.Size[computed.Length]]{TopLeft: zero, TopRight: zero, BottomRight: zero,
		BottomLeft: zero}
	half := computed.Length{Kind: computed.Fixed, Percent: 50, IsPercent: true}
	c.TransformOrigin = computed.Size[computed.Length]{Width: half, Height: half}
	c.PerspectiveOrigin = c.TransformOrigin
	c.AccentAuto, c.CaretAuto = true, true
	c.ObjectPosition = computed.BackgroundPosition{X: half, Y: half}
	c.CornerShapes = computed.Corners[float32]{TopLeft: 1, TopRight: 1, BottomRight: 1, BottomLeft: 1}
	noInset := computed.RuleInset{Length: computed.Px(0)}
	insets := computed.RuleInsets{CapStart: noInset, CapEnd: noInset, JunctionStart: noInset, JunctionEnd: noInset}
	c.ColumnRuleInsets = insets
	c.RowRuleInsets = insets
	c.OwnRare().BorderImage.Text = computed.WordNone
	c.OwnRare().MaskBorder.Image.Text = computed.WordNone
	return c
}
