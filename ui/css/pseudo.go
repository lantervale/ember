//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/selectors"
)

// pseudoStatus is what ui does with a pseudo-element Chrome knows.
type pseudoStatus uint8

const (
	// The zero status styles something ui has.
	_ pseudoStatus = iota
	// pseudoUnmatched is read and matches nothing: Chrome styles a part
	// with it that no ui element has.
	pseudoUnmatched
	// pseudoRefused drops its rule with a warning: ui has the thing, or
	// an author would look for it, and can't style it this way.
	pseudoRefused
)

// pseudoForm says how a pseudo-element is written.
type pseudoForm uint8

const (
	formName pseudoForm = iota
	formFunction
	formEither
)

// pseudoElement is one pseudo-element of Chrome's.
type pseudoElement struct {
	status pseudoStatus
	form   pseudoForm
	// legacy is set for the four CSS 2 wrote with one colon too.
	legacy bool
	// takes are the properties it takes, longhands and shorthands, nil for
	// every one; any other declaration is left out of its cascade, as in
	// Chrome.
	takes []string
	// why is the warning of a refused one.
	why string
}

//nolint:gochecknoglobals,goconst // the properties each pseudo-element takes
var (
	// Every font longhand, and line-height, which font sets.
	fontProps = []string{"font", "font-family", "font-size", "font-style", "font-weight", "font-stretch",
		propFontVariations, "line-height", "font-feature-settings", "font-kerning", "font-size-adjust",
		"font-synthesis", "font-synthesis-weight", "font-synthesis-style", "font-synthesis-small-caps",
		"font-synthesis-position", "font-variant", "font-variant-caps", "font-variant-east-asian",
		"font-variant-ligatures", "font-variant-numeric", "font-variant-position", "font-variant-alternates",
		"font-variant-emoji", "font-optical-sizing", "font-palette", "font-language-override"}
	// The animation longhands, which css-pseudo lets the tree-abiding
	// pseudo-elements take.
	animationProps = []string{shortAnimation, "animation-name", "animation-duration", "animation-timing-function",
		"animation-delay", "animation-iteration-count", "animation-direction", "animation-fill-mode",
		"animation-play-state", "animation-composition"}
	markerProps = slices.Concat([]string{"color", "content", "cursor", "letter-spacing", "overflow-wrap", "quotes",
		"text-shadow", "text-transform", "unicode-bidi", "direction", "text-combine-upright", shortWhiteSpace,
		propCollapse, propTextWrapMode, "hyphens", "line-break", "word-break", "tab-size",
		"text-decoration-skip-ink", "text-emphasis", "text-emphasis-color", "text-emphasis-style",
		"text-emphasis-position", "transition", "transition-property", "transition-duration",
		"transition-timing-function", "transition-delay", "transition-behavior", "-webkit-font-smoothing",
		"word-spacing"}, fontProps, animationProps)
	// Longhands only: a shorthand is taken where one of its longhands is.
	firstLineProps = slices.Concat([]string{"color", propOpacity, "visibility", "vertical-align", "box-shadow",
		"-webkit-font-smoothing", "text-shadow", "text-transform", "letter-spacing", "word-spacing",
		"text-decoration-line", "text-decoration-style", "text-decoration-color", "text-decoration-thickness",
		"background-color", "background-image", propBackgroundRepeat, propBackgroundSize, propBackgroundPositionX,
		propBackgroundPositionY,
		propBackgroundAttachment, propBackgroundOrigin, propBackgroundClip, propBackgroundBlend,
		"text-justify", "text-underline-position", "text-decoration-skip-ink"}, fontProps, animationProps)
	firstLetterProps = append([]string{"float", propInitialLetter, "margin-top", "margin-right", "margin-bottom",
		"margin-left",
		"padding-top", "padding-right", "padding-bottom", "padding-left", "border-top-width", "border-right-width",
		"border-bottom-width", "border-left-width", "border-top-style", "border-right-style", "border-bottom-style",
		"border-left-style", "border-top-color", "border-right-color", "border-bottom-color", "border-left-color",
		"border-top-left-radius", "border-top-right-radius", "border-bottom-right-radius", "border-bottom-left-radius",
		"border-image-source", "border-image-slice", "border-image-width", "border-image-outset",
		"border-image-repeat"}, firstLineProps...)
	placeholderProps = []string{"color", propOpacity}
	selectionProps   = []string{"color", "background-color", "background", "text-shadow", shortDecoration,
		"text-decoration-line", "text-decoration-style", "text-decoration-color", "text-decoration-thickness",
		"-webkit-text-fill-color", shortStroke, "-webkit-text-stroke-width", "-webkit-text-stroke-color"}
)

// pseudoElements are the pseudo-elements Chrome 157 reads
// (TestChromeReadsThePseudoElementsOfTheTable), each with what ui does
// with it.
//
//nolint:gochecknoglobals,goconst // lookup table
var pseudoElements = map[string]pseudoElement{
	"before":       {legacy: true},
	"after":        {legacy: true},
	"marker":       {takes: markerProps},
	"first-line":   {legacy: true, takes: firstLineProps},
	"first-letter": {legacy: true, takes: firstLetterProps},
	"placeholder":  {takes: placeholderProps},
	"selection":    {takes: selectionProps},
	kwBackdrop:     {},
	"file-selector-button": {status: pseudoRefused,
		why: "::file-selector-button is not supported: ui has no file input"},
	"details-content": {status: pseudoRefused,
		why: "::details-content is not supported: a details' content has no box of its own in ui"},

	// A scroll container's bars, as Chrome draws them once its
	// ::-webkit-scrollbar is styled (decision 0158).
	selectors.Scrollbar:           {},
	selectors.ScrollbarTrack:      {},
	selectors.ScrollbarTrackPiece: {},
	selectors.ScrollbarThumb:      {},
	selectors.ScrollbarCorner:     {},
	selectors.ScrollbarButton:     {},
	selectors.Resizer:             {},

	// The parts of a range, a progress and a meter, as Chrome lays them
	// out once the control's appearance is none (decision 0160).
	selectors.SliderContainer:   {},
	selectors.SliderTrack:       {},
	selectors.SliderThumb:       {},
	selectors.ProgressBar:       {},
	selectors.ProgressValue:     {},
	selectors.MeterBar:          {},
	selectors.MeterOptimum:      {},
	selectors.MeterSuboptimum:   {},
	selectors.MeterEvenLessGood: {},
	selectors.ProgressInner:     {},
	selectors.MeterInner:        {},

	"part":                           {status: pseudoUnmatched, form: formFunction},
	"slotted":                        {status: pseudoUnmatched, form: formFunction},
	"highlight":                      {status: pseudoUnmatched, form: formFunction},
	"spelling-error":                 {status: pseudoUnmatched},
	"grammar-error":                  {status: pseudoUnmatched},
	"target-text":                    {status: pseudoUnmatched},
	"search-text":                    {status: pseudoUnmatched},
	"cue":                            {status: pseudoUnmatched, form: formEither},
	"view-transition":                {status: pseudoUnmatched},
	"view-transition-group":          {status: pseudoUnmatched, form: formFunction},
	"view-transition-image-pair":     {status: pseudoUnmatched, form: formFunction},
	"view-transition-old":            {status: pseudoUnmatched, form: formFunction},
	"view-transition-new":            {status: pseudoUnmatched, form: formFunction},
	"view-transition-group-children": {status: pseudoUnmatched, form: formFunction},
	"scroll-marker":                  {status: pseudoUnmatched},
	"scroll-marker-group":            {status: pseudoUnmatched},
	"scroll-button":                  {status: pseudoUnmatched, form: formFunction},
	"checkmark":                      {status: pseudoUnmatched},
	"picker":                         {status: pseudoUnmatched, form: formFunction},
	"picker-icon":                    {status: pseudoUnmatched},
	"column":                         {status: pseudoUnmatched},
	"permission-icon":                {status: pseudoUnmatched},
}

// takesProperty reports whether the pseudo-element name takes the
// property, a longhand or a shorthand.
func takesProperty(name, property string) bool {
	pe := pseudoElements[tableName(name)]
	if pe.takes == nil || strings.HasPrefix(property, "--") {
		return true
	}
	for _, t := range pe.takes {
		if t == property {
			return true
		}
	}
	return false
}

// tableName is the name pseudoElements has name under: marker for a
// generated box's ::marker.
func tableName(name string) string {
	if name == selectors.BeforeMarker || name == selectors.AfterMarker {
		return kwMarker
	}
	return name
}

// ownPart reports whether name is a vendor's pseudo-element ui styles
// under that name, as written: a part of Chrome's scrollbars.
func ownPart(name string) bool {
	pe, ok := pseudoElements[name]
	return ok && pe.status == 0 && strings.HasPrefix(name, "-")
}

// scrollbarPart reports whether name is a part of a scrollbar, which
// takes the pseudo-classes of partStates.
func scrollbarPart(name string) bool {
	return strings.HasPrefix(name, selectors.Scrollbar) || name == selectors.Resizer
}

// controlPart reports whether name is a part of a range, a progress or a
// meter, which takes :hover and :active.
func controlPart(name string) bool {
	switch name {
	case selectors.ProgressInner, selectors.ProgressBar, selectors.ProgressValue,
		selectors.SliderContainer, selectors.SliderTrack, selectors.SliderThumb,
		selectors.MeterInner, selectors.MeterBar,
		selectors.MeterOptimum, selectors.MeterSuboptimum, selectors.MeterEvenLessGood:
		return true
	}
	return false
}

// takesDeclared is takesProperty for a declaration's name, a shorthand
// being taken when one of its longhands is.
func takesDeclared(name, property string) bool {
	if takesProperty(name, property) {
		return true
	}
	return slices.ContainsFunc(shorthands[property], func(l string) bool { return takesProperty(name, l) })
}
