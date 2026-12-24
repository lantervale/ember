package css //nolint:testpackage // swaps cacheOff and reads the cache

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// The style cache computes the styles computing each element would: on the
// typed article, restyled under another skin and with an item hovered.
func TestTheCacheComputesTheSameStyles(t *testing.T) {
	twoWays(t, &cacheOff, "the cache off and on", func(*testing.T) (*dom.Node, []*rules.Sheet, func(*Transitions)) {
		root, sheet := typedArticle(6)
		sheets := []*rules.Sheet{sheet}
		run := func(tr *Transitions) {
			root.AddClass("skin-night")
			tr.Compute(root, sheets)
			if items := withClass(root, "menu-item"); len(items) > 0 {
				items[0].SetState(dom.Hover, true)
			}
		}

		return root, sheets, run
	})
}

// So does a page whose elements, cached alike, are animated by a script and
// sought half way: the cached style is the one each animation starts from.
func TestAnAnimationStartsFromACachedStyle(t *testing.T) {
	twoWays(t, &cacheOff, "the cache off and on", func(*testing.T) (*dom.Node, []*rules.Sheet, func(*Transitions)) {
		list := with(el(dom.Ul, "list"),
			with(el(dom.Li, "", "c"), dom.NewText("one")),
			with(el(dom.Li, "", "c"), dom.NewText("two")),
			with(el(dom.Li, "", "c"), dom.NewText("three")))
		root := page(list)
		sheet, _ := SheetOf("cached",
			style.Rule(selector.Class("c"), style.Color(style.Hex("#000")), style.Width(style.Px(10))),
			style.Rule(selector.ID("list").Class("on").Descendant(selector.Class("c")),
				style.Color(style.Hex("#fff")), style.Width(style.Px(50))),
		)
		sheets := []*rules.Sheet{sheet}
		run := func(tr *Transitions) {
			list.AddClass("on")
			tr.Compute(root, sheets)
			for _, item := range withClass(root, "c") {
				run := tr.Animate(item, []style.Keyframe{
					style.Frame(0, style.Color(style.Hex("#000")), style.Width(style.Px(10))),
					style.Frame(1, style.Color(style.Hex("#fff")), style.Width(style.Px(50))),
				}, style.Timing{Duration: 1000, Iterations: 1})
				run.Seek(500, true)
			}
			tr.Compute(root, sheets)
			movingBetween(t, shown(list.Children()[0]).Size.Width, 10, 50)
		}

		return root, sheets, run
	})
}

// Over its cap, the cache lets go of the entries a restyle did not use.
func TestTheCacheLetsGoOfTheEntriesARestyleDidNotUse(t *testing.T) {
	c := &styleCache{}
	parent := computed.Blank()
	casc := cascaded{longhands: make([]*Declaration, len(longhands))}
	c.open(nil, false)
	for i := range cacheCap + 1 {
		custom := rules.NewDeclaration(rules.Parts{Name: "--v", Important: i%2 == 0})
		casc.custom = []*Declaration{&custom}
		c.store(c.keyOf(parent, dom.Tag(i%200), casc), casc, computed.Blank())
	}
	c.open(nil, false)
	kept := c.find(c.keyOf(parent, dom.Tag(cacheCap%200), casc), casc)
	if kept == nil {
		t.Fatal("the last entry stored is not found")
	}

	c.sweep()

	if c.count != 1 || c.find(c.keyOf(parent, dom.Tag(cacheCap%200), casc), casc) != kept {
		t.Errorf("%d entries kept, want the one used", c.count)
	}
}
