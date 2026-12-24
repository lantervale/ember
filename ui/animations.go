package ui

import "github.com/lantervale/ember/internal/cascade"

// AnimationStarted is an animation of Node, from the @keyframes Name,
// past its delay, as the DOM's animationstart: Elapsed is how far into
// it, more than 0 for a negative delay.
type AnimationStarted struct {
	Node    *Node
	Name    string
	Elapsed float32
}

// AnimationIterated is an animation of Node beginning another iteration,
// as animationiteration: Elapsed is the time of the iterations done.
type AnimationIterated struct {
	Node    *Node
	Name    string
	Elapsed float32
}

// AnimationEnded is an animation of Node over, as animationend: Elapsed
// is the time of all its iterations.
type AnimationEnded struct {
	Node    *Node
	Name    string
	Elapsed float32
}

// AnimationCanceled is a running animation of Node stopped before its
// end, as animationcancel: its name gone from the element's
// animation-name, the element display: none or taken out.
type AnimationCanceled struct {
	Node    *Node
	Name    string
	Elapsed float32
}

// animationEvents queues what the animations did since the last frame,
// to be emitted and dispatched with the Document's other events.
func (d *Document) animationEvents() {
	for _, e := range d.trans.Events() {
		var ev any
		switch e.Kind {
		case cascade.AnimationStart:
			ev = AnimationStarted{e.Node, e.Name, e.Elapsed}
		case cascade.AnimationIteration:
			ev = AnimationIterated{e.Node, e.Name, e.Elapsed}
		case cascade.AnimationEnd:
			ev = AnimationEnded{e.Node, e.Name, e.Elapsed}
		case cascade.AnimationCancel:
			ev = AnimationCanceled{e.Node, e.Name, e.Elapsed}
		}
		d.events = append(d.events, ev)
	}
}

// TransitionRan is a transition of Node's longhand Property made, as the
// DOM's transitionrun: Elapsed is how far into it a negative delay puts
// it.
type TransitionRan struct {
	Node     *Node
	Property string
	Elapsed  float32
}

// TransitionStarted is a transition of Node past its delay, as
// transitionstart.
type TransitionStarted struct {
	Node     *Node
	Property string
	Elapsed  float32
}

// TransitionEnded is a transition of Node over, as transitionend:
// Elapsed is its duration.
type TransitionEnded struct {
	Node     *Node
	Property string
	Elapsed  float32
}

// TransitionCanceled is a transition of Node stopped before its end, as
// transitioncancel: replaced by another, its value back, the element
// display: none or taken out.
type TransitionCanceled struct {
	Node     *Node
	Property string
	Elapsed  float32
}

// transitionEvents queues what the transitions did since the last frame,
// to be emitted with the Document's other events.
func (d *Document) transitionEvents() {
	for _, e := range d.trans.TransitionEvents() {
		var ev any
		switch e.Kind {
		case cascade.TransitionRun:
			ev = TransitionRan{e.Node, e.Property, e.Elapsed}
		case cascade.TransitionStart:
			ev = TransitionStarted{e.Node, e.Property, e.Elapsed}
		case cascade.TransitionEnd:
			ev = TransitionEnded{e.Node, e.Property, e.Elapsed}
		case cascade.TransitionCancel:
			ev = TransitionCanceled{e.Node, e.Property, e.Elapsed}
		}
		d.events = append(d.events, ev)
	}
}
