package cascade //nolint:testpackage // swaps applyEvery and reads computed styles off dom

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// everyStyle are the computed styles of root's elements, in tree order,
// copied out.
func everyStyle(root *dom.Node) ([]*computed.Computed, []string) {
	var out []*computed.Computed
	var names []string
	dom.Walk(root, func(n *dom.Node) bool {
		if n.IsText() {
			return true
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

// bothWays styles the page build makes, applying only what rules set
// and applying every longhand, and reports the first element whose
// styles differ.
func bothWays(t *testing.T, build func(t *testing.T) (*dom.Node, []*rules.Sheet, func(*Transitions))) {
	t.Helper()
	twoWays(t, &applyEvery, "applying what rules set and every longhand", build)
}

// twoWays styles the page build makes with the switch off, then on, and
// reports the first element whose styles differ; run, when build gives
// one, changes the page between two computes.
func twoWays(t *testing.T, flag *bool, ways2 string,
	build func(t *testing.T) (*dom.Node, []*rules.Sheet, func(*Transitions))) {
	t.Helper()
	var ways [2][]*computed.Computed
	var names []string
	for i, on := range []bool{false, true} {
		*flag = on
		root, sheets, run := build(t)
		tr := NewTransitions()
		tr.BrowserSheets()
		tr.SetMedia(conditions.Media{Width: 1280, Height: 800, Resolution: 1})
		tr.Compute(root, sheets)
		if run != nil {
			run(tr)
			tr.Compute(root, sheets)
		}
		ways[i], names = everyStyle(root)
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

// Applying only the longhands rules set, the inherited and currentcolor
// ones besides, computes the same styles as applying every longhand
// (decision 0285): each longhand is given to an element alone, by each keyword,
// under a parent that sets many.
func TestApplyingWhatRulesSetComputesTheSameStyles(t *testing.T) {
	for _, keyword := range []rules.Keyword{rules.Inherit, rules.Initial, rules.Unset} {
		t.Run(keyword.String(), func(t *testing.T) {
			bothWays(t, func(t *testing.T) (*dom.Node, []*rules.Sheet, func(*Transitions)) {
				t.Helper()
				given := []rules.Rule{parentRule(), quotedRule()}
				parent := el(dom.Div, "parent", "parent")
				for i, name := range properties.Order {
					class := fmt.Sprint("longhand-", i)
					declaration := rules.NewDeclaration(rules.Parts{
						Name:       name,
						Keyword:    keyword,
						MayInherit: keyword == rules.Inherit,
					})
					given = append(given, style.Rule(selector.Class(class), declaration))

					child := el(dom.Div, name, class)
					child.Append(el(dom.Span, name+"-kid", "quoted"))
					parent.Append(child)
				}

				return page(parent), []*rules.Sheet{sheetGiven(t, given...)}, nil
			})
		})
	}
}

// So does a page whose animations and transitions override longhands the
// others read (font-size, color) and ones they don't (width,
// background-color, border-color), caught midway.
func TestApplyingWhatRulesSetComputesTheSameMovingStyles(t *testing.T) {
	bothWays(t, func(t *testing.T) (*dom.Node, []*rules.Sheet, func(*Transitions)) {
		t.Helper()
		moving := el(dom.Div, "moving")
		moving.Append(with(el(dom.Span, "inner"), dom.NewText("text")))
		changing := el(dom.Div, "changing")
		root := page(moving, changing)
		sheets := []*rules.Sheet{movingSheet(t)}

		run := func(tr *Transitions) {
			changing.AddClass("wide")
			tr.Compute(root, sheets)
			tr.Step(0.5)
		}

		return root, sheets, run
	})
}

// parentRule sets what an element below may inherit, read a font by, or draw in the
// current colour.
func parentRule() rules.Rule {
	drawn := rules.Group{
		declaring("text-decoration-line", computed.Underline),
		declaring("transition-timing-function", []computed.Easing{{Kind: computed.Linear}}),
	}

	return style.Rule(selector.Class("parent"),
		drawn,
		style.FontSize(style.Px(20)),
		style.FontWeight(style.WeightBold),
		style.FontStyle(style.FontStyleItalic),
		style.Color(style.Hex("#123456")),
		style.BackgroundColor(style.Hex("#abcdef")),
		style.Border(style.Em(0.1), style.BorderDashed, style.Hex("#f00")),
		style.BorderRadius(style.Em(1)),
		style.BorderCollapse(style.BorderCollapsed),
		style.Outline(style.Px(2), style.OutlineSolid, style.CurrentColor),
		style.CaretColor(style.Hex("#0f0")),
		style.Padding(style.Em(1)),
		style.Margin(style.Rem(1)),
		style.Width(style.Percent(50)),
		style.Height(style.Px(300)),
		style.Display(style.DisplayFlex),
		style.Gap(style.Px(4)),
		style.TextAlign(style.TextAlignCenter),
		style.WhiteSpace(style.WhiteSpacePre),
		style.Opacity(0.5),
		style.ZIndex(3),
		style.Cursor(style.CursorPointer),
		style.BorderSpacing(style.Px(3)),
		style.Float(style.FloatLeft),
		style.ListStyleType(style.ListSquare),
		style.VerticalAlign(style.VerticalSuper),
	)
}

// quotedRule gives a box before an element, in lengths of its font.
func quotedRule() rules.Rule {
	mark := computed.ContentItem{Kind: computed.ContentString, Text: "["}
	content := rules.NewDeclaration(rules.Parts{
		Name: "content",
		Specified: values.Content{
			Kind:  computed.ContentItems,
			Parts: []values.ContentPart{{Said: mark}},
		},
		Read: true,
	})

	return style.Rule(selector.Class("quoted").Before(),
		content,
		style.FontSize(style.Em(0.5)),
		style.PaddingLeft(style.Em(1)),
		style.BorderLeft(style.Px(1), style.BorderSolid, style.CurrentColor),
	)
}

// movingSheet animates #moving and gives #changing its transitions.
func movingSheet(t *testing.T) *rules.Sheet {
	t.Helper()
	inherited := rules.NewDeclaration(rules.Parts{
		Name:       "border-left-color",
		Keyword:    rules.Inherit,
		MayInherit: true,
	})
	animation := rules.Group{
		declaring("animation-name", []values.AnimationName{{Name: "grow"}}),
		declaring("animation-duration", []float32{2}),
		declaring("animation-timing-function", []computed.Easing{{Kind: computed.Linear}}),
	}
	transition := rules.Group{
		declaring("transition-property", []string{"width", "color", "border-left-color"}),
		declaring("transition-duration", []float32{1}),
	}

	sheet := sheetGiven(t,
		style.Rule(selector.ID("moving"),
			animation,
			style.Border(style.Px(1), style.BorderSolid, style.CurrentColor),
			style.Padding(style.Em(1)),
			style.Margin(style.Em(2)),
		),
		style.Rule(selector.ID("inner"),
			style.FontSize(style.Em(0.5)),
			style.Padding(style.Em(1)),
			inherited,
		),
		style.Rule(selector.ID("changing"),
			transition,
			style.Width(style.Px(10)),
			style.Color(style.Hex("#000")),
			style.Border(style.Px(2), style.BorderSolid, style.CurrentColor),
		),
		style.Rule(selector.ID("changing").Class("wide"),
			style.Width(style.Px(100)),
			style.Color(style.Hex("#fff")),
		),
	)
	grow := rules.NewKeyframes("grow", []rules.Keyframe{
		growing(0, 10, "#f00", "#0f0"),
		growing(1, 30, "#00f", "#ff0"),
	})
	sheet.Keyframes = []rules.SheetKeyframes{{Keyframes: grow}}

	return sheet
}

// growing is a keyframe at the offset at, of a font of size and the two colours.
func growing(at float32, size float64, text, ground string) rules.Keyframe {
	return rules.NewKeyframe(at, []rules.Declaration{
		style.FontSize(style.Px(size)),
		style.Width(style.Px(3 * size)),
		style.Color(style.Hex(text)),
		style.BackgroundColor(style.Hex(ground)),
	})
}

// declaring is a declaration of the longhand name whose value was read as specified.
func declaring(name string, specified any) rules.Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:      name,
		Specified: specified,
		Read:      true,
	})
}

// sheetGiven is the sheet of rules written in Go.
func sheetGiven(t *testing.T, given ...rules.Rule) *rules.Sheet {
	t.Helper()
	sheet, warnings := SheetOf("given", given...)
	if len(warnings) > 0 {
		t.Fatalf("warnings: %v", warnings)
	}

	return sheet
}
