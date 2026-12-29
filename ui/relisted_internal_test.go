package ui

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// lists are what a Document lists of its page.
type keptList struct {
	controls, forms, images, prioritized []*Node
	shows, radios, shortcuts             []*Node
	candidates                           []candidate
	targets                              []control.Target[*Node]
}

func keptLists(d *Document) keptList {
	d.retarget()

	return keptList{
		controls:    slices.Clone(d.controls),
		forms:       slices.Clone(d.forms),
		images:      slices.Clone(d.choices.imgs),
		prioritized: slices.Clone(d.prioritized),
		shows:       slices.Clone(d.shows),
		radios:      slices.Clone(d.radios),
		shortcuts:   slices.Clone(d.shortcutItems),
		candidates:  slices.Clone(d.candidates),
		targets:     slices.Clone(d.targets[d.flip]),
	}
}

// differing names the lists that are not as those of made, none where all are. A failure
// says no more: two trees of nodes written out would fill the screen.
func (l keptList) differing(made keptList) []string {
	same := map[string]bool{
		"controls":    slices.Equal(l.controls, made.controls),
		"forms":       slices.Equal(l.forms, made.forms),
		"images":      slices.Equal(l.images, made.images),
		"prioritized": slices.Equal(l.prioritized, made.prioritized),
		"shows":       slices.Equal(l.shows, made.shows),
		"radios":      slices.Equal(l.radios, made.radios),
		"shortcuts":   slices.Equal(l.shortcuts, made.shortcuts),
		"candidates":  slices.Equal(l.candidates, made.candidates),
		"targets":     slices.Equal(l.targets, made.targets),
	}
	var other []string
	for name, alike := range same {
		if !alike {
			other = append(other, name)
		}
	}
	slices.Sort(other)

	return other
}

// listsAnew are the lists made by a walk of all the page as it stands.
func listsAnew(d *Document) keptList {
	d.collectAll()

	return keptLists(d)
}

// listedPage is a page with one of each kind of element that the lists hold or that decides
// of others, among plain ones.
func listedPage() (*Document, *Node) {
	d := usualDocument(sheetText(`
.b { display: none; }
[data-n] { visibility: hidden; }
[title] a { display: none; }
.b + div { position: absolute; width: 0; }
[inert] { width: 0; }
`))
	page := dom.NewElement(dom.Div)
	kinds := []func() *Node{
		func() *Node { return plain(dom.Div) },
		func() *Node { return plain(dom.Span, "class", "a") },
		func() *Node { return plain(dom.A, "href", "#x") },
		func() *Node { return plain(dom.Input, "type", "text", "id", "field") },
		func() *Node { return plain(dom.Input, "type", "radio", "name", "r") },
		func() *Node { return plain(dom.Button, "type", "reset", "aria-controls", "field") },
		func() *Node { return plain(dom.Img, "fetchpriority", "high") },
		func() *Node { return plain(dom.Div, "role", "menuitem", "aria-keyshortcuts", "Control+K") },
		func() *Node { return plain(dom.Div, "role", "tab", "aria-controls", "field") },
		func() *Node { return plain(dom.Div, "tabindex", "0") },
	}
	for range 4 {
		section := dom.NewElement(dom.Section)
		for range 9 {
			for _, kind := range kinds {
				section.Append(kind())
			}
		}
		fieldset := plain(dom.Fieldset, "disabled", "")
		for range 2 {
			legend := dom.NewElement(dom.Legend)
			legend.Append(plain(dom.Input, "type", "text"))
			fieldset.Append(legend)
		}
		details := dom.NewElement(dom.Details)
		for range 2 {
			details.Append(dom.NewElement(dom.Summary))
		}
		section.Append(fieldset, details, plain(dom.Form))
		page.Append(section)
	}
	d.Body().Append(page)
	d.Layout(geom.V2(400, 300))
	d.retarget()

	return d, page
}

// plain is an element of tag with the attributes given, a name and a value in turn.
func plain(tag dom.Tag, attributes ...string) *Node {
	n := dom.NewElement(tag)
	for i := 0; i < len(attributes); i += 2 {
		n.SetAttr(attributes[i], attributes[i+1])
	}

	return n
}

// changeListed makes a change at random to an element of page: one no list reads, one that
// some list does, or a move.
func changeListed(r *rand.Rand, page *Node, out []*Node) ([]*Node, string) {
	var all []*Node
	for n := range page.Descendants() {
		if !n.IsText() {
			all = append(all, n)
		}
	}
	n := all[r.IntN(len(all))]
	turn := func(name, value string) string {
		if has(n, name) {
			n.RemoveAttr(name)
		} else {
			n.SetAttr(name, value)
		}

		return name + " of " + n.TagName()
	}
	attributes := [][2]string{
		{"class", "b"}, {"data-n", "1"}, {"aria-expanded", "true"}, {"style", "display: none"}, {"title", "t"},
		{"tabindex", "0"}, {"disabled", ""}, {"hidden", ""}, {"inert", ""}, {"contenteditable", "true"},
		{"href", "#y"}, {"type", "radio"}, {"role", "menuitem"}, {"id", "field"}, {"name", "r"}, {"autofocus", ""},
	}

	switch r.IntN(8) {
	case 0:
		n.Remove()

		return append(out, n), "take out " + n.TagName()
	case 1:
		if len(out) > 0 {
			back := out[len(out)-1]
			under := all[r.IntN(len(all))]
			if !slices.Contains(slices.Collect(back.Descendants()), under) {
				under.Append(back)

				return out[:len(out)-1], "put back " + back.TagName()
			}
		}
	case 2:
		added := dom.NewElement([]dom.Tag{dom.Div, dom.Legend, dom.Summary, dom.Span, dom.Input}[r.IntN(5)])
		added.Append(dom.NewText("new"))
		n.Append(added)

		return out, "add " + added.TagName()
	case 3:
		n.SetText("text")

		return out, "text in " + n.TagName()
	}
	one := attributes[r.IntN(len(attributes))]

	return out, turn(one[0], one[1])
}

// The lists of a page changed at random are those a walk of all of it makes, and most of the
// changes that leave them alone cause no such walk.
func TestTheListsOfAChangedPageAreAsMadeAnew(t *testing.T) {
	t.Parallel()
	for seed := range uint64(40) {
		r := rand.New(rand.NewPCG(seed, 774))
		d, page := listedPage()
		var out []*Node
		var log []string
		for range 30 {
			for range 1 + r.IntN(2) {
				var done string
				out, done = changeListed(r, page, out)
				log = append(log, done)
			}
			d.Layout(geom.V2(400, 300))

			kept := keptLists(d)
			require.Empty(t, kept.differing(listsAnew(d)), "seed %d: %v", seed, log)
			d.Layout(geom.V2(400, 300))
		}
	}
}

// A change that no list reads walks the page for none, and one that may move a list does.
func TestAChangeWalksThePageOnlyWhereAListMayMove(t *testing.T) {
	size := geom.V2(400, 300)
	cases := map[string]struct {
		change func(page *Node)
		walks  bool
	}{
		"a class":              {change: func(page *Node) { linkIn(page).AddClass("c") }},
		"a style":              {change: func(page *Node) { linkIn(page).SetAttr("style", "color: red") }},
		"an attribute of data": {change: func(page *Node) { linkIn(page).SetAttr("data-x", "1") }},
		"a plain one put in": {change: func(page *Node) {
			dom.FirstChild(page).InsertBefore(plain(dom.Div), linkIn(page))
		}},
		"plain ones taken out": {change: func(page *Node) { dom.FirstChild(dom.FirstChild(page)).Remove() }},
		"a plain one moved": {change: func(page *Node) {
			page.Append(dom.FirstChild(dom.FirstChild(page)))
		}},
		"a tabindex":  {change: func(page *Node) { linkIn(page).SetAttr("tabindex", "1") }, walks: true},
		"an id":       {change: func(page *Node) { page.SetAttr("id", "field") }, walks: true},
		"a behaviour": {change: func(page *Node) { dom.SetBehaviour(page, dom.Press) }, walks: true},
		"a behaviour beside a class": {change: func(page *Node) {
			page.AddClass("c")
			dom.SetBehaviour(page, dom.Press)
		}, walks: true},
		"a link taken out":    {change: func(page *Node) { linkIn(page).Remove() }, walks: true},
		"a section taken out": {change: func(page *Node) { dom.FirstChild(page).Remove() }, walks: true},
		"a link moved": {change: func(page *Node) {
			dom.FirstChild(page).Append(linkIn(page))
		}, walks: true},
		"a link in what comes": {change: func(page *Node) {
			box := dom.NewElement(dom.Div)
			box.Append(plain(dom.A, "href", "#z"))
			page.Append(box)
		}, walks: true},
		"a disabled fieldset": {change: func(page *Node) {
			for n := range page.Descendants() {
				if dom.TagOf(n) == dom.Fieldset {
					n.RemoveAttr("disabled")
				}
			}
		}, walks: true},
		"the first legend taken out": {change: func(page *Node) {
			for n := range page.Descendants() {
				if dom.TagOf(n) == dom.Legend {
					n.Remove()

					return
				}
			}
		}, walks: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			d, page := listedPage()
			d.Layout(size)
			before := d.listings

			c.change(page)
			d.Layout(size)

			require.Equal(t, c.walks, d.listings > before)
			kept := keptLists(d)
			require.Empty(t, kept.differing(listsAnew(d)))
		})
	}
}

// linkIn is the first link in page.
func linkIn(page *Node) *Node {
	for n := range page.Descendants() {
		if dom.TagOf(n) == dom.A {
			return n
		}
	}

	return nil
}

// A control moved under a plain element leaves the lists with it, when that element is taken
// out later.
func TestAControlLeavesTheListsWithWhatItWasMovedInto(t *testing.T) {
	size := geom.V2(400, 300)
	d := usualDocument()
	link, outer, inner := plain(dom.A, "href", "#x"), plain(dom.Div), plain(dom.Div)
	outer.Append(inner)
	d.Body().Append(link, outer)
	d.Layout(size)

	inner.Append(link)
	d.Layout(size)
	require.Len(t, keptLists(d).candidates, 1)
	outer.Remove()
	d.Layout(size)

	kept := keptLists(d)
	require.Empty(t, kept.candidates)
	require.Empty(t, kept.differing(listsAnew(d)))
}

// The first legend of a disabled fieldset has the controls in it work, and those of the next
// do once it is gone, or no more once another comes before it, though neither holds one.
func TestAnEmptyLegendDecidesOfTheControlsInTheOther(t *testing.T) {
	size := geom.V2(400, 300)
	d := usualDocument()
	field, empty, other := plain(dom.Input, "type", "text"), plain(dom.Legend), plain(dom.Legend)
	other.Append(field)
	fieldset := plain(dom.Fieldset, "disabled", "")
	fieldset.Append(empty, other)
	d.Body().Append(fieldset)
	d.Layout(size)
	require.Empty(t, keptLists(d).candidates)

	empty.Remove()
	d.Layout(size)
	require.Len(t, keptLists(d).candidates, 1, "it is in the first legend now")

	fieldset.InsertBefore(plain(dom.Legend), other)
	d.Layout(size)
	require.Empty(t, keptLists(d).candidates, "and in the second again")
}
