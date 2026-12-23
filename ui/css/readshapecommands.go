package css

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// specifiedCommand is one command of shape() as declared, as
// computed.ShapeCommand holds it once resolved.
type specifiedCommand struct {
	op       computed.ShapeOp
	by       bool
	to       [2]specifiedLength
	control  [2]specifiedControl
	controls uint8
	radius   [2]specifiedLength
	rotate   Dim
	cw       bool
	large    bool
}

// specifiedControl is a control point of a curve as declared.
type specifiedControl struct {
	at   [2]specifiedLength
	from computed.ControlAnchor
}

// readShapeFunction reads shape()'s arguments into s: from a position,
// then its commands, all split by commas.
func readShapeFunction(s *specifiedShape, args []Component) error {
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	if len(parts) < 2 {
		return errors.New("shape() needs a start and a command")
	}
	first := parts[0]
	if len(first) > 0 && isWord(first[0], "nonzero", "evenodd") {
		s.evenOdd = isWord(first[0], "evenodd")
		first = first[1:]
	}
	if len(first) < 2 || !isWord(first[0], "from") {
		return errors.New("shape() starts from a position")
	}
	start, err := readPlace(first[1:])
	if err != nil {
		return err
	}
	s.start = start
	for _, part := range parts[1:] {
		command, commandErr := readShapeCommand(part)
		if commandErr != nil {
			return commandErr
		}
		s.commands = append(s.commands, command)
	}

	return nil
}

// readShapeCommand reads one command of shape(): its name, to or by,
// where it goes, then what the command takes after it.
func readShapeCommand(v []Component) (specifiedCommand, error) {
	var cmd specifiedCommand
	if len(v) == 0 {
		return cmd, errors.New("an empty shape command")
	}
	op, ok := shapeOps[strings.ToLower(v[0].Text)]
	if v[0].Kind != Ident || !ok {
		return cmd, fmt.Errorf("unknown shape command %q", v[0].String())
	}
	cmd.op = op
	if op == computed.ShapeClose {
		if len(v) != 1 {
			return cmd, errors.New("close takes nothing")
		}
		return cmd, nil
	}
	if len(v) < 3 || !isWord(v[1], "to", "by") {
		return cmd, fmt.Errorf("%s goes to or by a point", v[0].Text)
	}
	cmd.by = isWord(v[1], "by")
	rest := v[2:]
	switch op {
	case computed.ShapeHLine, computed.ShapeVLine:
		err := readLineTarget(&cmd, rest)

		return cmd, err
	case computed.ShapeCurve, computed.ShapeSmooth:
		err := readCurve(&cmd, rest)

		return cmd, err
	case computed.ShapeArc:
		err := readArc(&cmd, rest)

		return cmd, err
	case computed.ShapeMove, computed.ShapeLine, computed.ShapeClose:
	}
	point, err := readShapePoint(rest, cmd.by)
	cmd.to = point

	return cmd, err
}

// readShapePoint reads a position for a command to a point, or a pair of
// lengths for one by an offset.
func readShapePoint(v []Component, by bool) ([2]specifiedLength, error) {
	if !by {
		return readPlace(v)
	}
	var pair [2]specifiedLength
	if len(v) != 2 {
		return pair, errors.New("an offset is two lengths")
	}
	for i, c := range v {
		l, err := readShapeLength(c, lengthPercent)
		if err != nil {
			return pair, err
		}
		pair[i] = l
	}

	return pair, nil
}

// readLineTarget reads where an hline or a vline goes: a length, or to an
// edge of the box by its keyword.
func readLineTarget(cmd *specifiedCommand, v []Component) error {
	if len(v) != 1 {
		return errors.New("a line along an axis takes one length")
	}
	axis := 0
	if cmd.op == computed.ShapeVLine {
		axis = 1
	}
	edge, isEdge := lineEdges[axis][strings.ToLower(v[0].Text)]
	if !cmd.by && v[0].Kind == Ident && isEdge {
		cmd.to[axis] = specifiedPercent(float64(edge))
		return nil
	}
	l, err := readShapeLength(v[0], lengthPercent)
	cmd.to[axis] = l

	return err
}

// readCurve reads a curve's or a smooth's end, then its control points
// after with, split by a slash.
func readCurve(cmd *specifiedCommand, v []Component) error {
	end := len(v)
	for i, c := range v {
		if isWord(c, "with") {
			end = i
			break
		}
	}
	point, err := readShapePoint(v[:end], cmd.by)
	if err != nil {
		return err
	}
	cmd.to = point
	if end == len(v) {
		if cmd.op == computed.ShapeCurve {
			return errors.New("a curve needs a control point")
		}
		return nil
	}
	controls := splitOn(v[end+1:], isSlash)
	most := 2
	if cmd.op == computed.ShapeSmooth {
		most = 1
	}
	if len(controls) > most {
		return fmt.Errorf("expected %d control points at most", most)
	}
	for i, control := range controls {
		read, controlErr := readShapeControl(control, cmd.by)
		if controlErr != nil {
			return controlErr
		}
		cmd.control[i] = read
		cmd.controls++
	}

	return nil
}

// readShapeControl reads a control point: an offset from start, end or
// origin, or a position from the box's top-left; the command's own
// anchor, start for one by an offset and origin for one to a point, is
// its default.
func readShapeControl(v []Component, by bool) (specifiedControl, error) {
	var control specifiedControl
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
		control.at, err = readShapePoint(v, true)
	} else {
		control.at, err = readPlace(v)
		anchor = computed.ControlFromOrigin
	}
	if anchor != ownAnchor {
		control.from = anchor
	}

	return control, err
}

// readArc reads an arc's end, then after of its radii and, in any order,
// its direction, its size and its rotation.
func readArc(cmd *specifiedCommand, v []Component) error {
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
	point, err := readShapePoint(v[:of], cmd.by)
	if err != nil {
		return err
	}
	cmd.to = point
	rest := v[of+1:]
	radii := 0
	for radii < len(rest) && radii < 2 && lengthPercent(rest[radii]) == nil {
		cmd.radius[radii], _ = readShapeLength(rest[radii], lengthPercent)
		radii++
	}
	if radii == 0 {
		return errors.New("an arc needs a radius")
	}
	if radii == 1 {
		cmd.radius[1] = cmd.radius[0]
	}

	return readArcFlags(cmd, rest[radii:])
}

func readArcFlags(cmd *specifiedCommand, v []Component) error {
	turned, sized, rotated := false, false, false
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch {
		case isWord(c, "cw", "ccw") && !turned:
			cmd.cw, turned = isWord(c, "cw"), true
		case isWord(c, "large", "small") && !sized:
			cmd.large, sized = isWord(c, "large"), true
		case isWord(c, "rotate") && !rotated && i+1 < len(v):
			deg, err := readShapeAngle(v[i+1])
			if err != nil {
				return err
			}
			cmd.rotate, rotated = deg, true
			i++
		default:
			return fmt.Errorf("an arc takes cw, ccw, large, small and rotate, found %q", c.String())
		}
	}

	return nil
}
