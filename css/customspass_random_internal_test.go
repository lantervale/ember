package css

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

// A random page under random sheets, its custom properties moved by a
// media flip and back, computes every element and ::before as a page
// under each media from the start does: an element that takes its old
// style with the custom properties passed down (the pass of
// internal/cascade/customspass.go) reads none of what moved, whatever
// read it: var() alone, in a fallback, in a shorthand, in a custom
// property of its own, in a keyframe, an animation's name, a registered
// property inheriting or not, a ::before, a ::selection, a scrollbar
// part, a container style query, a transition, inherit on a shorthand.
// The pass must have been taken for a good part of the elements, else
// the test proves nothing of it; and the children must have shared their
// parent's change where their maps are its (shared), and had one of their
// own where they set a custom property (changes), else one of the two
// ways was never tried.
func TestARandomPageTakesItsCustomPropertiesAsAFreshPageHas(t *testing.T) {
	t.Parallel()
	const rounds = 300
	elements, taken, shared, changes := 0, 0, 0, 0
	for seed := range uint64(rounds) {
		r := rand.New(rand.NewPCG(seed, 7))
		sheets := randomSheets(r)
		srcs := []string{sheets.base, sheets.flipped}
		for _, way := range []struct {
			name     string
			from, to Media
		}{
			{"on", smallScreen(), wideScreen()},
			{"off", wideScreen(), smallScreen()},
		} {
			page := func() *dom.Node { return randomPage(rand.New(rand.NewPCG(seed, 11))) }
			unlike, counted := customsFlip(t, srcs, way.from, way.to, page)
			if unlike != "" {
				t.Fatalf("seed %d, flipped %s: %s computes another style than a fresh page\n%s\n%s",
					seed, way.name, unlike, sheets.base, sheets.flipped)
			}
			elements += counted.elements
			taken += counted.taken
			shared += counted.shared
			changes += counted.changes
		}
	}
	if taken < elements/5 {
		t.Errorf("the pass was taken for %d of %d elements: the pages exercise it too little", taken, elements)
	}
	if shared < rounds || changes < rounds {
		t.Errorf("the children shared their parent's change %d times and had their own %d times: too few", shared, changes)
	}
}

// flipCounts are what a flip cost: the elements of the page, and those
// that took their old style with the custom properties passed down.
type flipCounts struct{ elements, taken, shared, changes int }

// customsFlip computes a page under from, then under to, and names the
// first element whose style, or ::before, is not the one a page computed
// under to from the start has; "" when they all are.
func customsFlip(t *testing.T, srcs []string, from, to Media, page func() *dom.Node) (string, flipCounts) {
	t.Helper()
	parse := func() []*Sheet {
		var out []*Sheet
		for _, src := range srcs {
			s, warns := Parse("t.css", src, Browser())
			if len(warns) > 0 {
				t.Fatalf("%s: %s", src, warnings(warns))
			}
			out = append(out, s)
		}
		return out
	}
	changed, fresh := page(), page()
	sheets := parse()
	tr := NewTransitions()
	tr.SetMedia(from)
	tr.Compute(changed, sheets)
	taken := tr.Recustomed()
	if tr.SetMedia(to) {
		dom.Data(changed).Dirty |= dom.DirtyStyle
	}
	tr.Compute(changed, sheets)
	counts := flipCounts{taken: tr.Recustomed() - taken}
	counts.shared, counts.changes = tr.Restyles().Shared, tr.Restyles().Changes

	full := NewTransitions()
	full.SetMedia(to)
	full.Compute(fresh, parse())
	got, want := elements(changed), elements(fresh)
	counts.elements = len(want)
	for i := range want {
		if !dom.Data(got[i]).Style.Equal(dom.Data(want[i]).Style) {
			return got[i].TagName() + "#" + got[i].ID(), counts
		}
		if !pseudoStyle(dom.Data(got[i]).Before).Equal(pseudoStyle(dom.Data(want[i]).Before)) {
			return got[i].TagName() + "#" + got[i].ID() + "::before", counts
		}
	}

	return "", counts
}

// randomPage is a tree of 20 to 60 elements, each of a tag, with an id
// and one or two classes of six, three levels deep.
func randomPage(r *rand.Rand) *dom.Node {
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
	return page(kids...)
}

func randomClass(r *rand.Rand) string { return "c" + strconv.Itoa(r.IntN(6)) }

// randomName is one of six custom properties, --r the registered one.
func randomName(r *rand.Rand) string {
	return []string{"--a", "--b", "--c", "--d", "--e", "--r"}[r.IntN(6)]
}

func randomLength(r *rand.Rand) string { return []string{"1px", "2px", "3px", "7px", "0px"}[r.IntN(5)] }

// randomSetting is what a custom property is set to: a length, or another
// custom property read.
func randomSetting(r *rand.Rand) string {
	if r.IntN(3) == 0 {
		return "var(" + randomName(r) + ", " + randomLength(r) + ")"
	}
	return randomLength(r)
}

type randomSheetsMade struct{ base, flipped string }

// randomSheets are a base sheet of rules on the six classes, each reading
// the custom properties one way, and a sheet moving some under a media
// query.
func randomSheets(r *rand.Rand) randomSheetsMade {
	var base strings.Builder
	inherits := []string{"true", "false"}[r.IntN(2)]
	fmt.Fprintf(&base, "@property --r { syntax: \"<length>\"; inherits: %s; initial-value: 1px }\n", inherits)
	fmt.Fprintf(&base, "@keyframes k { from { margin-top: 0 } to { margin-top: var(%s, 5px) } }\n", randomName(r))
	for c := range 6 {
		fmt.Fprintf(&base, ".c%d { %s }\n", c, randomDeclarations(r))
		switch r.IntN(8) {
		case 0:
			fmt.Fprintf(&base, ".c%d::before { content: \"x\"; margin-left: var(%s, 2px) }\n", c, randomName(r))
		case 1:
			fmt.Fprintf(&base, ".c%d::selection { background: var(%s, red) }\n", c, randomName(r))
		case 2:
			fmt.Fprintf(&base, ".c%d { overflow: auto } .c%d::-webkit-scrollbar-thumb { border-width: var(%s, 1px) }\n",
				c, c, randomName(r))
		}
	}
	queried := ""
	if r.IntN(6) == 0 {
		queried = randomName(r)
		fmt.Fprintf(&base, "@container style(%s: 3px) { .c%d { color: blue } }\n", queried, r.IntN(6))
	}
	if r.IntN(12) == 0 {
		base.WriteString(".c1 { margin: inherit }\n")
	}

	var flipped strings.Builder
	subjects := []string{":root", "body", ".c" + strconv.Itoa(r.IntN(6)), "#e" + strconv.Itoa(1+r.IntN(20))}
	flipped.WriteString(narrow)
	for range 1 + r.IntN(2) {
		fmt.Fprintf(&flipped, " %s { ", subjects[r.IntN(len(subjects))])
		for range 1 + r.IntN(3) {
			fmt.Fprintf(&flipped, "%s: %s; ", randomName(r), randomSetting(r))
		}
		if queried != "" {
			fmt.Fprintf(&flipped, "%s: 3px; ", queried)
		}
		flipped.WriteString("}")
	}
	flipped.WriteString(closes)

	return randomSheetsMade{base: base.String(), flipped: flipped.String()}
}

// randomDeclarations are one to three ways of reading a custom property,
// or of setting one.
func randomDeclarations(r *rand.Rand) string {
	var out []string
	for range 1 + r.IntN(2) {
		name := randomName(r)
		switch r.IntN(14) {
		case 0:
			out = append(out, "margin-top: var("+name+")")
		case 1:
			out = append(out, "padding-left: var("+name+", "+randomLength(r)+")")
		case 2:
			out = append(out, "margin: var("+name+", 1px) 2px")
		case 3:
			out = append(out, "padding-right: var(--none, var("+name+", 4px))")
		case 4:
			out = append(out, randomName(r)+": "+randomSetting(r))
		case 5:
			out = append(out, "animation: k 1s")
		case 6:
			out = append(out, "--e: k; animation-name: var(--e, none)")
		case 7:
			out = append(out, "transition: color 1s; color: red")
		case 8:
			out = append(out, "border-left-width: var("+name+", 1px); border-left-style: solid")
		default:
			out = append(out, "color: red")
		}
	}
	return strings.Join(out, "; ")
}
