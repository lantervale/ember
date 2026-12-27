package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/kept"
)

// overlapping is a square, .dot, under one that comes after it, .over.
const overlapping = `
.dot,
.over {
	position: absolute;
	left: 10px;
	top: 10px;
	width: 40px;
	height: 40px;
	animation: none;
}
.over {
	left: 20px;
	background-color: blue;
}
.dot {
	background-color: red;
}
`

func TestAChangeOfWhatAContextIsToThePageShowsAsAWholePaint(t *testing.T) {
	for name, css := range map[string]string{
		"stops being a context": `
.dot {
	position: static;
	opacity: .5;
}
.dot.on {
	opacity: 1;
}
`,
		"starts being a context": `
.dot {
	position: static;
}
.dot.on {
	opacity: .5;
}
`,
		"another z-index": `
.dot {
	z-index: 1;
}
.dot.on {
	z-index: 3;
}
.over {
	z-index: 2;
}
`,
		"starts to mix": `
.dot {
	z-index: 1;
}
.dot.on {
	mix-blend-mode: multiply;
}
`,
		"stops mixing": `
.dot {
	z-index: 1;
	mix-blend-mode: multiply;
}
.dot.on {
	mix-blend-mode: normal;
}
`,
	} {
		t.Run(name, func(t *testing.T) {
			defer kept.Set(kept.Check, func(what string) { t.Error(what[:min(len(what), 120)]) })()
			doc, _, w := pulsing(t, overlapping+css)

			doc.Body().Children()[1].AddClass("on")

			w.RunFrames(5)
		})
	}
}

func TestAnAnimationThatEndsOrPassesNoContextShowsAsAWholePaint(t *testing.T) {
	for name, css := range map[string]string{
		"a filter ends over a blend": `
@keyframes blur {
	from { filter: none; }
	to { filter: blur(9px); }
}
.dot {
	animation: blur .3s linear 1;
}
.dot::before {
	content: 'x';
	mix-blend-mode: multiply;
}
`,
		"a fade in ends": `
@keyframes fade {
	from { opacity: 0; }
	to { opacity: 1; }
}
.dot {
	position: static;
	animation: fade .3s linear 1;
}
`,
		"an opacity stays at 1 for a while": `
@keyframes dip {
	0% { opacity: .5; }
	40% { opacity: 1; }
	60% { opacity: 1; }
	100% { opacity: .5; }
}
.dot {
	position: static;
	animation: dip .5s linear infinite;
}
`,
	} {
		t.Run(name, func(t *testing.T) {
			defer kept.Set(kept.Check, func(what string) { t.Error(what[:min(len(what), 120)]) })()
			_, _, w := pulsing(t, overlapping+css)

			w.RunFrames(40)
		})
	}
}

func TestAChangeInsideAContextStillDrawsItAlone(t *testing.T) {
	doc, _, w := pulsing(t, overlapping+`
.dot {
	z-index: 1;
}
.dot.on {
	background-color: green;
}
`)
	repaints, rebuilt := repaintsIn(w), rebuiltIn(w)

	doc.Body().Children()[1].AddClass("on")
	w.RunFrames(3)

	assert.Equal(t, 0, repaintsIn(w)-repaints, "no whole paint")
	assert.Equal(t, 1, rebuiltIn(w)-rebuilt, "the square drawn again alone")
}
