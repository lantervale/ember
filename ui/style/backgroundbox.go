package style

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
)

// BackgroundBox is what BackgroundClip and BackgroundOrigin take: a part of an
// element's box. It is made by name: BackgroundBorderBox, BackgroundPaddingBox,
// BackgroundContentBox, BackgroundText.
type BackgroundBox struct {
	area backgroundArea
}

type backgroundArea uint8

const (
	areaInitial backgroundArea = iota
	areaBorder
	areaPadding
	areaContent
	areaText
)

// The parts of an element's box a background is drawn in.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// BackgroundBorderBox goes to the outer edge of the border.
	BackgroundBorderBox = BackgroundBox{area: areaBorder}
	// BackgroundPaddingBox goes to the inner edge of the border.
	BackgroundPaddingBox = BackgroundBox{area: areaPadding}
	// BackgroundContentBox is what the padding leaves.
	BackgroundContentBox = BackgroundBox{area: areaContent}
	// BackgroundText is the letters of the element's text, for BackgroundClip
	// alone. They hide the background unless their TextFillColor lets it through.
	BackgroundText = BackgroundBox{area: areaText}
)

// refusedBox is a box neither property takes.
const refusedBox = computed.BackgroundBox(math.MaxUint8)

// BackgroundBoxValue is what BackgroundClip and BackgroundOrigin are given: one
// BackgroundBox, one per layer (Layered), a keyword of the cascade, or a late value.
type BackgroundBoxValue interface {
	BackgroundBox | []BackgroundBox | Keyword | *Late[[]BackgroundBox]
}

// BackgroundClip is the part of an element's box its background is seen in, layer by
// layer: BackgroundBorderBox unless given. The colour is seen in the last layer's.
func BackgroundClip[V BackgroundBoxValue](value V) Declaration {
	return declareBoxes(computed.PropBackgroundClip, value, clipBox)
}

// BackgroundOrigin is the part of an element's box the pictures of its background are
// placed and sized in, layer by layer: BackgroundPaddingBox unless given.
func BackgroundOrigin[V BackgroundBoxValue](value V) Declaration {
	return declareBoxes(computed.PropBackgroundOrigin, value, originBox)
}

func clipBox(box BackgroundBox) computed.BackgroundBox {
	switch box.area {
	case areaInitial, areaBorder:
		return computed.InitialBox
	case areaPadding:
		return computed.UnderPadding
	case areaContent:
		return computed.UnderContent
	case areaText:
		return computed.UnderText
	default:
		return refusedBox
	}
}

func originBox(box BackgroundBox) computed.BackgroundBox {
	switch box.area {
	case areaInitial, areaPadding:
		return computed.InitialBox
	case areaBorder:
		return computed.UnderBorder
	case areaContent:
		return computed.UnderContent
	case areaText:
		return computed.UnderText
	default:
		return refusedBox
	}
}

// declareBoxes is a declaration of the boxes of a background's layers, each as the
// property counts it.
func declareBoxes[V BackgroundBoxValue](
	name string,
	value V,
	boxOf func(BackgroundBox) computed.BackgroundBox,
) Declaration {
	boxesOf := func(layers []BackgroundBox) []computed.BackgroundBox {
		if len(layers) == 0 {
			layers = []BackgroundBox{{}}
		}

		boxes := make([]computed.BackgroundBox, len(layers))
		for i, layer := range layers {
			boxes[i] = boxOf(layer)
		}

		return boxes
	}

	if one, isOne := any(value).(BackgroundBox); isOne {
		return declareFrom(name, []BackgroundBox{one}, boxesOf)
	}

	return declareFrom(name, value, boxesOf)
}

// BackgroundAttachmentKind is what BackgroundAttachment takes: what a layer's picture
// moves with.
type BackgroundAttachmentKind = computed.BackgroundAttachment

// What a layer's picture moves with.
const (
	// AttachToBox keeps the picture in its element's box, whose own content scrolls
	// over it.
	AttachToBox = computed.AttachScroll
	// AttachToWindow keeps it in the window: the element is a hole it is seen through.
	AttachToWindow = computed.AttachFixed
	// AttachToContent scrolls it with the element's content.
	AttachToContent = computed.AttachLocal
)

// BackgroundAttachmentValue is what BackgroundAttachment is given: one
// BackgroundAttachmentKind, one per layer (Layered), a keyword of the cascade, or a
// late value.
type BackgroundAttachmentValue interface {
	BackgroundAttachmentKind | []BackgroundAttachmentKind | Keyword | *Late[[]BackgroundAttachmentKind]
}

// BackgroundAttachment is what the pictures of an element's background move with, layer
// by layer.
func BackgroundAttachment[V BackgroundAttachmentValue](value V) Declaration {
	return declareLayered[BackgroundAttachmentKind](computed.PropBackgroundAttachment, value)
}
