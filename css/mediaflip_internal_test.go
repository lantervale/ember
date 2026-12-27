package css

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// mediaChange computes a page with sheets under the media from, then
// under to through the same Transitions, as a window resized does. It
// fails t unless every element's style then is the one a page computed
// under to from the start has, and reports how many elements the change
// restyled, and how many the page has.
func mediaChange(t *testing.T, srcs []string, from, to Media) (int, int) {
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
	changed, fresh := sheetPage(10), sheetPage(10)
	sheets := parse()

	tr := NewTransitions()
	tr.SetMedia(from)
	tr.Compute(changed, sheets)
	styled := tr.Restyled()
	if tr.SetMedia(to) {
		dom.Data(changed).Dirty |= dom.DirtyStyle
	}
	tr.Compute(changed, sheets)
	restyled := tr.Restyled() - styled

	full := NewTransitions()
	full.SetMedia(to)
	full.Compute(fresh, parse())
	got, want := elements(changed), elements(fresh)
	for i := range want {
		if !dom.Data(got[i]).Style.Equal(dom.Data(want[i]).Style) {
			t.Errorf("%s#%s: the media change computes another style than a page under the new media from the start",
				got[i].TagName(), got[i].ID())
		}
		if !pseudoStyle(dom.Data(got[i]).Before).Equal(pseudoStyle(dom.Data(want[i]).Before)) {
			t.Errorf("%s#%s::before: the media change computes another style than a page under the new media",
				got[i].TagName(), got[i].ID())
		}
	}

	return restyled, len(want)
}

// pseudoStyle is the style of a pseudo-element's node, nil for none.
func pseudoStyle(n *dom.Node) *computed.Computed {
	if n == nil {
		return nil
	}

	return dom.Data(n).Style
}

const (
	narrow = `@media (min-width: 700px) { `
	closes = ` }`
)

// smallScreen and wideScreen are the media a 700-pixel query tells apart.
func smallScreen() Media { return Media{Width: 600, Height: 600} }
func wideScreen() Media  { return Media{Width: 800, Height: 600} }

// A media query answering otherwise restyles only the elements the rules
// it turned on or off can match, as a sheet added or removed does, each
// as a page under the new media from the start computes it. The root
// counts one: the Document flags it for the Compute to run.
func TestAMediaFlipRestylesWhatTheFlippedRulesCanMatch(t *testing.T) {
	for _, c := range []struct {
		name   string
		sheets []string
		most   int
	}{
		{"a class", []string{base, narrow + `.box { margin: 9px }` + closes}, 2},
		{"a tag", []string{base, narrow + `h2 { color: red }` + closes}, 11},
		{"inherited, so the subtrees", []string{base, narrow + `.section { color: blue }` + closes}, 71},
		{"a key above, its subtree", []string{base, narrow + `.grid li { margin: 2px }` + closes}, 8},
		{"a rule turned off", []string{base, `@media (max-width: 700px) { .note { margin: 3px } }`}, 2},
		{"a viewport reader beside a flip", []string{base, `.box { width: 10vw }`, narrow + `.note { color: red }` + closes},
			3},
		{":root, its own box", []string{base, narrow + `:root { margin: 2px }` + closes}, 1},
		{"an attribute", []string{base, narrow + `[data-state] { margin: 2px }` + closes}, 2},
		{"an :is() of classes", []string{base, narrow + `:is(.box, .note) { margin: 2px }` + closes}, 3},
		{"a @container rule, by its selectors", []string{base, `.box { container-type: inline-size }`,
			narrow + `@container (min-width: 10px) { .note { margin: 2px } }` + closes}, 2},
		{"a @scope rule, by its selectors", []string{base, narrow + `@scope (.box) { p { margin: 2px } }` + closes}, 2},
		{"a custom property of the root nobody reads", []string{base, narrow + `:root { --gap: 3px }` + closes}, 1},
		{"a custom property of the root, its reader", []string{base, `.note { margin: var(--gap, 1px) }`,
			narrow + `:root { --gap: 3px }` + closes}, 2},
		{"a custom property of the root, its readers alike", []string{base, `.item { margin: var(--gap, 1px) }`,
			narrow + `:root { --gap: 3px }` + closes}, 41},
		{"a custom property of the root, read through another", []string{base, `.section { --g2: var(--gap, 1px) }`,
			`.item { margin: var(--g2) }`, narrow + `:root { --gap: 3px }` + closes}, 51},
		{"a custom property of the root, read in a fallback", []string{base, `.note { margin: var(--none, var(--gap, 1px)) }`,
			narrow + `:root { --gap: 3px }` + closes}, 2},
		{"a custom property of the root, read by a pseudo-element", []string{base,
			`.note::before { content: "x"; margin: var(--gap, 1px) }`, narrow + `:root { --gap: 3px }` + closes}, 1},
		{"a registered property of the root, its reader", []string{base,
			`@property --gap { syntax: "<length>"; inherits: true; initial-value: 0px }`,
			`.note { margin: var(--gap) }`, narrow + `:root { --gap: 3px }` + closes}, 2},
		{"a custom property of the root, read by an element with transitions", []string{base,
			`.note { transition: color 1s; margin: var(--gap, 1px) }`, narrow + `:root { --gap: 3px }` + closes}, 2},
		{"a custom property of the root, read by a ::selection", []string{base,
			`.note::selection { background: var(--tint, red) }`, narrow + `:root { --tint: blue }` + closes}, 2},
		{"a custom property of the root, read by every ::selection", []string{base,
			`::selection { background: var(--tint, red) }`, narrow + `:root { --tint: blue }` + closes}, 74},
		{"a custom property of the root, read by a parent's ::selection", []string{base,
			`.grid::selection { background: var(--tint, red) }`, narrow + `:root { --tint: blue }` + closes}, 9},
		{"a custom property of the root, read by a scrollbar part", []string{base,
			`.box { overflow: auto } .box::-webkit-scrollbar-thumb { border-width: var(--gap, 1px) }`,
			narrow + `:root { --gap: 3px }` + closes}, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			restyled, all := mediaChange(t, c.sheets, smallScreen(), wideScreen())
			if restyled > c.most {
				t.Errorf("the flip restyled %d of %d elements, %d at most", restyled, all, c.most)
			}
		})
	}
}

// A media change crossing no rule's boundary restyles nothing, and a rule
// flipped that reaches beyond its keys restyles the whole page, as
// before.
func TestAMediaChangeRestylesNothingOrTheWholePageAtItsReach(t *testing.T) {
	sheets := []string{base, narrow + `.box { margin: 9px }` + closes}

	if restyled, _ := mediaChange(t, sheets, smallScreen(), Media{Width: 650, Height: 600}); restyled > 1 {
		t.Errorf("a resize crossing no boundary restyled %d elements beyond the root", restyled)
	}
	for _, c := range []struct {
		name   string
		sheets []string
	}{
		{"no key", []string{base, narrow + `* { margin: 1px }` + closes}},
		{"an :is() holding no key", []string{base, narrow + `:is(.box, *) { margin: 1px }` + closes}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if restyled, all := mediaChange(t, c.sheets, smallScreen(), wideScreen()); restyled < all {
				t.Errorf("the flip restyled %d of %d elements, not the whole page", restyled, all)
			}
		})
	}
}
