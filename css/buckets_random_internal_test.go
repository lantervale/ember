package css

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// The cascade files a sheet's selectors in buckets by what their subject
// asks (decision 0316), and an element tries the buckets it can match. A
// random page under random sheets must get every style the flat list
// gives it, the selectors tried whatever their bucket: the buckets may
// leave a selector out only where it cannot match. The test runs alone:
// FlatBuckets is the package's switch, and a parallel test making its
// indexes meanwhile would make them flat.
func TestARandomPageIsStyledAlikeWhateverTheBuckets(t *testing.T) {
	const rounds = 300
	for seed := range uint64(rounds) {
		r := rand.New(rand.NewPCG(seed, 5))
		sheet := randomBucketSheet(r)
		tree := func() *dom.Node { return randomBucketTree(rand.New(rand.NewPCG(seed, 9))) }

		bucketed := styledUnder(t, sheet, tree())
		restore := cascade.FlatBuckets()
		flat := styledUnder(t, sheet, tree())
		restore()

		got, want := elements(bucketed), elements(flat)
		for i := range want {
			if !dom.Data(got[i]).Style.Equal(dom.Data(want[i]).Style) {
				t.Fatalf("seed %d: %s#%s is styled otherwise than the flat list styles it\n%s",
					seed, got[i].TagName(), got[i].ID(), sheet)
			}
			if !pseudoStyle(dom.Data(got[i]).Before).Equal(pseudoStyle(dom.Data(want[i]).Before)) {
				t.Fatalf("seed %d: %s#%s::before is styled otherwise than the flat list styles it\n%s",
					seed, got[i].TagName(), got[i].ID(), sheet)
			}
		}
	}
}

// styledUnder computes root under src, parsed now so that its index is
// made as the buckets stand.
func styledUnder(t *testing.T, src string, root *dom.Node) *dom.Node {
	t.Helper()
	s, warns := Parse("t.css", src, Browser())
	if len(warns) > 0 {
		t.Fatalf("%s: %s", src, warnings(warns))
	}
	tr := NewTransitions()
	tr.Compute(root, []*Sheet{s})

	return root
}

// randomBucketSheet is a sheet of 12 to 24 rules whose subjects ask for
// what each bucket files: an id, a class, a type, :root, an attribute, a
// list of alternatives, a pseudo-class alone, nothing; some under a
// combinator, some on ::before. Each rule sets values of its own, so an
// element missing one is styled otherwise.
func randomBucketSheet(r *rand.Rand) string {
	var b strings.Builder
	for i := range 12 + r.IntN(13) {
		fmt.Fprintf(&b, "%s { margin-top: %dpx; color: rgb(%d 0 0) }\n", randomSelector(r), i, i*7%256)
	}
	fmt.Fprintf(&b, ":root { padding-left: 3px }\n:root .c1 { padding-left: 5px }\n")

	return b.String()
}

// randomSelector is a selector whose subject is one of the kinds the
// buckets tell apart, alone or under an ancestor, on the element or its
// ::before.
func randomSelector(r *rand.Rand) string {
	subjects := []string{
		":root", "html", ":root:first-child", "div:root",
		".c" + strconv.Itoa(r.IntN(6)), "#e" + strconv.Itoa(1+r.IntN(30)), "p", "span", "li",
		"[data-a]", "[data-a=x]", "[data-b~=y]", "[data-a][data-b]", "[data-a].c1", "[class~=c2]",
		"[DATA-A]", "[data-b][data-a=x]", "[data-c]", "[id=e" + strconv.Itoa(1+r.IntN(30)) + "]", "[style]",
		"[data-a]:first-child", ":not([data-a])", "[data-a]:root", "[title]", "[title=t]",
		":is(.c1, p)", ":where(span, .c2)", ":is(:root, .c3)", ":not(.c3)", ":not(:root)",
		":is([data-a], #e3)", ":is(.c1 > p, span)", ":is(:is(.c1), p)", ":is(*, .c1)", ":is(.c1):is(.c2)",
		":where(.c0 .c1, [data-b])", ":is(.c1, .c1 p)", ":is(.c4, .c4)", ":is(:root, [title])", ":is(li, [data-c])",
		":is(.c2, &)", ":is(div, p) > :is(.c1, .c2)",
		":is()", ":where()", "p:is(,)", ":is(.c1,)", ":not(:is())", ":where(:bogus, ::before)", ":is(:bogus, .c2)",
		"*", ":first-child", ":last-child", ":nth-child(2)",
	}
	subject := subjects[r.IntN(len(subjects))]
	switch r.IntN(4) {
	case 0:
		subject = ".c" + strconv.Itoa(r.IntN(6)) + " " + subject
	case 1:
		subject = ":root > " + subject
	case 2:
		subject = "[data-a] " + subject
	}
	if r.IntN(5) == 0 {
		subject += "::before { content: \"b\" }\n" + subject
	}

	return subject
}

// randomBucketTree is a tree of 20 to 60 elements, each of a tag, with an
// id, one or two classes of six, and some attributes of two, three levels
// deep under html.
func randomBucketTree(r *rand.Rand) *dom.Node {
	count := 0
	var build func(depth int) []*dom.Node
	build = func(depth int) []*dom.Node {
		var kids []*dom.Node
		for range 2 + r.IntN(4) {
			if count >= 60 {
				break
			}
			count++
			tags := []dom.Tag{dom.Div, dom.P, dom.Span, dom.Section, dom.Ul, dom.Li}
			n := el(tags[r.IntN(len(tags))], "e"+strconv.Itoa(count), randomClass(r))
			if r.IntN(2) == 0 {
				n.AddClass(randomClass(r))
			}
			if r.IntN(3) == 0 {
				n.SetAttr("data-a", []string{"x", "y"}[r.IntN(2)])
			}
			if r.IntN(3) == 0 {
				n.SetAttr("data-b", []string{"y", "y z"}[r.IntN(2)])
			}
			if r.IntN(6) == 0 {
				n.SetAttr("title", "t")
			}
			if r.IntN(6) == 0 {
				n.SetAttr("style", "margin-left: 1px")
			}
			if depth < 3 {
				n.Append(build(depth + 1)...)
			} else {
				n.Append(dom.NewText("t"))
			}
			kids = append(kids, n)
		}
		return kids
	}
	kids := build(1)
	for count < 20 {
		kids = append(kids, build(1)...)
	}
	root := page(kids...)
	if r.IntN(2) == 0 {
		root.SetAttr("data-a", "x")
	}

	return root
}
