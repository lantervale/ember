package css //nolint:testpackage // the helpers of the package's own tests

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

// What the tests of the engine and of the language both build and read: no text of
// CSS, so either side can hold a copy.

func el(tag dom.Tag, id string, classes ...string) *dom.Node {
	n := dom.NewElement(tag)
	if id != "" {
		n.SetAttr("id", id)
	}
	for _, c := range classes {
		n.AddClass(c)
	}
	return n
}

func with(n *dom.Node, kids ...*dom.Node) *dom.Node {
	n.Append(kids...)
	return n
}

func page(kids ...*dom.Node) *dom.Node {
	return topOf(with(dom.NewElement(dom.HTML), with(dom.NewElement(dom.Body), kids...)))
}

// topOf has root be the root of a page, as a Document has its html.
func topOf(root *dom.Node) *dom.Node {
	dom.Data(root).SetRoot(true)

	return root
}

func styleOf(n *dom.Node) *computed.Computed { return dom.Data(n).Style }

func shown(n *dom.Node) *computed.Computed { return dom.Data(n).Shown }

func nearf(a, b float32) bool { return math.Abs(float64(a-b)) < 0.002 }

func srgbNear(t *testing.T, what string, got color.Color, want [4]float32) {
	t.Helper()
	s := got.SRGB()
	if !nearf(s[0], want[0]) || !nearf(s[1], want[1]) || !nearf(s[2], want[2]) || !nearf(got.A, want[3]) {
		t.Errorf("%s: got sRGB %v a %v, want %v", what, s, got.A, want)
	}
}

func pct(v float32) computed.Length {
	return computed.Length{Kind: computed.Fixed, Percent: v, IsPercent: true}
}

// nameOf names n in a test's message: its tag, its id and its classes.
func nameOf(n *dom.Node) string {
	parts := append([]string{n.TagName(), n.ID()}, dom.ClassNames(n)...)

	return strings.Join(parts, " ")
}

// wide is a menu of n rows, each a div holding an item and a label,
// between a div and a paragraph holding an item each, in a page of its
// own.
func wide(n int) (*dom.Node, *dom.Node) {
	menu := el(dom.Div, "menu", "menu")
	for range n {
		menu.Append(with(el(dom.Div, "", "row"), el(dom.Span, "", "item"), el(dom.Span, "", "label")))
	}
	return page(with(el(dom.Div, "", "side"), el(dom.Span, "", "item")), menu,
		with(el(dom.P, "last"), el(dom.Span, "", "item"))), menu
}

// differing names the fields of a and b that differ, group by group.
func differing(a, b *computed.Computed) string {
	var out []string
	for _, g := range []struct {
		name string
		a, b any
	}{
		{"Box", a.Box, b.Box}, {"Flex", a.Flex, b.Flex}, {"Grid", a.Grid, b.Grid},
		{"Text", a.Text, b.Text}, {"Look", a.Look, b.Look},
	} {
		va, vb := reflect.ValueOf(g.a).Elem(), reflect.ValueOf(g.b).Elem()
		for i := range va.NumField() {
			if !reflect.DeepEqual(va.Field(i).Interface(), vb.Field(i).Interface()) {
				out = append(out, fmt.Sprintf("%s.%s %v vs %v", g.name, va.Type().Field(i).Name,
					va.Field(i).Interface(), vb.Field(i).Interface()))
			}
		}
	}
	if a.CurrentColor != b.CurrentColor || a.ColorInherited != b.ColorInherited {
		out = append(out, fmt.Sprintf("CurrentColor %v vs %v, ColorInherited %v vs %v",
			a.CurrentColor, b.CurrentColor, a.ColorInherited, b.ColorInherited))
	}
	if !a.Customs.Equal(b.Customs) {
		out = append(out, "Vars or Tainted")
	}

	return strings.Join(out, "; ")
}

// everyStyle are the computed styles of root's elements, in tree order,
// copied out, but for what stands in one that shows none of it, as an svg:
// that has no style.
func everyStyle(root *dom.Node) ([]*computed.Computed, []string) {
	var out []*computed.Computed
	var names []string
	dom.Walk(root, func(n *dom.Node) bool {
		if n.IsText() {
			return true
		}
		if dom.Data(n).Style == nil {
			return false
		}
		out = append(out, dom.Data(n).Style.Clone())
		names = append(names, nameOf(n))
		for _, g := range []*dom.Node{dom.Data(n).Before, dom.Data(n).After} {
			if g != nil {
				out = append(out, dom.Data(g).Style.Clone())
				names = append(names, nameOf(n)+"::"+dom.PseudoOf(g).String())
			}
		}
		return true
	})

	return out, names
}

// displayOf is the seven fields of c display sets, as one.
func displayOf(c *computed.Computed) values.Display {
	return values.NewDisplay(values.DisplayParts{
		Type:      c.Display,
		ListItem:  c.ListItem,
		FlowRoot:  c.FlowRoot,
		Table:     c.Table,
		TablePart: c.TablePart,
		Ruby:      c.Ruby,
		WebkitBox: c.WebkitBox,
	})
}
