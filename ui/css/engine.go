//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// What a program reads of the style engine is named here too, as it was when the
// engine's files were in this package.

type (
	// Transitions styles a tree and moves what changes.
	Transitions = cascade.Transitions
	// Element is an element outside any page, for Resolve.
	Element = cascade.Element
	// StyledElement is an element as the last Compute of a Transitions styled it.
	StyledElement = cascade.StyledElement
	// RunningTransition is a transition of a longhand of an element, as scripts list
	// it with getAnimations().
	RunningTransition = cascade.RunningTransition
	// Scripted is an animation a script runs on an element.
	Scripted = cascade.Scripted
	// AnimationEvent is an animation reaching a point.
	AnimationEvent = cascade.AnimationEvent
	// AnimationEventKind is what an AnimationEvent reports.
	AnimationEventKind = cascade.AnimationEventKind
	// TransitionEvent is a transition reaching a point.
	TransitionEvent = cascade.TransitionEvent
	// TransitionEventKind is what a TransitionEvent reports.
	TransitionEventKind = cascade.TransitionEventKind
)

const (
	AnimationStart     = cascade.AnimationStart
	AnimationIteration = cascade.AnimationIteration
	AnimationEnd       = cascade.AnimationEnd
	AnimationCancel    = cascade.AnimationCancel
)

const (
	TransitionRun    = cascade.TransitionRun
	TransitionStart  = cascade.TransitionStart
	TransitionEnd    = cascade.TransitionEnd
	TransitionCancel = cascade.TransitionCancel
)

// Why a Compute restyles the whole tree, as WholeRestyles names them.
const (
	WholeMedia         = cascade.WholeMedia
	WholeCounterStyles = cascade.WholeCounterStyles
	WholeMediaRead     = cascade.WholeMediaRead
	WholeViewport      = cascade.WholeViewport
	WholePreferences   = cascade.WholePreferences
	WholeScale         = cascade.WholeScale
	WholeFocus         = cascade.WholeFocus
	WholeTitleBar      = cascade.WholeTitleBar
	WholeFonts         = cascade.WholeFonts
	WholeSheets        = cascade.WholeSheets
	WholeProperty      = cascade.WholeProperty
	WholeUnsaid        = cascade.WholeUnsaid
)

// NewTransitions is a Transitions that has styled nothing yet.
func NewTransitions() *Transitions { return cascade.NewTransitions() }

// Compute styles root and all under it by sheets, the default look first.
func Compute(root *dom.Node, sheets []*Sheet) []rules.Warning {
	return cascade.Compute(root, sheets)
}

// Resolve is the style of on under declarations alone.
func Resolve(on Element, declarations ...*rules.Declaration) *computed.Computed {
	return cascade.Resolve(on, declarations...)
}

// SheetOf is the sheet named name of given, rules written in Go, in their order,
// with the warnings of what it dropped.
func SheetOf(name string, given ...rules.Rule) (*Sheet, []rules.Warning) {
	return cascade.SheetOf(name, given...)
}

// Prepare is the Sheet the cascade reads of s, with its warnings, made once for
// every Document that takes s.
func Prepare(s rules.Stylesheet) (*Sheet, []rules.Warning) { return cascade.Prepare(s) }

// FontFaceRanks ranks each sheet's @font-face rules by their cascade layers.
func FontFaceRanks(sheets []*Sheet) [][]int32 { return cascade.FontFaceRanks(sheets) }
