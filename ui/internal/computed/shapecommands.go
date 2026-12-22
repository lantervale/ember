package computed

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/geom"
)

// ShapeOp is a command of shape().
type ShapeOp uint8

const (
	ShapeMove ShapeOp = iota
	ShapeLine
	ShapeHLine
	ShapeVLine
	ShapeCurve
	ShapeSmooth
	ShapeArc
	ShapeClose
)

// ControlAnchor is what a control point of shape() is measured from.
type ControlAnchor uint8

const (
	// ControlDefault is the command's own: the box's top-left for a
	// command to a point, the command's start for one by an offset.
	ControlDefault ControlAnchor = iota
	ControlFromStart
	ControlFromEnd
	ControlFromOrigin
)

// ShapeControl is a control point of a curve or a smooth command.
type ShapeControl struct {
	At   [2]Length
	From ControlAnchor
}

// ShapeCommand is one command of shape(): To is where it goes, from the
// box's top-left, or by how much from where it starts when By; an hline
// reads To[0] and a vline To[1]. A curve has one or two Controls, a
// smooth none or one (Controls says how many). An arc has Radius, its
// rotation in degrees, and goes clockwise when CW, the larger way round
// when Large.
type ShapeCommand struct {
	Op       ShapeOp
	By       bool
	To       [2]Length
	Control  [2]ShapeControl
	Controls uint8
	Radius   [2]Length
	Rotate   float32
	CW       bool
	Large    bool
}

// ShapeData is shape()'s commands as SVG path data in a box of w×h, every
// command absolute, from the box's top-left.
func (c *ClipPath) ShapeData(w, h float32) string {
	d := shapeDrawing{w: w, h: h}
	d.cur = d.point(c.Start)
	d.subpath = d.cur
	d.write("M", d.cur)
	for _, cmd := range c.Commands {
		d.command(cmd)
	}
	return strings.Join(d.out, " ")
}

// shapeDrawing writes shape()'s commands as path data, where the pen is
// and where its subpath began.
type shapeDrawing struct {
	w, h         float32
	cur, subpath geom.Vec2
	out          []string
}

func (d *shapeDrawing) point(p [2]Length) geom.Vec2 {
	return geom.V2(p[0].At(d.w), p[1].At(d.h))
}

// end is where cmd goes: its point, or its offset from the pen.
func (d *shapeDrawing) end(cmd ShapeCommand) geom.Vec2 {
	p := d.point(cmd.To)
	if cmd.By {
		return d.cur.Add(p)
	}
	return p
}

func (d *shapeDrawing) write(command string, points ...geom.Vec2) {
	d.out = append(d.out, command)
	for _, p := range points {
		d.out = append(d.out, number(p.X), number(p.Y))
	}
}

func number(v float32) string {
	return strconv.FormatFloat(float64(v), 'f', -1, 32)
}

func (d *shapeDrawing) command(cmd ShapeCommand) {
	switch cmd.Op {
	case ShapeClose:
		d.out = append(d.out, "Z")
		d.cur = d.subpath
		return
	case ShapeHLine:
		x := cmd.To[0].At(d.w)
		if cmd.By {
			x += d.cur.X
		}
		d.cur = geom.V2(x, d.cur.Y)
		d.out = append(d.out, "H", number(x))
		return
	case ShapeVLine:
		y := cmd.To[1].At(d.h)
		if cmd.By {
			y += d.cur.Y
		}
		d.cur = geom.V2(d.cur.X, y)
		d.out = append(d.out, "V", number(y))
		return
	case ShapeMove, ShapeLine, ShapeCurve, ShapeSmooth, ShapeArc:
	}

	end := d.end(cmd)
	switch cmd.Op {
	case ShapeMove:
		d.write("M", end)
		d.subpath = end
	case ShapeCurve, ShapeSmooth:
		d.curve(cmd, end)
	case ShapeArc:
		d.arc(cmd, end)
	case ShapeLine, ShapeHLine, ShapeVLine, ShapeClose:
		d.write("L", end)
	}
	d.cur = end
}

// curve writes a curve as a quadratic of one control point or a cubic of
// two, a smooth as a smooth quadratic or, given a control, a smooth cubic.
func (d *shapeDrawing) curve(cmd ShapeCommand, end geom.Vec2) {
	points := make([]geom.Vec2, 0, cmd.Controls+1)
	for i := range cmd.Controls {
		points = append(points, d.control(cmd, cmd.Control[i], end))
	}
	points = append(points, end)

	smooth := [3]string{"T", "S", ""}
	curve := [3]string{"", "Q", "C"}
	command := curve[cmd.Controls]
	if cmd.Op == ShapeSmooth {
		command = smooth[cmd.Controls]
	}
	d.write(command, points...)
}

// control is a control point in the box: from the box's top-left, the
// command's start or its end.
func (d *shapeDrawing) control(cmd ShapeCommand, c ShapeControl, end geom.Vec2) geom.Vec2 {
	at := d.point(c.At)
	from := c.From
	if from == ControlDefault && cmd.By {
		from = ControlFromStart
	}
	switch from {
	case ControlFromStart:
		return d.cur.Add(at)
	case ControlFromEnd:
		return end.Add(at)
	case ControlDefault, ControlFromOrigin:
	}
	return at
}

// arc writes an arc as SVG's: its radii against the box's width and
// height, its rotation, the larger way round and clockwise as flags.
func (d *shapeDrawing) arc(cmd ShapeCommand, end geom.Vec2) {
	flag := func(on bool) string {
		if on {
			return "1"
		}
		return "0"
	}
	d.out = append(d.out, "A",
		number(cmd.Radius[0].At(d.w)),
		number(cmd.Radius[1].At(d.h)),
		number(cmd.Rotate),
		flag(cmd.Large),
		flag(cmd.CW),
		number(end.X),
		number(end.Y),
	)
}
