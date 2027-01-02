// Package properties holds what CSS says of its properties by name: the longhands
// ember knows, whether they inherit and their initial values, the longhands of each
// shorthand, and the physical property a logical one stands for. The engine and the
// style language both read it (decision 0299).
package properties

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
)

// Property is one longhand of the subset: whether it inherits and its
// initial value as CSS text.
type Property struct {
	Inherited bool
	Initial   string
}

// Known are the longhands of the subset, by name.
//
//nolint:gochecknoglobals,goconst // the properties' table
var Known = map[string]Property{
	"display":    {Initial: "inline"},
	"box-sizing": {Initial: "content-box"},
	"width":      {Initial: "auto"}, "height": {Initial: "auto"},
	"min-width": {Initial: "auto"}, "min-height": {Initial: "auto"},
	"max-width": {Initial: "none"}, "max-height": {Initial: "none"},

	"margin-top": {Initial: "0"}, "margin-right": {Initial: "0"},
	"margin-bottom": {Initial: "0"}, "margin-left": {Initial: "0"},
	"padding-top": {Initial: "0"}, "padding-right": {Initial: "0"},
	"padding-bottom": {Initial: "0"}, "padding-left": {Initial: "0"},

	"border-top-width": {Initial: "medium"}, "border-right-width": {Initial: "medium"},
	"border-bottom-width": {Initial: "medium"}, "border-left-width": {Initial: "medium"},
	"border-top-style": {Initial: "none"}, "border-right-style": {Initial: "none"},
	"border-bottom-style": {Initial: "none"}, "border-left-style": {Initial: "none"},
	"border-top-color": {Initial: "currentcolor"}, "border-right-color": {Initial: "currentcolor"},
	"border-bottom-color": {Initial: "currentcolor"}, "border-left-color": {Initial: "currentcolor"},
	"border-top-left-radius": {Initial: "0"}, "border-top-right-radius": {Initial: "0"},
	"border-shape":          {Initial: "none"},
	"corner-top-left-shape": {Initial: "round"}, "corner-top-right-shape": {Initial: "round"},
	"corner-bottom-right-shape": {Initial: "round"}, "corner-bottom-left-shape": {Initial: "round"},
	"border-bottom-right-radius": {Initial: "0"}, "border-bottom-left-radius": {Initial: "0"},
	"border-image-source": {Initial: "none"}, "border-image-slice": {Initial: "100%"},
	"border-image-width": {Initial: "1"}, "border-image-outset": {Initial: "0"},
	"border-image-repeat": {Initial: "stretch"},

	"row-gap": {Initial: "normal"}, "column-gap": {Initial: "normal"},
	"flex-grow": {Initial: "0"}, "flex-shrink": {Initial: "1"}, "flex-basis": {Initial: "auto"},
	computed.PropFlexWrap: {Initial: "nowrap"}, "flex-direction": {Initial: "row"},
	computed.PropFlexLineCount: {Initial: "1"},
	computed.PropAlignItems:    {Initial: "normal"}, "align-content": {Initial: "normal"},
	"align-self": {Initial: "auto"}, computed.PropJustifyContent: {Initial: "normal"},
	"justify-items": {Initial: "legacy"}, "justify-self": {Initial: "auto"},
	"grid-template-columns": {Initial: "none"}, "grid-template-rows": {Initial: "none"},
	"grid-template-areas": {Initial: "none"},
	"grid-column-start":   {Initial: "auto"}, "grid-column-end": {Initial: "auto"},
	"grid-row-start": {Initial: "auto"}, "grid-row-end": {Initial: "auto"},
	"grid-auto-columns": {Initial: "auto"}, "grid-auto-rows": {Initial: "auto"},
	"grid-auto-flow":       {Initial: "row"},
	"grid-lanes-direction": {Initial: "normal"}, "grid-lanes-pack": {Initial: "normal"},
	"fit-tolerance":          {Initial: "normal"},
	computed.PropOrder:       {Initial: "0"},
	computed.PropColumnCount: {Initial: "auto"}, "column-width": {Initial: "auto"},
	"column-height": {Initial: "auto"}, "column-wrap": {Initial: "auto"},
	"column-fill": {Initial: "balance"}, "column-span": {Initial: "none"},
	"column-rule-inset-cap-start": {Initial: "0px"}, "column-rule-inset-cap-end": {Initial: "0px"},
	"column-rule-inset-junction-start": {Initial: "0px"}, "column-rule-inset-junction-end": {Initial: "0px"},
	"row-rule-inset-cap-start": {Initial: "0px"}, "row-rule-inset-cap-end": {Initial: "0px"},
	"row-rule-inset-junction-start": {Initial: "0px"}, "row-rule-inset-junction-end": {Initial: "0px"},
	computed.PropColumnRuleWidth: {Initial: "medium"}, "column-rule-style": {Initial: "none"},
	"column-rule-color":       {Initial: "currentcolor"},
	computed.PropRowRuleWidth: {Initial: "medium"}, "row-rule-style": {Initial: "none"},
	"row-rule-color":    {Initial: "currentcolor"},
	"column-rule-break": {Initial: "normal"}, "row-rule-break": {Initial: "normal"},
	"column-rule-visibility-items": {Initial: "normal"}, "row-rule-visibility-items": {Initial: "normal"},
	"rule-overlap": {Initial: "row-over-column"},
	"break-inside": {Initial: "auto"},
	"break-before": {Initial: "auto"}, "break-after": {Initial: "auto"},
	computed.PropOrphans: {Inherited: true, Initial: "2"}, computed.PropWidows: {Inherited: true, Initial: "2"},
	"aspect-ratio":                      {Initial: "auto"},
	computed.PropContainIntrinsicWidth:  {Initial: "none"},
	computed.PropContainIntrinsicHeight: {Initial: "none"},
	"line-clamp":                        {Initial: "none"}, "-webkit-line-clamp": {Initial: "none"},
	"-webkit-box-orient": {Initial: "horizontal"}, "-webkit-box-pack": {Initial: "start"},
	"-webkit-box-align": {Initial: "stretch"}, "-webkit-box-direction": {Initial: "normal"},
	"-webkit-box-flex": {Initial: "0"}, "-webkit-box-ordinal-group": {Initial: "1"},
	"overflow-x": {Initial: "visible"}, "overflow-y": {Initial: "visible"},
	computed.PropContain:           {Initial: "none"},
	computed.PropClipMargin:        {Initial: "0px"},
	computed.PropContentVisibility: {Initial: "visible"},
	"position":                     {Initial: "static"},
	"float":                        {Initial: "none"}, "clear": {Initial: "none"},
	computed.PropInitialLetter: {Initial: "normal"},
	"vertical-align":           {Initial: "baseline"},
	"top":                      {Initial: "auto"}, "right": {Initial: "auto"},
	"bottom": {Initial: "auto"}, "left": {Initial: "auto"},
	computed.PropZIndex: {Initial: "auto"},
	"container-type":    {Initial: "normal"}, "container-name": {Initial: "none"},
	"will-change": {Initial: "auto"},
	"anchor-name": {Initial: "none"}, "anchor-scope": {Initial: "none"}, "position-anchor": {Initial: "normal"},
	"position-area": {Initial: "none"}, "position-try-fallbacks": {Initial: "none"},
	"position-try-order": {Initial: "normal"}, "position-visibility": {Initial: "anchor-visible"},

	"font-family":                   {Inherited: true, Initial: "sans-serif"},
	"font-size":                     {Inherited: true, Initial: "medium"},
	"font-weight":                   {Inherited: true, Initial: "normal"},
	"font-style":                    {Inherited: true, Initial: "normal"},
	"font-palette":                  {Inherited: true, Initial: "normal"},
	computed.PropFontSizeAdjust:     {Inherited: true, Initial: "none"},
	"font-stretch":                  {Inherited: true, Initial: "normal"},
	computed.PropSynthWeight:        {Inherited: true, Initial: "auto"},
	computed.PropSynthStyle:         {Inherited: true, Initial: "auto"},
	computed.PropSynthSmallCaps:     {Inherited: true, Initial: "auto"},
	computed.PropSynthPosition:      {Inherited: true, Initial: "auto"},
	computed.PropFontVariations:     {Inherited: true, Initial: "normal"},
	"line-height":                   {Inherited: true, Initial: "normal"},
	"letter-spacing":                {Inherited: true, Initial: "normal"},
	computed.PropCaps:               {Inherited: true, Initial: "normal"},
	computed.PropEmoji:              {Inherited: true, Initial: "normal"},
	computed.PropLigatures:          {Inherited: true, Initial: "normal"},
	computed.PropNumeric:            {Inherited: true, Initial: "normal"},
	computed.PropEastAsian:          {Inherited: true, Initial: "normal"},
	computed.PropAlternates:         {Inherited: true, Initial: "normal"},
	computed.PropPosition:           {Inherited: true, Initial: "normal"},
	computed.PropFeatures:           {Inherited: true, Initial: "normal"},
	computed.PropKerning:            {Inherited: true, Initial: "auto"},
	computed.PropOpticalSizing:      {Inherited: true, Initial: "auto"},
	"word-spacing":                  {Inherited: true, Initial: "0"},
	"border-spacing":                {Inherited: true, Initial: "0"},
	"border-collapse":               {Inherited: true, Initial: "separate"},
	"caption-side":                  {Inherited: true, Initial: "top"},
	"empty-cells":                   {Inherited: true, Initial: "show"},
	"table-layout":                  {Initial: "auto"},
	"text-align":                    {Inherited: true, Initial: "start"},
	computed.PropTextAlignLast:      {Inherited: true, Initial: "auto"},
	computed.PropTextJustify:        {Inherited: true, Initial: "auto"},
	computed.PropInteractivity:      {Inherited: true, Initial: "auto"},
	computed.PropOverlay:            {Initial: "none"},
	computed.PropAlignmentBaseline:  {Initial: "baseline"},
	computed.PropDominantBaseline:   {Inherited: true, Initial: "auto"},
	computed.PropBaselineSource:     {Initial: "auto"},
	computed.PropBaselineShift:      {Initial: "0px"},
	computed.PropWhiteSpaceTrim:     {Initial: "none"},
	"direction":                     {Inherited: true, Initial: "ltr"},
	"unicode-bidi":                  {Initial: "normal"},
	computed.PropWritingMode:        {Inherited: true, Initial: "horizontal-tb"},
	"text-orientation":              {Inherited: true, Initial: "mixed"},
	"text-combine-upright":          {Inherited: true, Initial: "none"},
	"text-indent":                   {Inherited: true, Initial: "0"},
	"text-transform":                {Inherited: true, Initial: "none"},
	"-webkit-font-smoothing":        {Inherited: true, Initial: "auto"},
	"text-rendering":                {Inherited: true, Initial: "auto"},
	"-webkit-text-fill-color":       {Inherited: true, Initial: "currentcolor"},
	"-webkit-text-stroke-width":     {Inherited: true, Initial: "0"},
	"-webkit-text-stroke-color":     {Inherited: true, Initial: "currentcolor"},
	computed.PropFill:               {Inherited: true, Initial: "rgb(0, 0, 0)"},
	computed.PropStroke:             {Inherited: true, Initial: "none"},
	computed.PropFillOpacity:        {Inherited: true, Initial: "1"},
	computed.PropStrokeOpacity:      {Inherited: true, Initial: "1"},
	computed.PropStrokeWidth:        {Inherited: true, Initial: "1px"},
	computed.PropTextAnchor:         {Inherited: true, Initial: "start"},
	computed.PropStrokeLinecap:      {Inherited: true, Initial: "butt"},
	computed.PropStrokeLinejoin:     {Inherited: true, Initial: "miter"},
	computed.PropStrokeMiterlimit:   {Inherited: true, Initial: "4"},
	computed.PropStrokeDasharray:    {Inherited: true, Initial: "none"},
	computed.PropStrokeDashoffset:   {Inherited: true, Initial: "0px"},
	computed.PropFillRule:           {Inherited: true, Initial: "nonzero"},
	computed.PropClipRule:           {Inherited: true, Initial: "nonzero"},
	computed.PropPaintOrder:         {Inherited: true, Initial: "normal"},
	"white-space-collapse":          {Inherited: true, Initial: "collapse"},
	"text-wrap-mode":                {Inherited: true, Initial: "wrap"},
	"text-wrap-style":               {Inherited: true, Initial: "auto"},
	computed.PropHyphens:            {Inherited: true, Initial: "manual"},
	computed.PropRubyAlign:          {Inherited: true, Initial: "space-around"},
	computed.PropRubyPosition:       {Inherited: true, Initial: "over"},
	computed.PropHyphenateCharacter: {Inherited: true, Initial: "auto"},
	computed.PropHyphenateChars:     {Inherited: true, Initial: "auto"},
	computed.PropHyphenateLines:     {Inherited: true, Initial: "no-limit"},
	"margin-trim":                   {Initial: "none"},
	"text-box-trim":                 {Initial: "none"},
	"text-box-edge":                 {Inherited: true, Initial: "auto"},
	"text-spacing-trim":             {Inherited: true, Initial: "normal"},
	"text-autospace":                {Inherited: true, Initial: "no-autospace"},
	"interpolate-size":              {Inherited: true, Initial: "numeric-only"},
	"overflow-wrap":                 {Inherited: true, Initial: "normal"},
	"word-break":                    {Inherited: true, Initial: "normal"},
	"line-break":                    {Inherited: true, Initial: "auto"},
	"tab-size":                      {Inherited: true, Initial: "8"},
	"text-decoration-skip-ink":      {Inherited: true, Initial: "auto"},
	"text-underline-offset":         {Inherited: true, Initial: "auto"},
	"text-underline-position":       {Inherited: true, Initial: "auto"},
	"color":                         {Inherited: true, Initial: "canvastext"},
	"color-scheme":                  {Inherited: true, Initial: "normal"},
	"cursor":                        {Inherited: true, Initial: "auto"},
	computed.PropListStyleType:      {Inherited: true, Initial: "disc"},
	"list-style-image":              {Inherited: true, Initial: "none"},
	"list-style-position":           {Inherited: true, Initial: "outside"},
	"quotes":                        {Inherited: true, Initial: "auto"},
	"content":                       {Initial: "normal"},
	"counter-reset":                 {Initial: "none"}, "counter-increment": {Initial: "none"},
	"counter-set":       {Initial: "none"},
	"text-shadow":       {Inherited: true, Initial: "none"},
	"image-rendering":   {Inherited: true, Initial: "auto"},
	"image-orientation": {Inherited: true, Initial: "from-image"},
	"accent-color":      {Inherited: true, Initial: "auto"},
	"caret-color":       {Inherited: true, Initial: "auto"},
	"visibility":        {Inherited: true, Initial: "visible"},
	"pointer-events":    {Inherited: true, Initial: "auto"},
	// inherited, where Chrome cuts a no-drag box out of the drag boxes
	// around it: the same regions, read off the element under the pointer
	"app-region": {Inherited: true, Initial: "none"},
	// inherited, as Chrome has it: an element with no rule takes its parent's
	"user-select":          {Inherited: true, Initial: "auto"},
	"text-overflow":        {Initial: "clip"},
	"scrollbar-width":      {Initial: "auto"},
	"scrollbar-color":      {Inherited: true, Initial: "auto"},
	"scrollbar-gutter":     {Initial: "auto"},
	computed.PropSnapType:  {Initial: "none"},
	computed.PropSnapAlign: {Initial: "none"},
	computed.PropSnapStop:  {Initial: "normal"},
	"scroll-padding-top":   {Initial: "auto"}, "scroll-padding-right": {Initial: "auto"},
	"scroll-padding-bottom": {Initial: "auto"}, "scroll-padding-left": {Initial: "auto"},
	"scroll-margin-top": {Initial: "0"}, "scroll-margin-right": {Initial: "0"},
	"scroll-margin-bottom": {Initial: "0"}, "scroll-margin-left": {Initial: "0"},
	computed.PropScrollBehavior: {Initial: "auto"},
	computed.PropOverscrollX:    {Initial: "auto"},
	computed.PropOverscrollY:    {Initial: "auto"},

	"background-color":               {Initial: "transparent"},
	"background-image":               {Initial: "none"}, // layers of url() or gradients, no repeating ones
	computed.PropBackgroundRepeat:    {Initial: "repeat"},
	computed.PropBackgroundSize:      {Initial: "auto"},
	computed.PropBackgroundPositionX: {Initial: "0%"},
	computed.PropBackgroundPositionY: {Initial: "0%"},
	// fixed is placed in the Document's viewport, an iframe's own
	computed.PropBackgroundAttachment: {Initial: "scroll"},
	computed.PropBackgroundOrigin:     {Initial: "padding-box"},
	computed.PropBackgroundClip:       {Initial: "border-box"},
	"mask-image":                      {Initial: "none"}, // layers of url() or gradients, as the background's
	computed.PropMaskRepeat:           {Initial: "repeat"},
	computed.PropMaskSize:             {Initial: "auto"},
	computed.PropMaskBoxSource:        {Initial: "none"},
	computed.PropMaskBoxSlice:         {Initial: "0 fill"},
	computed.PropMaskBoxWidth:         {Initial: "auto"},
	computed.PropMaskBoxOutset:        {Initial: "0"},
	computed.PropMaskBoxRepeat:        {Initial: "stretch"},
	computed.PropMaskBorderSource:     {Initial: "none"},
	computed.PropMaskBorderSlice:      {Initial: "0"},
	computed.PropMaskBorderWidth:      {Initial: "auto"},
	computed.PropMaskBorderOutset:     {Initial: "0"},
	computed.PropMaskBorderRepeat:     {Initial: "stretch"},
	computed.PropMaskBorderMode:       {Initial: "alpha"},
	computed.PropMaskPositionX:        {Initial: "0%"},
	computed.PropMaskPositionY:        {Initial: "0%"},
	computed.PropMaskOrigin:           {Initial: "border-box"},
	computed.PropMaskClip:             {Initial: "border-box"},
	computed.PropMaskMode:             {Initial: "match-source"},
	"mask-composite":                  {Initial: "add"},
	"clip-path":                       {Initial: "none"},
	"shape-outside":                   {Initial: "none"}, "shape-margin": {Initial: "0px"},
	"shape-image-threshold": {Initial: "0"},
	"offset-path":           {Initial: "none"}, "offset-distance": {Initial: "0px"},
	"offset-position": {Initial: "normal"}, "offset-anchor": {Initial: "auto"},
	"offset-rotate":              {Initial: "auto 0deg"},
	"clip":                       {Initial: "auto"},
	"object-fit":                 {Initial: "fill"},
	"object-position":            {Initial: "50% 50%"},
	"object-view-box":            {Initial: "none"},
	"box-shadow":                 {Initial: "none"},
	"filter":                     {Initial: "none"},
	"backdrop-filter":            {Initial: "none"},
	"mix-blend-mode":             {Initial: "normal"},
	"isolation":                  {Initial: "auto"},
	"backface-visibility":        {Initial: "visible"},
	"box-decoration-break":       {Initial: "slice"},
	computed.PropBackgroundBlend: {Initial: "normal"},
	computed.PropOutlineWidth:    {Initial: "medium"}, "outline-style": {Initial: "none"},
	"outline-color": {Initial: "currentcolor"}, "outline-offset": {Initial: "0"},
	computed.PropOpacity: {Initial: "1"},
	"transform":          {Initial: "none"},
	"transform-origin":   {Initial: "50% 50%"}, "perspective": {Initial: "none"},
	"perspective-origin": {Initial: "50% 50%"},
	"translate":          {Initial: "none"},
	"rotate":             {Initial: "none"},
	"scale":              {Initial: "none"},
	"appearance":         {Initial: "none"},
	"resize":             {Initial: "none"},

	"transition-property": {Initial: "all"}, "transition-duration": {Initial: "0s"},
	"transition-timing-function": {Initial: "ease"}, "transition-delay": {Initial: "0s"},
	"transition-behavior": {Initial: "normal"},
	"animation-name":      {Initial: "none"}, "animation-duration": {Initial: "0s"},
	"animation-timing-function": {Initial: "ease"}, "animation-delay": {Initial: "0s"},
	"animation-iteration-count": {Initial: "1"}, "animation-direction": {Initial: "normal"},
	"animation-fill-mode": {Initial: "none"}, "animation-play-state": {Initial: "running"},
	"animation-composition": {Initial: "replace"},

	"text-decoration-line":        {Initial: "none"},
	"text-decoration-style":       {Initial: "solid"},
	"text-decoration-color":       {Initial: "currentcolor"},
	computed.PropEmphasisStyle:    {Inherited: true, Initial: "none"},
	computed.PropEmphasisColor:    {Inherited: true, Initial: "currentcolor"},
	computed.PropEmphasisPosition: {Inherited: true, Initial: "over"},
	"text-decoration-thickness":   {Initial: "auto"},
}

// Leading are the longhands the others read, in the order they are
// applied before them: writing-mode and direction, the sides the logical
// ones stand on, color-scheme, which resolves the colours, the
// font's family, style and weight, which its own units measure, then
// font-size (em), line-height (lh) and color (currentcolor).
//
//nolint:gochecknoglobals // a fixed list
var Leading = []string{
	computed.PropWritingMode, computed.PropDirection, computed.PropColorScheme, "font-family", "font-style",
	"font-weight", "font-stretch", computed.PropFontSize, "line-height", "color",
}

// Order are the longhands as an element computes them: the leading ones first, then
// the rest by name.
//
//nolint:gochecknoglobals // derived from the properties
var Order = func() []string {
	rest := make([]string, 0, len(Known))
	for name := range Known {
		if !slices.Contains(Leading, name) {
			rest = append(rest, name)
		}
	}
	slices.Sort(rest)

	return append(slices.Clone(Leading), rest...)
}()

// Index is the place of each longhand in Order.
//
//nolint:gochecknoglobals // derived from the properties
var Index = func() map[string]int {
	index := make(map[string]int, len(Order))
	for place, name := range Order {
		index[name] = place
	}

	return index
}()
