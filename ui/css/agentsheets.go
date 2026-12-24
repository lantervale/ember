//ember:token-free
package css

import (
	"fmt"
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/internal/agent"
)

//nolint:gochecknoglobals // built once and shared by every Document
var (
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

//nolint:gochecknoinits // the default look is asked through a plug (decision 0299)
func init() {
	cascade.DefaultLookPlug = agentLook
}

// agentLook is the default look of ui/internal/agent.
func agentLook(browser, ownFamily bool) *rules.Sheet {
	switch {
	case ownFamily:
		return ownFamilyAgent(browser)
	case browser:
		return browserAgent()
	}

	return userAgent()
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

// agentPart is the sheet of part alone, its rules in its @media.
func agentPart(part agent.Part) (*Sheet, []rules.Warning) {
	sheet, warns := cascade.SheetOf(agentName, part.Rules...)
	if part.Media != nil {
		sheet.Media = append(sheet.Media, part.Media)
		for i := range sheet.Rules {
			sheet.Rules[i].Media = []int{len(sheet.Media) - 1}
		}
	}

	return sheet, warns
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
