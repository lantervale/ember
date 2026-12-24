//ember:token-free
package css

import (
	"fmt"
	"strings"
	"sync"

	"github.com/lantervale/ember/internal/computed"
)

//nolint:gochecknoglobals // the user agent sheet and initial style, built once and shared
var (
	agentOnce    sync.Once
	agentSheet   *Sheet
	browserOnce  sync.Once
	browserSheet *Sheet
	// ownFamilySheets are the two sheets of a Document whose initial family is
	// its own, plain and a browser's.
	ownFamilyOnce   [2]sync.Once
	ownFamilySheets [2]*Sheet
	initial         = initialStyle()
)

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
	c.OwnRare().BorderImage.Text = kwNone
	c.OwnRare().MaskBorder.Image.Text = kwNone
	return c
}

func userAgent() *Sheet {
	agentOnce.Do(func() {
		s, warns := Parse("user-agent.css", Default())
		if len(warns) > 0 {
			panic(fmt.Sprint("css: the user-agent sheet: ", warns))
		}
		s.Hints = defaultHints()
		agentSheet = s
	})
	return agentSheet
}

// rootFamily is the family the user-agent sheet gives html, ember's Go.
const rootFamily = `font-family: "Go", sans-serif; `

// ownFamilyAgent is the user-agent sheet of a Document whose initial
// font-family is its own: without rootFamily, as Chrome's names no
// family, so a page that names none draws in it.
func ownFamilyAgent(browser bool) *Sheet {
	i := 0
	text := Default()
	if browser {
		i = 1
		text += BrowserDefault()
	}
	ownFamilyOnce[i].Do(func() {
		text = strings.Replace(text, rootFamily, "", 1)
		s, warns := Parse("user-agent.css", text)
		if len(warns) > 0 {
			panic(fmt.Sprint("css: the user-agent sheet without its family: ", warns))
		}
		s.Hints = defaultHints()
		ownFamilySheets[i] = s
	})
	return ownFamilySheets[i]
}

// browserAgent is the user-agent sheet of a Document whose sheets are
// read as a browser's: Default, then BrowserDefault.
func browserAgent() *Sheet {
	browserOnce.Do(func() {
		s, warns := Parse("user-agent.css", Default()+BrowserDefault())
		if len(warns) > 0 {
			panic(fmt.Sprint("css: the browser's user-agent sheet: ", warns))
		}
		s.Hints = defaultHints()
		browserSheet = s
	})
	return browserSheet
}
