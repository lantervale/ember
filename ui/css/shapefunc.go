package css

import (
	"errors"
	"fmt"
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

// shapeFunction reads shape()'s arguments into c: from a position, then
// its commands, all split by commas.
func (r shapeReader) shapeFunction(c *computed.ClipPath, args []Component) error {
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	if len(parts) < 2 {
		return errors.New("shape() needs a start and a command")
	}

	first := parts[0]
	if len(first) > 0 && isWord(first[0], "nonzero", "evenodd") {
		c.EvenOdd = isWord(first[0], "evenodd")
		first = first[1:]
	}
	if len(first) < 2 || !isWord(first[0], "from") {
		return errors.New("shape() starts from a position")
	}
	start, err := readPlaceAt(r.x, first[1:])
	if err != nil {
		return err
	}
	c.Start = start

	for _, part := range parts[1:] {
		command, commandErr := r.shapeCommand(part)
		if commandErr != nil {
			return commandErr
		}
		c.Commands = append(c.Commands, command)
	}
	return nil
}

// shapeCommand reads one command of shape(): its name, to or by, where
// it goes, then what the command takes after it.
func (r shapeReader) shapeCommand(v []Component) (computed.ShapeCommand, error) {
	var cmd computed.ShapeCommand
	if len(v) == 0 {
		return cmd, errors.New("an empty shape command")
	}
	op, ok := shapeOps[strings.ToLower(v[0].Text)]
	if v[0].Kind != Ident || !ok {
		return cmd, fmt.Errorf("unknown shape command %q", v[0].String())
	}
	cmd.Op = op
	if op == computed.ShapeClose {
		if len(v) != 1 {
			return cmd, errors.New("close takes nothing")
		}
		return cmd, nil
	}
	if len(v) < 3 || !isWord(v[1], "to", "by") {
		return cmd, fmt.Errorf("%s goes to or by a point", v[0].Text)
	}
	cmd.By = isWord(v[1], "by")

	rest := v[2:]
	switch op {
	case computed.ShapeHLine, computed.ShapeVLine:
		return cmd, r.lineTarget(&cmd, rest)
	case computed.ShapeCurve, computed.ShapeSmooth:
		return cmd, r.curve(&cmd, rest)
	case computed.ShapeArc:
		return cmd, r.arc(&cmd, rest)
	case computed.ShapeMove, computed.ShapeLine, computed.ShapeClose:
	}
	point, err := r.point(rest, cmd.By)
	cmd.To = point
	return cmd, err
}

// point reads a position for a command to a point, or a pair of
// lengths for one by an offset.
func (r shapeReader) point(v []Component, by bool) ([2]computed.Length, error) {
	if !by {
		return readPlaceAt(r.x, v)
	}
	var pair [2]computed.Length
	if len(v) != 2 {
		return pair, errors.New("an offset is two lengths")
	}
	for i, c := range v {
		l, err := r.length(c, lengthPercent)
		if err != nil {
			return pair, err
		}
		pair[i] = l
	}
	return pair, nil
}

// lineTarget reads where an hline or a vline goes: a length, or to an
// edge of the box by its keyword.
func (r shapeReader) lineTarget(cmd *computed.ShapeCommand, v []Component) error {
	if len(v) != 1 {
		return errors.New("a line along an axis takes one length")
	}
	axis := 0
	if cmd.Op == computed.ShapeVLine {
		axis = 1
	}
	edge, isEdge := lineEdges[axis][strings.ToLower(v[0].Text)]
	if !cmd.By && v[0].Kind == Ident && isEdge {
		cmd.To[axis] = computed.Length{Kind: computed.Fixed, Percent: edge, IsPercent: true}
		return nil
	}
	l, err := r.length(v[0], lengthPercent)
	cmd.To[axis] = l
	return err
}

// curve reads a curve's or a smooth's end, then its control points after
// with, split by a slash.
func (r shapeReader) curve(cmd *computed.ShapeCommand, v []Component) error {
	end := len(v)
	for i, c := range v {
		if isWord(c, "with") {
			end = i
			break
		}
	}
	point, err := r.point(v[:end], cmd.By)
	if err != nil {
		return err
	}
	cmd.To = point

	if end == len(v) {
		if cmd.Op == computed.ShapeCurve {
			return errors.New("a curve needs a control point")
		}
		return nil
	}
	controls := splitOn(v[end+1:], isSlash)
	most := 2
	if cmd.Op == computed.ShapeSmooth {
		most = 1
	}
	if len(controls) > most {
		return fmt.Errorf("expected %d control points at most", most)
	}
	for i, control := range controls {
		read, controlErr := r.control(control, cmd.By)
		if controlErr != nil {
			return controlErr
		}
		cmd.Control[i] = read
		cmd.Controls++
	}
	return nil
}

// control reads a control point: an offset from start, end or origin, or
// a position from the box's top-left; the command's own anchor, start
// for one by an offset and origin for one to a point, is its default.
func (r shapeReader) control(v []Component, by bool) (computed.ShapeControl, error) {
	var control computed.ShapeControl
	ownAnchor := computed.ControlFromOrigin
	if by {
		ownAnchor = computed.ControlFromStart
	}
	anchor := ownAnchor
	if n := len(v); n >= 2 && isWord(v[n-2], "from") {
		named, ok := controlAnchors[strings.ToLower(v[n-1].Text)]
		if !ok {
			return control, fmt.Errorf("a control point is from start, end or origin, found %q", v[n-1].String())
		}
		anchor = named
		v = v[:n-2]
	}

	var err error
	if len(v) == 2 && lengthPercent(v[0]) == nil && lengthPercent(v[1]) == nil {
		control.At, err = r.point(v, true)
	} else {
		control.At, err = readPlaceAt(r.x, v)
		anchor = computed.ControlFromOrigin
	}

	if anchor != ownAnchor {
		control.From = anchor
	}
	return control, err
}

// arc reads an arc's end, then after of its radii and, in any order, its
// direction, its size and its rotation.
func (r shapeReader) arc(cmd *computed.ShapeCommand, v []Component) error {
	of := -1
	for i, c := range v {
		if isWord(c, "of") {
			of = i
			break
		}
	}
	if of < 0 {
		return errors.New("an arc needs its radius after of")
	}
	point, err := r.point(v[:of], cmd.By)
	if err != nil {
		return err
	}
	cmd.To = point

	rest := v[of+1:]
	radii := 0
	for radii < len(rest) && radii < 2 && lengthPercent(rest[radii]) == nil {
		radius, _ := r.length(rest[radii], lengthPercent)
		cmd.Radius[radii] = radius
		radii++
	}
	if radii == 0 {
		return errors.New("an arc needs a radius")
	}
	if radii == 1 {
		cmd.Radius[1] = cmd.Radius[0]
	}
	return r.arcFlags(cmd, rest[radii:])
}

func (r shapeReader) arcFlags(cmd *computed.ShapeCommand, v []Component) error {
	turned, sized, rotated := false, false, false
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch {
		case isWord(c, "cw", "ccw") && !turned:
			cmd.CW, turned = isWord(c, "cw"), true
		case isWord(c, "large", "small") && !sized:
			cmd.Large, sized = isWord(c, "large"), true
		case isWord(c, "rotate") && !rotated && i+1 < len(v):
			deg, err := rayAngle(r.x, v[i+1])
			if err != nil {
				return err
			}
			cmd.Rotate, rotated = deg, true
			i++
		default:
			return fmt.Errorf("an arc takes cw, ccw, large, small and rotate, found %q", c.String())
		}
	}
	return nil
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
