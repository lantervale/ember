//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/dom"

// TransitionEventKind is what a TransitionEvent reports, as the DOM's
// transitionrun, transitionstart, transitionend and transitioncancel.
type TransitionEventKind uint8

const (
	TransitionRun TransitionEventKind = iota
	TransitionStart
	TransitionEnd
	TransitionCancel
)

// TransitionEvent is a transition of Node's longhand Property reaching a
// point: Elapsed is its active time then, in seconds, as the DOM event's
// elapsedTime.
type TransitionEvent struct {
	Node     *dom.Node
	Property string
	Kind     TransitionEventKind
	Elapsed  float32
}

// TransitionEvents are what the transitions did since the last call, in
// order.
func (t *Transitions) TransitionEvents() []TransitionEvent {
	told := t.told
	t.told = nil

	return told
}

// tell records r reaching the point kind.
func (t *Transitions) tell(n *dom.Node, property string, r *run, kind TransitionEventKind) {
	elapsed := clampf(-r.delay, 0, r.length)
	switch kind {
	case TransitionEnd:
		elapsed = r.length
		r.ended = true
	case TransitionCancel:
		elapsed = clampf(r.elapsed-r.delay, 0, r.length)
		r.ended = true
	case TransitionStart:
		r.started = true
	case TransitionRun:
	}

	event := TransitionEvent{Node: n, Property: property, Kind: kind, Elapsed: elapsed}
	t.told = append(t.told, event)
}

// advanced tells of r starting past its delay and ending, as far as its
// time now takes it.
func (t *Transitions) advanced(n *dom.Node, property string, r *run) {
	if !r.started && r.elapsed >= r.delay {
		t.tell(n, property, r, TransitionStart)
	}
	if !r.ended && r.over() {
		t.tell(n, property, r, TransitionEnd)
	}
}

// canceled tells of r stopped before its end.
func (t *Transitions) canceled(n *dom.Node, property string, r *run) {
	if r == nil || r.ended {
		return
	}
	t.tell(n, property, r, TransitionCancel)
}

// cancelAll tells of each of a's transitions stopped before its end.
func (t *Transitions) cancelAll(n *dom.Node, a *nodeAnim) {
	if a == nil {
		return
	}
	for _, i := range moving {
		t.canceled(n, longhands[i].name, a.runs[i])
	}
}
