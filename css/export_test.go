package css

import (
	"maps"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/agent"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/counterstyles"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui"
)

// What the chrome suite (package css_test) asks Chrome about.

// LookInGo is the default look of a page read as a browser's.
func LookInGo() *Sheet { return wholeLook(true, false) }

// Default is the look every Document starts from, as text.
func Default() string { return agentText(agent.RootFamily(), agent.Default()) }

// BrowserDefault is what follows Default for a page read as a browser's, as text.
func BrowserDefault() string { return agentText(agent.BrowserDefault()) }

func agentText(runs ...[]rules.Run) string {
	var written strings.Builder
	for _, part := range slices.Concat(runs...) {
		text, err := RulesText(part.Media, part.Rules)
		if err != nil {
			panic(err)
		}
		written.WriteString(text)
	}

	return written.String()
}

// WebkitTable is -webkit-'s property tables: the plain property each
// name is read as, and why each of Chrome's own stays as written.
func WebkitTable() (map[string]string, map[string]string) {
	plain := map[string]string{}
	for _, name := range webkit.same {
		plain[name] = name
	}
	for name, as := range webkit.renamed {
		plain[name] = as
	}
	own := maps.Clone(webkit.own)
	maps.Copy(own, webkit.legacy)
	return plain, own
}

// WebkitValues are the -webkit- values read as a plain one.
func WebkitValues() map[string]string { return webkit.values }

// VendorPrefixes are the prefixes with a table.
func VendorPrefixes() []string {
	var out []string
	for _, v := range vendors {
		out = append(out, v.prefix)
	}
	return out
}

// MediaCase is a media query and Chrome's answer to it in ChromeViewport.
type MediaCase struct {
	Query string
	Want  bool
}

// MediaCases are the queries of TestMediaQueriesAreAnsweredAsChromeAnswers.
func MediaCases() []MediaCase {
	var out []MediaCase
	for _, c := range mediaCases {
		out = append(out, MediaCase{c.query, c.want})
	}
	return out
}

// MachineMediaQueries are the queries of
// TestWhatChromeAsksTheMachineFollowsTheMedium.
func MachineMediaQueries() []string { return machineQueries }

// MachineMedium is a medium of
// TestWhatChromeAsksTheMachineFollowsTheMedium and the queries that hold
// for it.
type MachineMedium struct {
	Media   Media
	Holding []string
}

// MachineMedia are the media of
// TestWhatChromeAsksTheMachineFollowsTheMedium.
func MachineMedia() []MachineMedium {
	var out []MachineMedium
	for _, m := range machineMedia {
		out = append(out, MachineMedium{m.m, m.holding})
	}
	return out
}

// ChromeViewport is the viewport MediaCases were answered in.
func ChromeViewport() Media { return chromeViewport }

// Supported answers an @supports condition as a sheet read as a
// browser's does.
func Supported(cond string) bool { return undeclared().supported(componentsOf(cond)) }

// PseudoElement is one pseudo-element of the table, as a selector with
// an argument where it takes one, and whether ui refuses it.
type PseudoElement struct {
	Selector string
	Refused  bool
}

// PseudoElements are the pseudo-elements of the table.
func PseudoElements() []PseudoElement {
	var out []PseudoElement
	for name, pe := range properties.PseudoElements {
		sel := "::" + name
		if pe.Form == properties.FormFunction {
			arg := "x"
			switch name {
			case "slotted":
				arg = "*"
			case "scroll-button":
				arg = "left"
			case "picker":
				arg = "select"
			}
			sel += "(" + arg + ")"
		}
		out = append(out, PseudoElement{sel, pe.Status == properties.PseudoRefused})
	}
	return out
}

// ClipPathCSS is c as Chrome's getComputedStyle writes it.
func ClipPathCSS(c computed.ClipPath) string { return clipPathValue(c) }

// ClipCSS is c as Chrome's getComputedStyle writes clip.
func ClipCSS(c computed.ClipRect) string { return clipRectValue(c) }

// Represent is n written in the predefined counter style name, or in
// its fallback.
func Represent(name string, n int) string { return counterstyles.Predefined().Represent(name, n) }

// SelectorText is s as CSSOM writes it.
func SelectorText(s Selector) string { return selectorWritten(s) }

// DeclarationText is declarationText, for the tests against Chrome.
func DeclarationText(d *Declaration) string { return declarationText(d) }

// EasingText is e in CSS.
func EasingText(e computed.Easing) string { return easingText(e) }

// StyleOn is the style of n, worked out where n stands in a hidden part, which keeps none.
func StyleOn(d *ui.Document, n *ui.Node) *computed.Computed {
	return door.Inside(d).Styled(n).Style()
}
