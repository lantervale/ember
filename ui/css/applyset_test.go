package css //nolint:testpackage // swaps applyEvery and reads computed styles off dom

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// stylesOf are the computed styles of root's elements, in tree order,
// copied out.
func stylesOf(root *dom.Node) ([]*computed.Computed, []string) {
	var out []*computed.Computed
	var names []string
	root.Walk(func(n *dom.Node) bool {
		if n.IsText() {
			return true
		}
		out = append(out, dom.Data(n).Style.Clone())
		names = append(names, describe(n))
		for _, g := range []*dom.Node{dom.Data(n).Before, dom.Data(n).After} {
			if g != nil {
				out = append(out, dom.Data(g).Style.Clone())
				names = append(names, describe(n)+"::"+g.Pseudo().String())
			}
		}
		return true
	})

	return out, names
}

// bothWays styles the page build makes, applying only what rules set
// and applying every longhand, and reports the first element whose
// styles differ.
func bothWays(t *testing.T, build func(t *testing.T) (*dom.Node, []*Sheet, func(*Transitions))) {
	t.Helper()
	twoWays(t, &applyEvery, "applying what rules set and every longhand", build)
}

// twoWays styles the page build makes with the switch off, then on, and
// reports the first element whose styles differ; run, when build gives
// one, changes the page between two computes.
func twoWays(t *testing.T, flag *bool, ways2 string,
	build func(t *testing.T) (*dom.Node, []*Sheet, func(*Transitions))) {
	t.Helper()
	var ways [2][]*computed.Computed
	var names []string
	for i, on := range []bool{false, true} {
		*flag = on
		root, sheets, run := build(t)
		tr := NewTransitions()
		tr.BrowserSheets()
		tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
		tr.Compute(root, sheets)
		if run != nil {
			run(tr)
			tr.Compute(root, sheets)
		}
		ways[i], names = stylesOf(root)
	}
	*flag = false

	if len(ways[0]) != len(ways[1]) {
		t.Fatalf("%d and %d elements", len(ways[0]), len(ways[1]))
	}
	for i := range ways[0] {
		if !ways[0][i].Equal(ways[1][i]) {
			t.Fatalf("%s differs between %s: %s", names[i], ways2, differing(ways[0][i], ways[1][i]))
		}
	}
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
	if !reflect.DeepEqual(a.Vars, b.Vars) || !reflect.DeepEqual(a.Tainted, b.Tainted) {
		out = append(out, "Vars or Tainted")
	}

	return strings.Join(out, "; ")
}

// Applying only the longhands rules set, the inherited and currentcolor
// ones besides, computes the same styles as applying every longhand
// (decision 0285), on a page of every kind of rule.
func TestApplyingWhatRulesSetComputesTheSameStyles(t *testing.T) {
	bothWays(t, func(t *testing.T) (*dom.Node, []*Sheet, func(*Transitions)) {
		page, sheet := article(6)
		root, _ := pageOf(t, page)
		s, warns := Parse("article.css", sheet)
		if len(warns) > 0 {
			t.Fatal(warnings(warns))
		}
		return root, []*Sheet{s}, nil
	})
}

// So does a page whose animations and transitions override longhands the
// others read (font-size, color) and ones they don't (width,
// background-color, border-color), caught midway.
func TestApplyingWhatRulesSetComputesTheSameMovingStyles(t *testing.T) {
	bothWays(t, func(t *testing.T) (*dom.Node, []*Sheet, func(*Transitions)) {
		moving := el(dom.Div, "moving")
		inner := with(el(dom.Span, "inner"), dom.NewText("text"))
		moving.Append(inner)
		changing := el(dom.Div, "changing")
		root := page(moving, changing)
		sheets := []*Sheet{sheet(t, `
@keyframes grow {
	from {
		font-size: 10px;
		width: 10px;
		color: #f00;
		background-color: #0f0;
	}

	to {
		font-size: 30px;
		width: 90px;
		color: #00f;
		background-color: #ff0;
	}
}

#moving {
	animation: grow 2s linear;
	border: 1px solid;
	padding: 1em;
	--gap: 2em;
	margin: var(--gap);
}

#inner {
	font-size: 0.5em;
	border-color: inherit;
	text-decoration: underline;
}

#changing {
	transition: width 1s linear, color 1s linear, border-color 1s;
	width: 10px;
	color: #000;
	border: 2px solid;
}

#changing.wide {
	width: 100px;
	color: #fff;
}
`)}
		run := func(tr *Transitions) {
			changing.SetAttr("class", "wide")
			tr.Compute(root, sheets)
			tr.Step(0.5)
		}
		return root, sheets, run
	})
}
