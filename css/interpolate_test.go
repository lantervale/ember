package css //nolint:testpackage // reads what the grammar takes and computed styles off dom

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
)

func TestWhatAKeyframeAndATransitionTake(t *testing.T) {
	for name, want := range map[string]bool{
		"width": true, "font-size": true, "margin": true, "border": true, "text-align": true,
		"display": true, "transition-behavior": false, "animation-name": false, "animation": false,
		"transition": false, "--x": true,
	} {
		if cascade.Animates(name) != want {
			t.Errorf("Animates(%s) = %v", name, !want)
		}
	}
	for name, want := range map[string]bool{
		"width": true, "font-size": true, "margin": true, "border-radius": true, "display": true, "inset": true,
		"all": true, "--x": true, "nonsense": false,
	} {
		if properties.Moves(name) != want {
			t.Errorf("properties.Moves(%s) = %v", name, !want)
		}
	}
}

func TestATransitionRunsOnALayoutProperty(t *testing.T) {
	tr, root, b, sheets := transitionPage(t, `button { width: 100px; font-size: 10px; padding-left: 1em;
  transition: width 1s linear, font-size 1s linear } button.on { width: 200px; font-size: 20px }`)
	child := el(dom.Span, "s")
	b.Append(child)
	tr.Compute(root, sheets)
	b.AddClass("on")
	tr.Compute(root, sheets)
	if w := styleOf(b).Size.Width; !nearf(w.Px, 100) {
		t.Errorf("at the start: %+v", w)
	}
	dom.Walk(root, func(n *dom.Node) bool { dom.Data(n).Dirty = 0; return true })
	if !tr.Step(0.25) || dom.Data(b).Dirty&dom.DirtyStyle == 0 {
		t.Fatal("a transition on Style restyles its element each step")
	}
	tr.Compute(root, sheets)
	if w := styleOf(b).Size.Width; !nearf(w.Px, 125) {
		t.Errorf("width at a quarter: %+v", w)
	}
	if f := styleOf(child).Font.Size; !nearf(f, 12.5) {
		t.Errorf("the child inherits the moving font size: %v", f)
	}
	if p := styleOf(b).Padding.Left; !nearf(p.Px, 12.5) {
		t.Errorf("an em follows the moving font size: %+v", p)
	}
	tr.Step(0.5)
	tr.Compute(root, sheets)
	b.RemoveClass("on")
	tr.Compute(root, sheets)
	tr.Step(0.25)
	tr.Compute(root, sheets)
	if w := styleOf(b).Size.Width; !nearf(w.Px, 150) {
		t.Errorf("a reversal shortened: %+v", w)
	}
	tr.Step(1)
	tr.Compute(root, sheets)
	if w := styleOf(b).Size.Width; !nearf(w.Px, 100) || tr.Running(b) {
		t.Errorf("over: %+v", w)
	}
}

func TestATransitionDoesNotRunBetweenValuesThatDontInterpolate(t *testing.T) {
	tr, root, b, sheets := transitionPage(t, `button { width: 100px; text-align: left; transition: all 1s linear }
button.on { width: auto; text-align: right }`)
	b.AddClass("on")
	tr.Compute(root, sheets)
	if s := styleOf(b); s.Size.Width.Kind != computed.Auto || s.TextAlign != computed.Right || tr.Running(b) {
		t.Errorf("auto and a keyword show at once: %+v %v", s.Size.Width, s.TextAlign)
	}
}

func TestVisibilityTransitionsAsCSSSays(t *testing.T) {
	tr, root, b, sheets := transitionPage(t,
		`button { transition: visibility 1s linear } button.on { visibility: hidden }`)
	b.AddClass("on")
	tr.Compute(root, sheets)
	tr.Step(0.9)
	tr.Compute(root, sheets)
	if !styleOf(b).Visible {
		t.Error("visible until the end")
	}
	tr.Step(0.2)
	tr.Compute(root, sheets)
	if styleOf(b).Visible {
		t.Error("hidden once over")
	}
}

func TestAKeyframeInterpolatesTheBoxsLooks(t *testing.T) {
	tr, root, d, sheets := animationPage(t, `@keyframes f {
  from { font-size: 10px; border-radius: 0; background-position: right 10px top; letter-spacing: normal;
    z-index: 0; line-height: 1 }
  to { font-size: 20px; border-radius: 10px; background-position: 0 0; letter-spacing: 10px; z-index: 3;
    line-height: 3 } }
div { position: relative; padding-top: 2em; animation: f 1s linear }`)
	tr.Step(0.35)
	tr.Compute(root, sheets)
	s := styleOf(d)
	if !nearf(s.Font.Size, 13.5) || !nearf(s.Radius.TopLeft.Width.Px, 3.5) || !nearf(s.LetterGap(), 3.5) ||
		s.ZIndex != 1 || !nearf(s.LineHeight.Factor, 1.7) {
		t.Errorf("at 0.35: size %v radius %+v spacing %v z %v line %+v", s.Font.Size, s.Radius.TopLeft,
			s.LetterGap(), s.ZIndex, s.LineHeight)
	}
	if !nearf(s.Padding.Top.Px, 27) {
		t.Errorf("an em follows the animated font size: %+v", s.Padding.Top)
	}
	if p := s.BackgroundLayer(0).Position.X; !nearf(p.Percent, 65) || !nearf(p.Px, -6.5) {
		t.Errorf("background-position: %+v", p)
	}
}

func TestASubgridFlips(t *testing.T) {
	tr, root, d, sheets := animationPage(t, `@keyframes f { from { grid-template-columns: 10px 20px }
  to { grid-template-columns: subgrid } }
@keyframes g { from { grid-template-rows: 10px 20px } to { grid-template-rows: 30px 40px } }
div { display: grid; animation: f 1s linear, g 1s linear }`)
	tr.Step(0.35)
	tr.Compute(root, sheets)
	s := styleOf(d)
	if s.Subgrid.Width || len(s.Columns) != 2 || !nearf(s.Columns[0].Tracks[0].Min.Px, 10) {
		t.Errorf("before half, the tracks: %+v %v", s.Columns, s.Subgrid.Width)
	}
	if !nearf(s.Rows[0].Tracks[0].Min.Px, 17) {
		t.Errorf("two track lists interpolate: %+v", s.Rows)
	}
	tr.Step(0.3)
	tr.Compute(root, sheets)
	if !styleOf(d).Subgrid.Width {
		t.Error("past half, subgrid")
	}
}

func TestALightDarkColourMovesBetweenWhatItResolvesTo(t *testing.T) {
	tr, root, b, sheets := transitionPage(t, `button { color-scheme: light; background-color: light-dark(#000, #f00);
  transition: background-color 1s linear } button.on { background-color: light-dark(#fff, #00f) }`)
	b.AddClass("on")
	tr.Compute(root, sheets)
	tr.Step(0.5)
	tr.Compute(root, sheets)
	srgbNear(t, "halfway in the light scheme", shown(b).Background, [4]float32{0.5, 0.5, 0.5, 1})
}
