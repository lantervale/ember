package css

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
)

// hiding are the rules of the random pages with hidden parts: one hides, one shows a box of
// its own round what it holds, and one moves what it holds, as it shows and as it hides.
const hiding = `
	.hid { display: none }
	.box::before { content: "b" }
	.box { width: 10vw; container-type: inline-size }
	.moves { transition: margin-top 1s, display 1s; animation: drift 2s infinite }
	.lasts { transition: display 1s allow-discrete }
	@starting-style { .moves { margin-top: 40px } }
	@keyframes drift { to { padding-left: 30px } }
`

// hidesOrShows has a random element of root get or lose one of the classes of hiding.
func hidesOrShows(r *rand.Rand, root *dom.Node) string {
	all := elements(root)[1:]
	n := all[r.IntN(len(all))]
	class := []string{"hid", "hid", "hid", "box", "moves", "lasts"}[r.IntN(6)]
	if n.HasClass(class) {
		n.RemoveClass(class)

		return n.ID() + " loses " + class
	}
	n.AddClass(class)

	return n.ID() + " gets " + class
}

// leftover is what styling left on an element, text or generated node of a hidden part of
// root, "" for nothing.
func leftover(n *dom.Node, hidden bool) string {
	data := dom.Data(n)
	if hidden {
		switch {
		case data.Style != nil || data.Shown != nil:
			return n.TagName() + "#" + n.ID() + " has a style"
		case data.Before != nil || data.After != nil:
			return n.TagName() + "#" + n.ID() + " has a ::before or an ::after"
		case data.Dirty != 0 || len(data.Changed) != 0 || data.StyledState != dom.StateOf(n):
			return fmt.Sprintf("%s#%s has changes left: %v %v", n.TagName(), n.ID(), data.Dirty, data.Changed)
		case data.HasAnswers() != nil || data.AskedBelow() != nil || data.InheritedBelow() != nil:
			return n.TagName() + "#" + n.ID() + " has answers left"
		}
	}

	hides := hidden || !n.IsText() && data.Style.Display == computed.DisplayNone
	if hides && (data.AskedBelow() != nil || data.InheritedBelow() != nil) {
		return n.TagName() + "#" + n.ID() + " keeps what its children asked, and hides them"
	}
	for _, kid := range n.Children() {
		if left := leftover(kid, hides); left != "" {
			return left
		}
	}

	return ""
}

// TestARandomPageWhosePartsHideAndShowIsStyledAsAFreshOne changes random pages step by step,
// some of whose parts hide and show with transitions and animations running: what shows is
// styled as on the same page made at once, once all of it has stopped, and what is hidden
// keeps nothing.
func TestARandomPageWhosePartsHideAndShowIsStyledAsAFreshOne(t *testing.T) {
	t.Parallel()

	const (
		rounds = 400
		steps  = 14
	)
	for seed := range uint64(rounds) {
		srcs := twoSheetsOf(rand.New(rand.NewPCG(seed, 23)), randomHasSelector)
		srcs = append(srcs, hiding)
		still := slices.Concat(srcs, []string{"* { transition: none !important; animation: none !important }"})
		root := randomPage(rand.New(rand.NewPCG(seed, 25)))
		r := rand.New(rand.NewPCG(seed, 29))
		moving, stopped := NewTransitions(), parsedSheets(t, still)
		sheets := parsedSheets(t, srcs)
		moving.Compute(root, sheets)
		var log []string
		var away []*dom.Node
		for step := range steps {
			for range 1 + r.IntN(3) {
				var said string
				if r.IntN(2) == 0 {
					said = hidesOrShows(r, root)
				} else {
					said, away = randomChange(r, root, away)
				}
				log = append(log, said)
			}
			fail := func(what string) {
				t.Helper()
				t.Fatalf("seed %d, step %d: %s\n%s\n%s", seed, step, what, strings.Join(srcs, "\n"),
					strings.Join(log, "\n"))
			}

			moving.Compute(root, sheets)
			if left := leftover(root, false); left != "" {
				fail(left)
			}
			moving.Step(float32(r.IntN(3)) * 0.3)
			moving.Compute(root, sheets)
			if left := leftover(root, false); left != "" {
				fail(left)
			}

			if step%3 != 2 {
				continue
			}
			moving.Compute(root, stopped)
			moving.Step(10)
			moving.Compute(root, stopped)
			fresh := likeOf(root)
			NewTransitions().Compute(fresh, parsedSheets(t, still))
			if unlike := unlikeIn(root, fresh); unlike != "" {
				fail(unlike + " is styled otherwise than on a fresh page")
			}
			moving.Compute(root, sheets)
		}
	}
}

// TestAStyleAskedInAHiddenPartIsTheOneItWouldHave compares it with the same page where
// nothing hides, and finds nothing left on the page once it is asked.
func TestAStyleAskedInAHiddenPartIsTheOneItWouldHave(t *testing.T) {
	t.Parallel()

	const rounds = 300
	for seed := range uint64(rounds) {
		srcs := twoSheetsOf(rand.New(rand.NewPCG(seed, 33)), randomHasSelector)
		boxes := ".box::before { content: 'b' } .box { width: 10vw; margin-left: 3em }"
		root := randomPage(rand.New(rand.NewPCG(seed, 35)))
		r := rand.New(rand.NewPCG(seed, 39))
		for range 12 {
			hidesOrShows(r, root)
		}
		shown := likeOf(root)
		hides, shows := NewTransitions(), NewTransitions()
		hides.SetMedia(conditions.Media{Width: 800, Height: 600})
		shows.SetMedia(conditions.Media{Width: 800, Height: 600})
		hides.Compute(root, parsedSheets(t, append(srcs, boxes, ".hid { display: none }")))
		shows.Compute(shown, parsedSheets(t, append(srcs, boxes)))

		want := elements(shown)
		for i, n := range elements(root) {
			if n.HasClass("hid") {
				continue
			}
			got := hides.Element(n).Style()
			if got == nil || !got.Equal(dom.Data(want[i]).Style) {
				t.Fatalf("seed %d: %s#%s.%v is asked for another style than it would have\n%s",
					seed, n.TagName(), n.ID(), dom.ClassNames(n), strings.Join(srcs, "\n"))
			}
			if left := leftover(root, false); left != "" {
				t.Fatalf("seed %d: after a question, %s", seed, left)
			}
		}
	}
}

// What stands in a hidden part ends its transitions, and tells of it.
func TestAPartThatHidesEndsTheTransitionsInIt(t *testing.T) {
	moving := el(dom.P, "", "moving")
	part := with(el(dom.Div, ""), moving)
	root := with(el(dom.Div, ""), part)
	sheets := []*Sheet{sheet(t, `
		.hid { display: none }
		.moving { transition: margin-top 1s; margin-top: 0 }
		.moving.down { margin-top: 50px }`)}
	tr := NewTransitions()
	tr.Compute(root, sheets)
	moving.AddClass("down")
	tr.Compute(root, sheets)
	tr.Step(0.2)
	if !tr.Running(moving) {
		t.Fatal("nothing moves before the part hides")
	}

	part.AddClass("hid")
	tr.Compute(root, sheets)
	if tr.Running(moving) || tr.Active() {
		t.Error("the transition runs on in a hidden part")
	}

	part.RemoveClass("hid")
	tr.Compute(root, sheets)
	if got := styleOf(moving).Margin.Top.Px; got != 50 || tr.Running(moving) {
		t.Errorf("shown again, it is at %v and moves: %v; want 50, still", got, tr.Running(moving))
	}
}

// A menu asked for its width while hidden, then shown, is measured in the window as it is.
func TestAMenuAskedWhileHiddenIsMeasuredAnewOnceItShows(t *testing.T) {
	item := el(dom.P, "", "item")
	menu := with(el(dom.Div, "", "hid"), item)
	root := with(el(dom.Div, ""), menu)
	sheets := []*Sheet{sheet(t, `.hid { display: none } .item { margin-left: 10vw }`)}
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 800, Height: 600})
	tr.Compute(root, sheets)
	left := func() string {
		value, _ := inspect(tr.Element(item)).ComputedValue("margin-left")

		return value
	}
	if got := left(); got != "80px" {
		t.Fatalf("hidden, its margin is %s, want 80px", got)
	}

	menu.RemoveClass("hid")
	tr.Compute(root, sheets)
	left()
	tr.SetMedia(Media{Width: 400, Height: 600})
	tr.Compute(root, sheets)
	if got := left(); got != "40px" {
		t.Errorf("shown in a smaller window, its margin is %s, want 40px", got)
	}
}

// A container that shows again has no size until it is laid out, as a new one.
func TestAContainerThatShowsAgainHasNoSizeYet(t *testing.T) {
	inside := el(dom.P, "", "inside")
	box := with(el(dom.Div, "", "box"), inside)
	root := with(el(dom.Div, ""), box)
	sheets := []*Sheet{sheet(t, `
		.hid { display: none }
		.box { container-type: inline-size }
		.inside { margin-top: 0 }
		@container (min-width: 500px) { .inside { margin-top: 9px } }`)}
	tr := NewTransitions()
	tr.Compute(root, sheets)
	tr.Requery(func(*dom.Node) (float32, float32, bool) { return 800, 100, true })
	tr.Compute(root, sheets)
	if got := styleOf(inside).Margin.Top.Px; got != 9 {
		t.Fatalf("in a wide box, the margin is %v, want 9", got)
	}

	root.AddClass("hid")
	tr.Compute(root, sheets)
	root.RemoveClass("hid")
	tr.Compute(root, sheets)
	if got := styleOf(inside).Margin.Top.Px; got != 0 {
		t.Errorf("shown again, not laid out yet, the margin is %v, want 0", got)
	}
}

// An animation a script runs moves nothing while its element is hidden, and shows once the
// element does.
func TestAScriptsAnimationInAHiddenPartMovesNothing(t *testing.T) {
	item := el(dom.P, "", "item")
	menu := with(el(dom.Div, ""), item)
	root := with(el(dom.Div, ""), menu)
	sheets := []*Sheet{sheet(t, `.hid { display: none } .item { opacity: 0.8; margin-top: 0 }`)}
	tr := NewTransitions()
	tr.Compute(root, sheets)
	frames := []ScriptKeyframe{
		{Offset: 0, Declarations: "opacity: 0; margin-top: 0"},
		{Offset: 1, Declarations: "opacity: 1; margin-top: 20px"},
	}
	timing := ScriptTiming{Duration: 100, Iterations: 1, Fill: "forwards", Easing: "linear"}
	tr.Animate(item, TypedKeyframes(frames), TypedTiming(timing)).Seek(50, true)
	tr.Compute(root, sheets)
	if got := styleOf(item).Margin.Top.Px; got != 10 {
		t.Fatalf("halfway, its margin is %v, want 10", got)
	}

	menu.AddClass("hid")
	tr.Compute(root, sheets)
	for _, name := range []string{"opacity", "margin-top"} {
		if _, moves := tr.Element(item).MovingStyle(name); moves {
			t.Errorf("%s moves in a hidden part", name)
		}
	}

	menu.RemoveClass("hid")
	tr.Compute(root, sheets)
	if got := styleOf(item).Margin.Top.Px; got != 10 {
		t.Errorf("shown again, its margin is %v, want 10", got)
	}
}
