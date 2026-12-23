//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
)

// pathAsShape is path p as shape(), to move with like: its first move
// the start, each later command the shape command it draws, by an offset
// where like's command at its place is one, to a point otherwise. A path
// shape() cannot say is returned as it is, and so flips.
func pathAsShape(p, like computed.ClipPath) computed.ClipPath {
	tokens := strings.Fields(p.Path)
	if len(tokens) < 3 || tokens[0] != "M" {
		return p
	}

	r := pathReader{tokens: tokens[1:], ok: true}
	start := r.point()
	r.cur, r.subpath = start, start
	out := computed.ClipPath{Shape: computed.ShapeShape, Box: p.Box, EvenOdd: p.EvenOdd, Start: pixelPair(start)}
	for len(r.tokens) > 0 && r.ok {
		by := false
		if n := len(out.Commands); n < len(like.Commands) {
			by = like.Commands[n].By
		}
		command := r.tokens[0]
		r.tokens = r.tokens[1:]
		out.Commands = append(out.Commands, r.command(command, by))
	}
	if !r.ok {
		return p
	}
	return out
}

// pathReader reads absolute path data, where its pen is and where its
// subpath began; ok turns false at what is no number.
type pathReader struct {
	tokens       []string
	cur, subpath geom.Vec2
	ok           bool
}

func (r *pathReader) number() float32 {
	if len(r.tokens) == 0 {
		r.ok = false
		return 0
	}
	v, err := strconv.ParseFloat(r.tokens[0], 32)
	r.tokens = r.tokens[1:]
	if err != nil {
		r.ok = false
	}
	return float32(v)
}

func (r *pathReader) point() geom.Vec2 {
	x := r.number()
	y := r.number()
	return geom.Vec2{X: x, Y: y}
}

// command reads one command's arguments: a point, made an offset from
// the pen when by.
func (r *pathReader) command(command string, by bool) computed.ShapeCommand {
	cmd := computed.ShapeCommand{By: by}
	from := r.cur
	switch command {
	case "M", "L":
		cmd.Op = computed.ShapeLine
		if command == "M" {
			cmd.Op = computed.ShapeMove
		}
		r.cur = r.point()
	case "H":
		cmd.Op = computed.ShapeHLine
		r.cur.X = r.number()
	case "V":
		cmd.Op = computed.ShapeVLine
		r.cur.Y = r.number()
	case "C", "Q", "S":
		cmd.Op = computed.ShapeCurve
		if command == "S" {
			cmd.Op = computed.ShapeSmooth
		}
		cmd.Control[0].At = r.offset(r.point(), from, by)
		cmd.Controls = 1
		if command == "C" {
			cmd.Control[1].At = r.offset(r.point(), from, by)
			cmd.Controls = 2
		}
		r.cur = r.point()
	case "T":
		cmd.Op = computed.ShapeSmooth
		r.cur = r.point()
	case "A":
		cmd.Op = computed.ShapeArc
		radius := r.point()
		cmd.Radius = pixelPair(radius)
		cmd.Rotate = r.number()
		cmd.Large = r.number() != 0
		cmd.CW = r.number() != 0
		r.cur = r.point()
	case "Z":
		cmd.Op = computed.ShapeClose
		r.cur = r.subpath
		return cmd
	default:
		r.ok = false
		return cmd
	}
	if cmd.Op == computed.ShapeMove {
		r.subpath = r.cur
	}
	cmd.To = r.offset(r.cur, from, by)
	return cmd
}

// offset is p in pixels, from the pen's start when by.
func (r *pathReader) offset(p, from geom.Vec2, by bool) [2]computed.Length {
	if by {
		p = p.Sub(from)
	}
	return pixelPair(p)
}

func pixelPair(p geom.Vec2) [2]computed.Length {
	return [2]computed.Length{
		{Kind: computed.Fixed, Px: p.X},
		{Kind: computed.Fixed, Px: p.Y},
	}
}
