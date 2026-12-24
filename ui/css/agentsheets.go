//ember:token-free
package css

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/agent"
)

//nolint:gochecknoglobals // built once and shared by every Document
var (
	initial = initialStyle()

	userAgent = sync.OnceValue(func() *Sheet {
		return agentSheet(agent.RootFamily(), agent.Default())
	})
	// browserAgent is the sheet of a Document whose sheets are read as a
	// browser's.
	browserAgent = sync.OnceValue(func() *Sheet {
		return agentSheet(agent.RootFamily(), agent.Default(), agent.BrowserDefault())
	})
	// The sheets of a Document whose initial font-family is its own name no family
	// for the page, as Chrome's names none, so a page that names none draws in it.
	ownFamilyUserAgent = sync.OnceValue(func() *Sheet {
		return agentSheet(agent.Default())
	})
	ownFamilyBrowserAgent = sync.OnceValue(func() *Sheet {
		return agentSheet(agent.Default(), agent.BrowserDefault())
	})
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

// ownFamilyAgent is the sheet a Document whose initial font-family is its own
// starts from.
func ownFamilyAgent(browser bool) *Sheet {
	if browser {
		return ownFamilyBrowserAgent()
	}

	return ownFamilyUserAgent()
}

const agentName = "user-agent.css"

// agentSheet is the sheet of the runs of the default look, in their order, and of
// the attributes that style.
func agentSheet(runs ...[]agent.Part) *Sheet {
	sheet := &Sheet{Name: agentName, Hints: agent.Hints()}
	for _, part := range slices.Concat(runs...) {
		read, warns := agentPart(part)
		if len(warns) > 0 {
			panic(fmt.Sprint("css: the user-agent sheet: ", warns))
		}
		appendRules(sheet, read)
	}

	return sheet
}

func agentPart(part agent.Part) (*Sheet, []Warning) {
	if part.Text != "" {
		return Parse(agentName, part.Text)
	}

	return SheetOf(agentName, part.Rules...)
}

// appendRules puts the style rules of read after those of sheet, in the @media
// rules they stand in.
func appendRules(sheet, read *Sheet) {
	before := len(sheet.Media)
	for _, r := range read.Rules {
		media := make([]int, len(r.Media))
		for i, at := range r.Media {
			media[i] = before + at
		}
		r.Media = media
		sheet.Rules = append(sheet.Rules, r)
	}
	sheet.Media = append(sheet.Media, read.Media...)
}

// Default is the user-agent sheet as text: what every element looks like before
// the game's sheets. Export writes the same text into every page, so Chrome starts
// from it too.
func Default() string { return agentText(agent.RootFamily(), agent.Default()) }

// BrowserDefault follows Default in the user-agent sheet of a Document whose
// sheets are read as a browser's.
func BrowserDefault() string { return agentText(agent.BrowserDefault()) }

func agentText(runs ...[]agent.Part) string {
	var b strings.Builder
	for _, part := range slices.Concat(runs...) {
		b.WriteString(part.Text)
		for _, r := range part.Rules {
			text, err := RuleText(r)
			if err != nil {
				panic(fmt.Sprint("css: the user-agent sheet: ", err))
			}
			b.WriteString(text + "\n")
		}
	}

	return b.String()
}
