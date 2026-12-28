//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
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
