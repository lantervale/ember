package css //nolint:testpackage // reads the styles a Transitions leaves on the tree

import (
	"os"
	"reflect"
	"testing"
	"unsafe"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/testpages"
)

// retainedMeasure is what a page's elements keep for their styles once a
// whole restyle is done (decision 0285, the memory target): the distinct
// styles the tree holds, how many own a block of groups, which slots of
// those blocks go unused (a text group shared with the parent, a group
// equal to the initial one), and the custom property maps.
type retainedMeasure struct {
	elements, pseudos int
	// holders counts the elements (and pseudo-elements) holding each
	// distinct style.
	holders map[*computed.Computed]int
	// owned counts the distinct styles made in a block of their own,
	// textShared those of them whose text group is another's (the rest
	// made one), and rareOwned, flexOwned and gridOwned those with a rare
	// look, a flex group and a grid group of their own.
	owned, textShared, rareOwned, flexOwned, gridOwned int
	// initialGroup counts, by group, the owned styles whose group equals
	// the initial style's: a slot a shared group could stand for.
	initialGroup map[string]int
	// varsMaps counts the entries of each distinct Customs.
	varsMaps map[*computed.Identity]int
}

// Sizes of a style's parts, in bytes.
//
//nolint:gochecknoglobals // sizes, read only
var (
	headerSize = reflect.TypeOf((*computed.Computed)(nil)).Elem().Size()
	groupSizes = map[string]uintptr{
		"box": unsafe.Sizeof(computed.Box{}), "flex": unsafe.Sizeof(computed.Flex{}), "grid": unsafe.Sizeof(computed.Grid{}),
		"text": unsafe.Sizeof(computed.Text{}), "look": unsafe.Sizeof(computed.Look{}),
	}
	blockSize = headerSize + groupSizes["box"] + groupSizes["look"]
	rareSize  = reflect.TypeOf((*computed.Rare)(nil)).Elem().Size()
)

// varsEntryBytes is what one entry of a custom property map costs,
// roughly: the key and value string headers and the map's own slot;
// the texts themselves are the declarations' (customText).
const varsEntryBytes = 40

// measureRetained styles root under sheets as a browser's Document, then
// reads what the tree keeps.
func measureRetained(tb testing.TB, root *dom.Node, sheets []*Sheet) retainedMeasure {
	tb.Helper()
	tr := NewTransitions()
	tr.BrowserSheets()
	tr.ScrollingViewport()
	tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, sheets)

	m := retainedMeasure{holders: map[*computed.Computed]int{}, initialGroup: map[string]int{},
		varsMaps: map[*computed.Identity]int{}}
	first := cascade.Resolve(cascade.Element{})
	dom.Walk(root, func(n *dom.Node) bool {
		if n.IsText() {
			return true
		}
		m.elements++
		data := dom.Data(n)
		m.hold(data.Style, first)
		for _, g := range []*dom.Node{data.Before, data.After, data.Backdrop()} {
			if g != nil {
				m.pseudos++
				m.hold(dom.Data(g).Style, first)
			}
		}
		if data.Marker() != nil {
			m.pseudos++
			m.hold(data.Marker(), first)
		}
		return true
	})

	return m
}

// hold counts s as held once more; the first time, reads what it owns
// against first, the style of an element that declares nothing.
func (m *retainedMeasure) hold(s *computed.Computed, first *computed.Computed) {
	if s == nil {
		return
	}
	m.holders[s]++
	if m.holders[s] > 1 {
		return
	}
	if s.Customs.Identity() != nil {
		m.varsMaps[s.Customs.Identity()] = s.Customs.Len()
	}
	if !s.Owned() {
		return
	}
	m.owned++
	if s.OwnsRare() {
		m.rareOwned++
	}
	if s.OwnsFlex() {
		m.flexOwned++
	}
	if s.OwnsGrid() {
		m.gridOwned++
	}
	if s.SharesText() {
		m.textShared++
	} else if s.Text.Equal(first.Text) {
		m.initialGroup["text"]++
	}
	for name, same := range map[string]bool{
		"box":  reflect.DeepEqual(s.Box, first.Box),
		"flex": reflect.DeepEqual(s.Flex, first.Flex),
		"grid": reflect.DeepEqual(s.Grid, first.Grid),
		"look": reflect.DeepEqual(s.Look, first.Look),
	} {
		if same {
			m.initialGroup[name]++
		}
	}
}

// retainedBytes is what the styles keep, by part: the blocks, the
// headers alone, the custom property maps, and what of the blocks goes
// unused.
type retainedBytes struct {
	blocks, headers, vars, unused uintptr
}

func (m retainedMeasure) bytes() retainedBytes {
	var b retainedBytes
	b.blocks = uintptr(m.owned)*blockSize + uintptr(m.rareOwned)*rareSize +
		uintptr(m.owned-m.textShared)*groupSizes["text"] +
		uintptr(m.flexOwned)*groupSizes["flex"] + uintptr(m.gridOwned)*groupSizes["grid"]
	b.headers = uintptr(len(m.holders)-m.owned) * headerSize
	for _, n := range m.varsMaps {
		b.vars += 48 + uintptr(n)*varsEntryBytes
	}
	for name, n := range m.initialGroup {
		b.unused += uintptr(n) * groupSizes[name]
	}

	return b
}

// report writes m as b's metrics.
func (m retainedMeasure) report(b *testing.B) {
	b.Helper()
	n := float64(m.elements)
	bytes := m.bytes()
	shared := 0
	for _, holders := range m.holders {
		if holders > 1 {
			shared += holders
		}
	}
	b.ReportMetric(n, "elements")
	b.ReportMetric(float64(m.pseudos), "pseudo-elements")
	b.ReportMetric(float64(len(m.holders)), "styles")
	b.ReportMetric(float64(m.owned), "blocks")
	b.ReportMetric(100*float64(shared)/(n+float64(m.pseudos)), "%holding-a-shared-style")
	b.ReportMetric(float64(bytes.blocks+bytes.headers+bytes.vars)/n, "bytes/elem")
	b.ReportMetric(float64(bytes.blocks)/n, "block-bytes/elem")
	b.ReportMetric(float64(bytes.vars)/n, "vars-bytes/elem")
	b.ReportMetric(float64(len(m.varsMaps)), "vars-maps")
	b.ReportMetric(100*float64(bytes.unused)/float64(bytes.blocks), "%block-unused")
	b.ReportMetric(100*float64(m.owned-m.textShared)/float64(m.owned), "%text-owned")
	b.ReportMetric(100*float64(m.rareOwned)/float64(m.owned), "%rare-look-owned")
	b.ReportMetric(100*float64(m.flexOwned)/float64(m.owned), "%flex-owned")
	b.ReportMetric(100*float64(m.gridOwned)/float64(m.owned), "%grid-owned")
	for _, g := range []string{"text", "box", "flex", "grid", "look"} {
		b.ReportMetric(100*float64(m.initialGroup[g])/float64(m.owned), "%"+g+"-initial")
	}
}

// BenchmarkRetainedArticle measures what the article page keeps for its
// styles; its metrics, not its time, are the point.
func BenchmarkRetainedArticle(b *testing.B) {
	page, sheet := testpages.Article(60)
	root, _ := testpages.Built(b, page)
	s, warns := Parse("article.css", sheet)
	if len(warns) > 0 {
		b.Fatal(warnings(warns))
	}

	var m retainedMeasure
	for b.Loop() {
		m = measureRetained(b, root, []*Sheet{s})
	}

	m.report(b)
}

// BenchmarkRetainedPage measures the saved page EMBER_BENCH_PAGE names;
// skipped without it.
func BenchmarkRetainedPage(b *testing.B) {
	path := os.Getenv("EMBER_BENCH_PAGE")
	if path == "" {
		b.Skip("EMBER_BENCH_PAGE names no saved page")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	root, sheets := pageOf(b, string(src))

	var m retainedMeasure
	for b.Loop() {
		m = measureRetained(b, root, sheets)
	}

	m.report(b)
}

// pageOf is src, an HTML page, built, with the sheets of its style elements.
func pageOf(tb testing.TB, src string) (*dom.Node, []*Sheet) {
	tb.Helper()
	root, texts := testpages.Built(tb, src)
	var sheets []*Sheet
	for _, text := range texts {
		sheet, _ := Parse("page.css", text)
		sheets = append(sheets, sheet)
	}

	return root, sheets
}
