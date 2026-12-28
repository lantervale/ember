package cascade_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// customTokens are the declarations of count custom properties.
func customTokens(count int) string {
	var declared strings.Builder
	for i := range count {
		fmt.Fprintf(&declared, "\t--token-%d: %dpx;\n", i, i)
	}

	return declared.String()
}

// animatedPage is a page of one .box in a .list under the sheet src, styled once, and
// the box.
func animatedPage(t *testing.T, src string) (*cascade.Transitions, *dom.Node, func()) {
	t.Helper()
	sheet, warns := css.Parse("probe.css", src)
	require.Empty(t, warns)

	box := element(dom.Div, []string{"box"}, dom.NewText("x"))
	box.SetAttr("data-size", "7")
	list := element(dom.Div, []string{"list"}, box)
	root := element(dom.HTML, nil, element(dom.Body, nil, list))

	tr := cascade.NewTransitions()
	tr.BrowserSheets()
	tr.SetMedia(conditions.Media{Width: 1280, Height: 800, Resolution: 1})
	compute := func() { tr.Compute(root, []*rules.Sheet{sheet}) }
	compute()

	return tr, box, compute
}

// bytesOf is what one run of work allocates, over many.
func bytesOf(work func()) uint64 {
	const runs = 50

	var before, after runtime.MemStats
	work()
	runtime.ReadMemStats(&before)
	for range runs {
		work()
	}
	runtime.ReadMemStats(&after)

	return (after.TotalAlloc - before.TotalAlloc) / runs
}

// Keyframes that set no custom property are worked out on the custom properties the
// element has: many of them, declared or inherited, cost no more than none.
//
// Not parallel: it reads what the whole program allocates.
func TestKeyframesCostNoMoreOnAnElementOfManyCustomProperties(t *testing.T) {
	const many, slack = 300, 1 << 10
	const keyframes = `
@keyframes grow {
	from {
		width: 10px;
	}

	to {
		width: 20px;
	}
}
`
	costOf := func(declared, inherited int) uint64 {
		tr, box, _ := animatedPage(t, fmt.Sprintf(`
.list {
	--listed: 1px;
%s}

.box {
	--boxed: 1px;
%s	animation: grow 10s linear;
}
`, strings.ReplaceAll(customTokens(inherited), "token", "parent"), customTokens(declared))+keyframes)

		return bytesOf(func() { tr.KeyframesAgain(box) })
	}

	few := costOf(0, 0)
	declared := costOf(many, 0)
	inherited := costOf(0, many)
	t.Logf("bytes for the keyframes of an animation: %d with two custom properties, "+
		"%d with %d declared, %d with %d inherited", few, declared, many, inherited, many)

	assert.LessOrEqual(t, declared, few+slack, "with %d declared", many)
	assert.LessOrEqual(t, inherited, few+slack, "with %d inherited", many)
}

// Working the same keyframes out again keeps nothing more, whatever sets the element's
// custom properties: what is kept once is found again.
func TestKeyframesWorkedOutAgainKeepNothingMore(t *testing.T) {
	const src = `
@keyframes step {
	to {
		--step: 9px;
		width: var(--step);
	}
}

.list {
	--listed: 1px;
}

.box {
	--step: 3px;
	animation: step 10s linear;
}
`
	tr, box, compute := animatedPage(t, src)
	box.SetAttr("style", "--written: 4px; height: var(--written)")
	compute()
	tr.KeyframesAgain(box)
	maps := tr.MapsKept()
	values, _ := tr.SubstitutedValues()

	for range 10 {
		tr.KeyframesAgain(box)
	}

	again, _ := tr.SubstitutedValues()
	assert.Equal(t, maps, tr.MapsKept(), "maps")
	assert.Equal(t, values, again, "substituted values")
}

// Keyframes read the custom properties they, the element and its other animations give,
// though the maps are kept: each case shows what it shows with nothing kept, and the
// width it declares.
//
// Not parallel: it turns the sharing off for the program.
func TestKeyframesReadTheRightCustomProperties(t *testing.T) {
	cases := map[string]struct {
		src   string
		width float32
	}{
		"a keyframe setting one": {
			src: `
@keyframes set {
	from, to {
		--u: 30px;
	}
}

.box {
	--u: 10px;
	width: var(--u);
	animation: set 10s linear;
}
`,
			width: 30,
		},
		"a keyframe reading one it sets": {
			src: `
@keyframes set {
	from, to {
		--u: 30px;
		width: var(--u);
	}
}

.box {
	--u: 10px;
	animation: set 10s linear;
}
`,
			width: 30,
		},
		"a keyframe reading one that another animation sets": {
			src: `
@keyframes other {
	from, to {
		--u: 30px;
	}
}

@keyframes reads {
	from, to {
		width: var(--u);
	}
}

.box {
	--u: 10px;
	animation: other 10s linear, reads 10s linear;
}
`,
			width: 30,
		},
		"two animations reading each other's": {
			src: `
@keyframes one {
	from, to {
		--u: var(--w);
	}
}

@keyframes other {
	from, to {
		--w: var(--u);
	}
}

.box {
	--u: 10px;
	--w: 20px;
	width: var(--u, 5px);
	animation: one 10s linear, other 10s linear;
}
`,
			width: 5,
		},
		"the element's own reading one that an animation sets": {
			src: `
@keyframes sets {
	from, to {
		--u: 30px;
	}
}

.box {
	--u: 10px;
	--w: var(--u);
	width: var(--w);
	animation: sets 10s linear;
}
`,
			width: 30,
		},
		"an important one under a keyframe": {
			src: `
@keyframes set {
	from, to {
		--u: 30px;
		width: var(--u);
	}
}

.box {
	--u: 10px !important;
	animation: set 10s linear;
}
`,
			width: 10,
		},
		"a registered one that is animated": {
			src: `
@property --r {
	syntax: "<length>";
	inherits: false;
	initial-value: 0px;
}

@keyframes moves {
	from {
		--r: 0px;
	}

	to {
		--r: 40px;
	}
}

.box {
	--r: 5px;
	width: var(--r);
	animation: moves 10s linear;
}
`,
			width: 20,
		},
		"a registered one in the font size of the keyframe": {
			src: `
@property --r {
	syntax: "<length>";
	inherits: false;
	initial-value: 0px;
}

@keyframes grows {
	from, to {
		font-size: 30px;
		width: var(--r);
	}
}

.box {
	--r: 2em;
	font-size: 10px;
	animation: grows 10s linear;
}
`,
			width: 60,
		},
		"one that reads an attribute": {
			src: `
@keyframes reads {
	from, to {
		width: var(--u);
	}
}

.box {
	--u: attr(data-size px);
	animation: reads 10s linear;
}
`,
			width: 12,
		},
		"a keyframe reading an attribute": {
			src: `
@keyframes reads {
	from, to {
		--u: attr(data-size px);
		width: var(--u);
	}
}

.box {
	--u: 1px;
	animation: reads 10s linear;
}
`,
			width: 12,
		},
	}
	const restyled = `
.restyled {
	color: red;
}
`
	shownAt := func(t *testing.T, src string) []*computed.Computed {
		t.Helper()
		tr, box, compute := animatedPage(t, src+restyled)
		var shown []*computed.Computed
		step := func(work func()) {
			work()
			compute()
			shown = append(shown, dom.Data(box).Shown)
		}
		step(func() { tr.Step(2.5) })
		step(func() { box.SetAttr("data-size", "12") })
		step(func() { box.AddClass("restyled") })
		step(func() { tr.Step(2.5) })

		return shown
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			kept := shownAt(t, c.src)

			cascade.SetMapSharingOff(true)
			defer cascade.SetMapSharingOff(false)
			apart := shownAt(t, c.src)

			for i := range kept {
				assert.True(t, apart[i].Equal(kept[i]), "step %d shows another style than with nothing kept", i)
			}
			assert.Equal(t, computed.Px(c.width), kept[len(kept)-1].Size.Width)
		})
	}
}

// A registered property in a unit of the font it gives its element keeps its initial
// value at every frame, as in Chrome: it does not grow from one to the next.
func TestAPropertyThatGivesItsOwnFontSizeDoesNotGrow(t *testing.T) {
	const sheet = `
@property --size {
	syntax: "<length>";
	inherits: false;
	initial-value: 7px;
}

@keyframes grows {
	from {
		--size: 1%[1]s;
	}

	to {
		--size: 1.5%[1]s;
	}
}

%[2]s {
	font-size: var(--size);
	animation: grows 4s linear;
}
`
	cases := []struct{ unit, on string }{
		{"em", ".box"},
		{"ex", ".box"},
		{"ch", ".box"},
		{"lh", ".box"},
		{"rem", "html"},
	}
	for _, c := range cases {
		t.Run(c.unit+" on "+c.on, func(t *testing.T) {
			tr, box, compute := animatedPage(t, fmt.Sprintf(sheet, c.unit, c.on))

			for frame := range 60 {
				tr.Step(1.0 / 60)
				compute()

				require.InDelta(t, 7, dom.Data(box).Shown.Font.Size, 0.001, "frame %d", frame)
			}
		})
	}
}

// Animations settle in as few rounds as what they read needs, at every frame: one
// where the keyframes read nothing that moves, though they count the element's
// siblings, two where they read what another animation sets.
func TestAnimationsSettleInFewRounds(t *testing.T) {
	const frames = `
@property --n {
	syntax: "<number>";
	inherits: false;
	initial-value: 0;
}

@keyframes placed {
	from {
		--n: sibling-index();
		top: calc(10px * sibling-index());
	}

	to {
		--n: 9;
		top: 90px;
	}
}

@keyframes moves {
	from {
		width: var(--u);
	}

	to {
		width: 90px;
	}
}

@keyframes sets {
	from {
		--n: 0;
	}

	to {
		--n: 90;
	}
}

@keyframes reads {
	from, to {
		width: calc(var(--n) * 1px);
	}
}
`
	cases := map[string]struct {
		declared string
		rounds   int
	}{
		"keyframes that read what stands": {
			declared: "--u: 10px; animation: moves 10s linear;",
			rounds:   1,
		},
		"keyframes that count siblings": {
			declared: "animation: placed 10s linear;",
			rounds:   1,
		},
		"keyframes that read what another sets": {
			declared: "animation: sets 10s linear, reads 10s linear;",
			rounds:   2,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			tr, _, compute := animatedPage(t, frames+".box { "+c.declared+" }")

			for frame := range 5 {
				tr.Step(0.5)
				compute()

				assert.LessOrEqual(t, tr.Rounds(), c.rounds, "frame %d", frame)
			}
		})
	}
}
