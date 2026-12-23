//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

//nolint:gochecknoglobals // lookup table
var shapeOps = map[string]computed.ShapeOp{
	"move":   computed.ShapeMove,
	"line":   computed.ShapeLine,
	"hline":  computed.ShapeHLine,
	"vline":  computed.ShapeVLine,
	"curve":  computed.ShapeCurve,
	"smooth": computed.ShapeSmooth,
	"arc":    computed.ShapeArc,
	"close":  computed.ShapeClose,
}

//nolint:gochecknoglobals // lookup table
var controlAnchors = map[string]computed.ControlAnchor{
	kwStart:  computed.ControlFromStart,
	kwEnd:    computed.ControlFromEnd,
	"origin": computed.ControlFromOrigin,
}

// lineEdges are the keywords an hline, then a vline, goes to.
//
//nolint:gochecknoglobals // lookup table
var lineEdges = [2]map[string]float32{
	{kwLeft: 0, kwCenter: 50, kwRight: 100, "x-start": 0, "x-end": 100},
	{kwTop: 0, kwCenter: 50, kwBottom: 100, "y-start": 0, "y-end": 100},
}

// shapeFunctionArgs are shape()'s arguments as getComputedStyle writes
// them: a fill rule other than nonzero, the start, then each command.
func shapeFunctionArgs(c *computed.ClipPath) string {
	start := "from " + pointText(c.Start)
	if c.EvenOdd {
		start = "evenodd " + start
	}
	parts := []string{start}
	for _, cmd := range c.Commands {
		parts = append(parts, shapeCommandText(cmd))
	}
	return strings.Join(parts, ", ")
}

func pointText(p [2]computed.Length) string {
	return lengthValue(p[0]) + " " + lengthValue(p[1])
}

func shapeCommandText(cmd computed.ShapeCommand) string {
	name := shapeOpName(cmd.Op)
	if cmd.Op == computed.ShapeClose {
		return name
	}
	toward := "to"
	if cmd.By {
		toward = "by"
	}
	head := name + " " + toward + " "

	switch cmd.Op {
	case computed.ShapeHLine:
		return head + lengthValue(cmd.To[0])
	case computed.ShapeVLine:
		return head + lengthValue(cmd.To[1])
	case computed.ShapeCurve, computed.ShapeSmooth:
		return head + pointText(cmd.To) + controlsText(cmd)
	case computed.ShapeArc:
		return head + pointText(cmd.To) + arcText(cmd)
	case computed.ShapeMove, computed.ShapeLine, computed.ShapeClose:
	}
	return head + pointText(cmd.To)
}

func shapeOpName(op computed.ShapeOp) string {
	for name, o := range shapeOps {
		if o == op {
			return name
		}
	}
	return ""
}

func controlsText(cmd computed.ShapeCommand) string {
	if cmd.Controls == 0 {
		return ""
	}
	controls := make([]string, cmd.Controls)
	for i := range controls {
		control := cmd.Control[i]
		text := pointText(control.At)
		if control.From != computed.ControlDefault {
			text += " from " + controlAnchorName(control.From)
		}
		controls[i] = text
	}
	return " with " + strings.Join(controls, " / ")
}

func controlAnchorName(anchor computed.ControlAnchor) string {
	for name, a := range controlAnchors {
		if a == anchor {
			return name
		}
	}
	return ""
}

// arcText is an arc's radii, one when they are alike, then cw, large and
// its rotation where they are not the default.
func arcText(cmd computed.ShapeCommand) string {
	text := " of " + lengthValue(cmd.Radius[0])
	if cmd.Radius[1] != cmd.Radius[0] {
		text += " " + lengthValue(cmd.Radius[1])
	}
	if cmd.CW {
		text += " cw"
	}
	if cmd.Large {
		text += " large"
	}
	if cmd.Rotate != 0 {
		text += " rotate " + angleText(cmd.Rotate)
	}
	return text
}

// lerpShapeFunction moves two shape()s of the same commands value by
// value, an arc's direction and size by arcFlag; any other two flip.
func lerpShapeFunction(a, b computed.ClipPath, t float32) (computed.ClipPath, bool) {
	if a.Box != b.Box || a.EvenOdd != b.EvenOdd || len(a.Commands) != len(b.Commands) {
		return a, false
	}
	out := b
	out.Start = lerpPair(a.Start, b.Start, t)
	out.Commands = make([]computed.ShapeCommand, len(b.Commands))
	for i := range b.Commands {
		cmd, ok := lerpShapeCommand(a.Commands[i], b.Commands[i], t)
		if !ok {
			return a, false
		}
		out.Commands[i] = cmd
	}
	return out, true
}

func lerpShapeCommand(a, b computed.ShapeCommand, t float32) (computed.ShapeCommand, bool) {
	if a.Op != b.Op || a.By != b.By || a.Controls != b.Controls {
		return a, false
	}
	for i := range a.Controls {
		if a.Control[i].From != b.Control[i].From {
			return a, false
		}
	}

	out := a
	out.CW = arcFlag(a.CW, b.CW, t)
	out.Large = arcFlag(a.Large, b.Large, t)
	out.To = lerpPair(a.To, b.To, t)
	for i := range out.Controls {
		out.Control[i].At = lerpPair(a.Control[i].At, b.Control[i].At, t)
	}
	out.Radius = lerpPair(a.Radius, b.Radius, t)
	out.Rotate = lerpf(a.Rotate, b.Rotate, t)
	return out, true
}

// arcFlag is an arc's direction or size t of the way from a to b, as
// Chrome blends them: an end's own at or past it, set between the two
// where either is.
func arcFlag(a, b bool, t float32) bool {
	switch {
	case t <= 0:
		return a
	case t >= 1:
		return b
	}
	return a || b
}

func lerpPair(a, b [2]computed.Length, t float32) [2]computed.Length {
	var out [2]computed.Length
	for i := range out {
		out[i], _ = lerpLength(a[i], b[i], t, false)
	}
	return out
}
