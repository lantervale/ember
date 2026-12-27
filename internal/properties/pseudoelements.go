package properties

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/selectors"
)

// PseudoStatus is what ui does with a pseudo-element Chrome knows.
type PseudoStatus uint8

const (
	// The zero status styles something ui has.
	_ PseudoStatus = iota
	// PseudoUnmatched is read and matches nothing: Chrome styles a part
	// with it that no ui element has.
	PseudoUnmatched
	// PseudoRefused drops its rule with a warning: ui has the thing, or
	// an author would look for it, and can't style it this way.
	PseudoRefused
)

// PseudoForm says how a pseudo-element is written.
type PseudoForm uint8

const (
	FormName PseudoForm = iota
	FormFunction
	FormEither
)

// PseudoElement is one pseudo-element of Chrome's.
type PseudoElement struct {
	Status PseudoStatus
	Form   PseudoForm
	// Legacy is set for the four CSS 2 wrote with one colon too.
	Legacy bool
	// Takes are the properties it takes, longhands and shorthands, nil for
	// every one; any other declaration is left out of its cascade, as in
	// Chrome.
	Takes []string
	// Why is the warning of a refused one.
	Why string
}

//nolint:gochecknoglobals,goconst // the properties each pseudo-element takes
var (
	// Every font longhand, and line-height, which font sets.
	fontProps = []string{"font", "font-family", "font-size", "font-style", "font-weight", "font-stretch",
		computed.PropFontVariations, "line-height", "font-feature-settings", "font-kerning", "font-size-adjust",
		"font-synthesis", "font-synthesis-weight", "font-synthesis-style", "font-synthesis-small-caps",
		"font-synthesis-position", "font-variant", "font-variant-caps", "font-variant-east-asian",
		"font-variant-ligatures", "font-variant-numeric", "font-variant-position", "font-variant-alternates",
		"font-variant-emoji", "font-optical-sizing", "font-palette", "font-language-override"}
	// The animation longhands, which css-pseudo lets the tree-abiding
	// pseudo-elements take.
	animationProps = []string{computed.ShortAnimation, "animation-name", "animation-duration", "animation-timing-function",
		"animation-delay", "animation-iteration-count", "animation-direction", "animation-fill-mode",
		"animation-play-state", "animation-composition"}
	markerProps = slices.Concat([]string{"color", "content", "cursor", "letter-spacing", "overflow-wrap", "quotes",
		"text-shadow", "text-transform", "unicode-bidi", "direction", "text-combine-upright", computed.ShortWhiteSpace,
		computed.PropCollapse, computed.PropTextWrapMode, "hyphens", "line-break", "word-break", "tab-size",
		"text-decoration-skip-ink", "text-emphasis", "text-emphasis-color", "text-emphasis-style",
		"text-emphasis-position", "transition", "transition-property", "transition-duration",
		"transition-timing-function", "transition-delay", "transition-behavior", "-webkit-font-smoothing",
		"word-spacing"}, fontProps, animationProps)
	// Longhands only: a shorthand is taken where one of its longhands is.
	firstLineProps = slices.Concat([]string{"color", computed.PropOpacity, "visibility", "vertical-align", "box-shadow",
		"-webkit-font-smoothing", "text-shadow", "text-transform", "letter-spacing", "word-spacing",
		"text-decoration-line", "text-decoration-style", "text-decoration-color", "text-decoration-thickness",
		"background-color", "background-image", computed.PropBackgroundRepeat, computed.PropBackgroundSize,
		computed.PropBackgroundPositionX,
		computed.PropBackgroundPositionY,
		computed.PropBackgroundAttachment, computed.PropBackgroundOrigin,
		computed.PropBackgroundClip, computed.PropBackgroundBlend,
		"text-justify", "text-underline-position", "text-decoration-skip-ink", "ruby-position"}, fontProps, animationProps)
	firstLetterProps = append([]string{"float", computed.PropInitialLetter, "margin-top", "margin-right", "margin-bottom",
		"margin-left",
		"padding-top", "padding-right", "padding-bottom", "padding-left", "border-top-width", "border-right-width",
		"border-bottom-width", "border-left-width", "border-top-style", "border-right-style", "border-bottom-style",
		"border-left-style", "border-top-color", "border-right-color", "border-bottom-color", "border-left-color",
		"border-top-left-radius", "border-top-right-radius", "border-bottom-right-radius", "border-bottom-left-radius",
		"border-image-source", "border-image-slice", "border-image-width", "border-image-outset",
		"border-image-repeat"}, firstLineProps...)
	placeholderProps = []string{"color", computed.PropOpacity}
	selectionProps   = []string{"color", "background-color", "background", "text-shadow", computed.ShortDecoration,
		"text-decoration-line", "text-decoration-style", "text-decoration-color", "text-decoration-thickness",
		"-webkit-text-fill-color", computed.ShortStroke, "-webkit-text-stroke-width", "-webkit-text-stroke-color"}
)

// PseudoElements are the pseudo-elements Chrome 157 reads
// (TestChromeReadsThePseudoElementsOfTheTable), each with what ui does
// with it.
//
//nolint:gochecknoglobals // lookup table
var PseudoElements = map[string]PseudoElement{
	"before":       {Legacy: true},
	"after":        {Legacy: true},
	"marker":       {Takes: markerProps},
	"first-line":   {Legacy: true, Takes: firstLineProps},
	"first-letter": {Legacy: true, Takes: firstLetterProps},
	"placeholder":  {Takes: placeholderProps},
	"selection":    {Takes: selectionProps},
	"backdrop":     {},
	"file-selector-button": {Status: PseudoRefused,
		Why: "::file-selector-button is not supported: ui has no file input"},
	"details-content": {Status: PseudoRefused,
		Why: "::details-content is not supported: a details' content has no box of its own in ui"},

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

	"part":                           {Status: PseudoUnmatched, Form: FormFunction},
	"slotted":                        {Status: PseudoUnmatched, Form: FormFunction},
	"highlight":                      {Status: PseudoUnmatched, Form: FormFunction},
	"spelling-error":                 {Status: PseudoUnmatched},
	"grammar-error":                  {Status: PseudoUnmatched},
	"target-text":                    {Status: PseudoUnmatched},
	"search-text":                    {Status: PseudoUnmatched},
	"cue":                            {Status: PseudoUnmatched, Form: FormEither},
	"view-transition":                {Status: PseudoUnmatched},
	"view-transition-group":          {Status: PseudoUnmatched, Form: FormFunction},
	"view-transition-image-pair":     {Status: PseudoUnmatched, Form: FormFunction},
	"view-transition-old":            {Status: PseudoUnmatched, Form: FormFunction},
	"view-transition-new":            {Status: PseudoUnmatched, Form: FormFunction},
	"view-transition-group-children": {Status: PseudoUnmatched, Form: FormFunction},
	"scroll-marker":                  {Status: PseudoUnmatched},
	"scroll-marker-group":            {Status: PseudoUnmatched},
	"scroll-button":                  {Status: PseudoUnmatched, Form: FormFunction},
	"checkmark":                      {Status: PseudoUnmatched},
	"picker":                         {Status: PseudoUnmatched, Form: FormFunction},
	"picker-icon":                    {Status: PseudoUnmatched},
	"column":                         {Status: PseudoUnmatched},
	"permission-icon":                {Status: PseudoUnmatched},
}

// TakesProperty reports whether the pseudo-element name takes the
// property, a longhand or a shorthand.
func TakesProperty(name, property string) bool {
	pe := PseudoElements[tableName(name)]
	if pe.Takes == nil || strings.HasPrefix(property, "--") {
		return true
	}
	for _, t := range pe.Takes {
		if t == property {
			return true
		}
	}
	return false
}

// tableName is the name PseudoElements has name under: marker for a
// generated box's ::marker.
func tableName(name string) string {
	if name == selectors.BeforeMarker || name == selectors.AfterMarker {
		return "marker"
	}
	return name
}

// TakesDeclared is TakesProperty for a declaration's name, a shorthand
// being taken when one of its longhands is.
func TakesDeclared(name, property string) bool {
	if TakesProperty(name, property) {
		return true
	}
	return slices.ContainsFunc(Shorthands[property], func(l string) bool { return TakesProperty(name, l) })
}
