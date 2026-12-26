package selectors

// The parts of a scroll container's bars.
const (
	Scrollbar           = "-webkit-scrollbar"
	ScrollbarTrack      = "-webkit-scrollbar-track"
	ScrollbarTrackPiece = "-webkit-scrollbar-track-piece"
	ScrollbarThumb      = "-webkit-scrollbar-thumb"
	ScrollbarCorner     = "-webkit-scrollbar-corner"
	ScrollbarButton     = "-webkit-scrollbar-button"
	Resizer             = "-webkit-resizer"
)

// The parts of the controls drawn from their rules.
const (
	SliderContainer   = "-webkit-slider-container"
	SliderTrack       = "-webkit-slider-runnable-track"
	SliderThumb       = "-webkit-slider-thumb"
	ProgressInner     = "-webkit-progress-inner-element"
	ProgressBar       = "-webkit-progress-bar"
	ProgressValue     = "-webkit-progress-value"
	MeterInner        = "-webkit-meter-inner-element"
	MeterBar          = "-webkit-meter-bar"
	MeterOptimum      = "-webkit-meter-optimum-value"
	MeterSuboptimum   = "-webkit-meter-suboptimum-value"
	MeterEvenLessGood = "-webkit-meter-even-less-good-value"
)

// Subject is what a selector designates: the elements of a Selector, or a
// PseudoElement of each.
type Subject interface {
	complete() Selector
}

// Of is the selector the rule of s is matched by.
func Of(s Subject) Selector { return s.complete() }

func (s Selector) complete() Selector { return s }

// PseudoElement is a part of the elements of a selector, such as their ::before.
// It ends the selector: what the element must be is asked before.
type PseudoElement struct {
	selector Selector
}

func (p PseudoElement) complete() Selector { return p.selector }

// String is p in the text of CSS.
func (p PseudoElement) String() string { return p.selector.String() }

// Specificity is the weight of p, its element's included.
func (p PseudoElement) Specificity() Specificity { return p.selector.Specificity() }

// GeneratedBox is the pseudo-element of a box that content fills, a ::before or
// an ::after.
type GeneratedBox struct {
	box PseudoElement
}

func (g GeneratedBox) complete() Selector { return g.box.selector }

// String is g in the text of CSS.
func (g GeneratedBox) String() string { return g.box.String() }

// Specificity is the weight of g, its element's included.
func (g GeneratedBox) Specificity() Specificity { return g.box.Specificity() }

// Marker is the marker of the box, which it has as a list item.
func (g GeneratedBox) Marker() PseudoElement {
	name := BeforeMarker
	if g.box.selector.pseudoElement == after {
		name = AfterMarker
	}

	return g.box.selector.endingWith(name)
}

const (
	before = "before"
	after  = "after"
)

// Before is the box before what the element holds.
func (s Selector) Before() GeneratedBox { return GeneratedBox{box: s.endingWith(before)} }

// After is the box after what the element holds.
func (s Selector) After() GeneratedBox { return GeneratedBox{box: s.endingWith(after)} }

// Marker is the bullet or the number of a list item.
func (s Selector) Marker() PseudoElement { return s.endingWith("marker") }

// FirstLine is the first line of the element's text.
func (s Selector) FirstLine() PseudoElement { return s.endingWith("first-line") }

// FirstLetter is the first letter of the element's text.
func (s Selector) FirstLetter() PseudoElement { return s.endingWith("first-letter") }

// Placeholder is the text a field shows while it is empty.
func (s Selector) Placeholder() PseudoElement { return s.endingWith("placeholder") }

// Selection is the selected text of the element.
func (s Selector) Selection() PseudoElement { return s.endingWith("selection") }

// InactiveSelection is Selection while the window is not the active one.
func (s Selector) InactiveSelection() PseudoElement {
	selection := s.Selection()
	selection.selector.inactive = true
	selection.selector.specificity = selection.selector.weight()

	return selection
}

// Backdrop is what stands between a modal dialog, or a popover, and the page.
func (s Selector) Backdrop() PseudoElement { return s.endingWith("backdrop") }

// Scrollbar is each of the element's scrollbars, whole.
func (s Selector) Scrollbar(in ...BarState) PseudoElement { return s.bar(Scrollbar, in) }

// ScrollbarTrack is what a scrollbar's thumb runs along.
func (s Selector) ScrollbarTrack(in ...BarState) PseudoElement { return s.bar(ScrollbarTrack, in) }

// ScrollbarTrackPiece is the track on one side of the thumb.
func (s Selector) ScrollbarTrackPiece(in ...BarState) PseudoElement {
	return s.bar(ScrollbarTrackPiece, in)
}

// ScrollbarThumb is the part of a scrollbar that is dragged.
func (s Selector) ScrollbarThumb(in ...BarState) PseudoElement { return s.bar(ScrollbarThumb, in) }

// ScrollbarCorner is the square between two scrollbars.
func (s Selector) ScrollbarCorner(in ...BarState) PseudoElement { return s.bar(ScrollbarCorner, in) }

// ScrollbarButton is a button at an end of a scrollbar.
func (s Selector) ScrollbarButton(in ...BarState) PseudoElement { return s.bar(ScrollbarButton, in) }

// Resizer is the handle that resizes the element.
func (s Selector) Resizer(in ...BarState) PseudoElement { return s.bar(Resizer, in) }

// SliderContainer is the box of a range around its track.
func (s Selector) SliderContainer(in ...PointerState) PseudoElement {
	return s.control(SliderContainer, in)
}

// SliderTrack is what a range's thumb runs along.
func (s Selector) SliderTrack(in ...PointerState) PseudoElement { return s.control(SliderTrack, in) }

// SliderThumb is the part of a range that is dragged.
func (s Selector) SliderThumb(in ...PointerState) PseudoElement { return s.control(SliderThumb, in) }

// ProgressInner is the box of a progress around its bar.
func (s Selector) ProgressInner(in ...PointerState) PseudoElement {
	return s.control(ProgressInner, in)
}

// ProgressBar is the whole bar of a progress.
func (s Selector) ProgressBar(in ...PointerState) PseudoElement { return s.control(ProgressBar, in) }

// ProgressValue is the done part of a progress's bar.
func (s Selector) ProgressValue(in ...PointerState) PseudoElement {
	return s.control(ProgressValue, in)
}

// MeterInner is the box of a meter around its bar.
func (s Selector) MeterInner(in ...PointerState) PseudoElement { return s.control(MeterInner, in) }

// MeterBar is the whole bar of a meter.
func (s Selector) MeterBar(in ...PointerState) PseudoElement { return s.control(MeterBar, in) }

// MeterOptimum is the filled part of a meter whose value is in the best range.
func (s Selector) MeterOptimum(in ...PointerState) PseudoElement { return s.control(MeterOptimum, in) }

// MeterSuboptimum is MeterOptimum for a value one range away from the best.
func (s Selector) MeterSuboptimum(in ...PointerState) PseudoElement {
	return s.control(MeterSuboptimum, in)
}

// MeterEvenLessGood is MeterOptimum for a value two ranges away from the best.
func (s Selector) MeterEvenLessGood(in ...PointerState) PseudoElement {
	return s.control(MeterEvenLessGood, in)
}

// endingWith is the pseudo-element name of the elements of s.
func (s Selector) endingWith(name string) PseudoElement {
	ended := NewSelector(Complex{
		Compounds:     s.compounds,
		Combinators:   s.combinators,
		PseudoElement: name,
	})

	return PseudoElement{selector: ended}
}

func (s Selector) bar(name string, in []BarState) PseudoElement {
	var states PartState
	for _, state := range in {
		states |= state.partState()
	}

	return s.partIn(name, states)
}

func (s Selector) control(name string, in []PointerState) PseudoElement {
	var states PartState
	for _, state := range in {
		states |= state.partState()
	}

	return s.partIn(name, states)
}

// partIn is the part name of the elements of s, while it is in the states.
func (s Selector) partIn(name string, states PartState) PseudoElement {
	part := s.endingWith(name)
	part.selector.part = states
	part.selector.specificity = part.selector.weight()

	return part
}
