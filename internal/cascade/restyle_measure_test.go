package cascade //nolint:testpackage // reads the matcher and the cascade of a Transitions

import (
	"fmt"
	"hash/fnv"
	"slices"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// StyleMeasure is what a page's elements ask of a restyle (decision
// 0285): how many longhands their rules set, in which groups, how many
// share one set of matched declarations, and their custom properties.
type StyleMeasure struct {
	Elements int
	// set are the longhands set on each element, in order.
	set []int
	// textShared, boxShared and lookShared count the elements no rule
	// sets a longhand of that group on: ones that could share the group.
	textShared, boxShared, lookShared int
	// sharedNow counts the elements whose style shares its parent's text
	// group once computed, and cached those the cache answered.
	sharedNow, cached int
	// matched counts the elements under each set of matched
	// declarations, and inherited those under each such set with the
	// same sets up to the root.
	matched, inherited map[uint64]int
	// customDecls are the custom properties the elements' rules set,
	// withCustom the elements whose rules set one, and vars the
	// properties their styles hold, inherited ones too.
	customDecls, withCustom, vars int
}

// MeasureStyles styles root under sheets as a browser's Document, then
// reads what each element's cascade sets.
func MeasureStyles(tb testing.TB, root *dom.Node, sheets []*rules.Sheet) StyleMeasure {
	tb.Helper()
	groups := longhandGroups(tb)
	tr := NewUsualTransitions()
	tr.BrowserSheets()
	tr.ScrollingViewport()
	tr.SetMedia(conditions.Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, sheets)

	m := StyleMeasure{matched: map[uint64]int{}, inherited: map[uint64]int{}, cached: tr.Cached()}
	var walk func(n *dom.Node, parent *computed.Computed, chain uint64)
	walk = func(n *dom.Node, parent *computed.Computed, chain uint64) {
		if n.IsText() {
			return
		}
		key, inherited := m.read(tr, n, parent, chain, groups)
		for _, c := range n.Children() {
			walk(c, dom.Data(n).Style, inherited)
		}
		_ = key
	}
	walk(root, initial, 0)

	return m
}

// read reads one element's cascade into m, and returns the key of its
// matched declarations and the key of those with its ancestors'.
func (m *StyleMeasure) read(tr *Transitions, n *dom.Node, parent *computed.Computed, chain uint64,
	groups map[string]styleGroup) (uint64, uint64) {
	m.Elements++
	var inline []rules.Declaration
	if src := dom.StyleText(n); src != "" {
		inline, _ = StyleReaderPlug.Declared(src, true)
	}
	tr.m.hints = appendHints(nil, n, tr.hintings, nil)
	list := tr.m.matched(n, tr.all, inline)
	casc := tr.m.cascade(list, parent)

	set := 0
	var text, box, look bool
	for i, d := range casc.longhands {
		if d == nil {
			continue
		}
		set++
		switch groups[properties.Order[i]] {
		case groupText:
			text = true
		case groupBox, groupFlex, groupGrid:
			box = true
		case groupLook:
			look = true
		case groupTop:
		}
	}
	m.set = append(m.set, set)
	if !text {
		m.textShared++
	}
	if !box {
		m.boxShared++
	}
	if !look {
		m.lookShared++
	}
	m.customDecls += len(casc.custom)
	if len(casc.custom) > 0 {
		m.withCustom++
	}
	m.vars += dom.Data(n).Style.Customs.Len()
	if dom.Data(n).Style.SharesText() {
		m.sharedNow++
	}

	key := matchedKey(list)
	m.matched[key]++
	h := fnv.New64a()
	fmt.Fprintf(h, "%d/%d", chain, key)
	inherited := h.Sum64()
	m.inherited[inherited]++

	return key, inherited
}

// matchedKey is one key for a set of matched declarations: the
// declarations themselves, in order, and whether each is inline.
func matchedKey(list []applied) uint64 {
	h := fnv.New64a()
	for _, a := range list {
		fmt.Fprintf(h, "%p%v;", a.Decl, a.Inline)
	}

	return h.Sum64()
}

// shared counts the elements under a key that another element is under
// too: those a cache keyed so would answer from one computation.
func shared(counts map[uint64]int) int {
	n := 0
	for _, c := range counts {
		if c > 1 {
			n += c - 1
		}
	}

	return n
}

// Report writes m as b's metrics.
func (m StyleMeasure) Report(b *testing.B) {
	b.Helper()
	n := float64(m.Elements)
	sorted := slices.Clone(m.set)
	slices.Sort(sorted)
	total := 0
	for _, s := range m.set {
		total += s
	}
	b.ReportMetric(n, "elements")
	b.ReportMetric(float64(total)/n, "set/elem")
	b.ReportMetric(float64(sorted[len(sorted)/2]), "set-p50")
	b.ReportMetric(float64(sorted[len(sorted)-1]), "set-max")
	b.ReportMetric(100*float64(m.textShared)/n, "%text-shareable")
	b.ReportMetric(100*float64(m.sharedNow)/n, "%text-shared")
	b.ReportMetric(100*float64(m.cached)/n, "%cached")
	b.ReportMetric(100*float64(m.boxShared)/n, "%box-shareable")
	b.ReportMetric(100*float64(m.lookShared)/n, "%look-shareable")
	b.ReportMetric(float64(len(m.matched)), "matched-sets")
	b.ReportMetric(100*float64(shared(m.matched))/n, "%same-matched")
	b.ReportMetric(100*float64(shared(m.inherited))/n, "%same-matched-and-inherited")
	b.ReportMetric(float64(m.customDecls)/n, "custom-decls/elem")
	b.ReportMetric(100*float64(m.withCustom)/n, "%with-custom-decls")
	b.ReportMetric(float64(m.vars)/n, "vars/elem")
}
