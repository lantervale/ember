package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/paint"
)

// barStates keeps, on the scroll container whose styled bars are under
// the pointer at, the part it is on and the one the left button presses,
// as Chrome does for its parts' :hover and :active: a part pressed stays
// so until the button is let go, and the part under the pointer stays
// the thumb while the thumb is dragged. hit is the box under the pointer.
func (d *Document) barStates(in *input.State, at geom.Vec2, hit *box.Box) {
	if d.tree == nil {
		return
	}
	var on *Node
	part := computed.NoBarPart
	for _, b := range scrollContainers(hit) {
		if p := paint.BarsOf(b, origin(b)).PartAt(at); p != computed.NoBarPart {
			on, part = b.Node, p
			break
		}
	}
	held := d.barHeld
	if held != nil && dom.Data(held).BarPressed().Part() == computed.BarThumb && in.Down(input.MouseLeft) {
		on, part = held, dom.Data(held).BarPressed()
	}
	if d.barOn != nil && d.barOn != on {
		d.setBarState(d.barOn, hoveredBar(), computed.NoBarPart)
	}
	d.barOn = on
	if on != nil {
		d.setBarState(on, hoveredBar(), part)
	}
	pressed := pressedBar()
	switch {
	case in.Pressed(input.MouseLeft) && on != nil:
		if held != nil && held != on {
			d.setBarState(held, pressed, computed.NoBarPart)
		}
		d.barHeld = on
		d.setBarState(on, pressed, part)
	case held != nil && !in.Down(input.MouseLeft):
		d.barHeld = nil
		d.setBarState(held, pressed, computed.NoBarPart)
	}
}

// barState is one of the two bar parts a node's pipeline keeps.
type barState struct {
	part func(*dom.Pipeline) computed.BarPart
	set  func(*dom.Pipeline, computed.BarPart)
}

func hoveredBar() barState {
	return barState{(*dom.Pipeline).BarHover, (*dom.Pipeline).SetBarHover}
}

func pressedBar() barState {
	return barState{(*dom.Pipeline).BarPressed, (*dom.Pipeline).SetBarPressed}
}

// setBarState sets the part state names in n's pipeline to part, and has
// css restyle what reads it: n, or for the viewport's bars, whose parts
// body's or the root's rules style, both.
func (d *Document) setBarState(n *Node, state barState, part computed.BarPart) {
	data := dom.Data(n)
	was := state.part(data)
	if was == part {
		return
	}

	stale := data.BarsStale()
	stale.Mark(was)
	stale.Mark(part)
	data.SetBarsStale(stale)
	state.set(data, part)
	dom.Invalidate(n, dom.BarsMoved)
	if was.Part() == computed.BarThumb || part.Part() == computed.BarThumb {
		dom.Invalidate(n, dom.ThumbMoved)
	}
	if n == d.top() && d.pageBody() != nil {
		dom.Invalidate(d.pageBody(), dom.BarsMoved)
	}
}
