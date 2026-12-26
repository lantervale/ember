package style

import "github.com/lantervale/ember/internal/computed"

// BlendKind is what MixBlendMode and BackgroundBlendMode take: how colours mix with
// those under them.
type BlendKind = computed.BlendMode

// The ways colours mix.
const (
	// BlendNormal covers what is under.
	BlendNormal     = computed.BlendNormal
	BlendMultiply   = computed.BlendMultiply
	BlendScreen     = computed.BlendScreen
	BlendOverlay    = computed.BlendOverlay
	BlendDarken     = computed.BlendDarken
	BlendLighten    = computed.BlendLighten
	BlendColorDodge = computed.BlendColorDodge
	BlendColorBurn  = computed.BlendColorBurn
	BlendHardLight  = computed.BlendHardLight
	BlendSoftLight  = computed.BlendSoftLight
	BlendDifference = computed.BlendDifference
	BlendExclusion  = computed.BlendExclusion
	BlendHue        = computed.BlendHue
	BlendSaturation = computed.BlendSaturation
	BlendColor      = computed.BlendColor
	BlendLuminosity = computed.BlendLuminosity
	// BlendPlusLighter adds the light of both, for MixBlendMode alone.
	BlendPlusLighter = computed.BlendPlusLighter
)

// MixBlendModeValue is what MixBlendMode is given: a BlendKind, a keyword of the
// cascade, or a late value.
type MixBlendModeValue interface {
	BlendKind | Keyword | *Late[BlendKind]
}

// MixBlendMode is how an element, with all it holds, mixes with what is drawn under it,
// up to the nearest ancestor drawn apart (Isolation).
func MixBlendMode[V MixBlendModeValue](value V) Declaration {
	return declare[BlendKind]("mix-blend-mode", value)
}

// BackgroundBlendModeValue is what BackgroundBlendMode is given: one BlendKind, one per
// layer (Layered), a keyword of the cascade, or a late value.
type BackgroundBlendModeValue interface {
	BlendKind | []BlendKind | Keyword | *Late[[]BlendKind]
}

// BackgroundBlendMode is how each picture of an element's background mixes with the
// pictures and the colour under it, never with what is behind the element.
func BackgroundBlendMode[V BackgroundBlendModeValue](value V) Declaration {
	return declareLayered[BlendKind](computed.PropBackgroundBlend, value)
}

// IsolationKind is what Isolation takes: whether an element is drawn apart. It is made
// by name: IsolationAuto, IsolationIsolate.
type IsolationKind struct {
	apart bool
}

// The ways an element is drawn: as the rest of it asks, or apart.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	IsolationAuto    = IsolationKind{}
	IsolationIsolate = IsolationKind{apart: true}
)

// IsolationValue is what Isolation is given: an IsolationKind, a keyword of the
// cascade, or a late value.
type IsolationValue interface {
	IsolationKind | Keyword | *Late[IsolationKind]
}

// Isolation is whether an element is drawn apart, so that what it holds mixes
// (MixBlendMode) and stacks (ZIndex) inside it alone.
func Isolation[V IsolationValue](value V) Declaration {
	return declareFrom("isolation", value, drawnApart)
}

// drawnApart is the engine's value of kind: whether the element is drawn apart.
func drawnApart(kind IsolationKind) bool {
	return kind.apart
}
