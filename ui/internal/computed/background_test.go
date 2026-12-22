package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestABackgroundHasALayerAPicture(t *testing.T) {
	var l computed.Look
	assert.Equal(t, 1, l.BackgroundLayers(), "none is one layer, under the colour")
	assert.False(t, l.HasBackgroundImage())
	l.BackgroundImages = []computed.Image{{Source: "a.png"}, {}, {Source: "c.png"}}
	assert.Equal(t, 3, l.BackgroundLayers())
	assert.True(t, l.HasBackgroundImage())
}

func TestALayerTakesItsLonghandsRepeated(t *testing.T) {
	l := computed.Look{
		BackgroundImages:     []computed.Image{{Source: "a.png"}, {Source: "b.png"}, {Source: "c.png"}},
		BackgroundPositionsX: []computed.BackgroundPosition{{X: computed.Px(1)}, {X: computed.Px(2)}},
		BackgroundRepeats:    []computed.BackgroundRepeat{{X: computed.TileNoRepeat, Y: computed.TileSpace}},
		BackgroundClips: []computed.BackgroundBox{
			computed.UnderPadding, computed.UnderContent, computed.UnderBorder, computed.UnderPadding,
		},
		BackgroundAttachments: []computed.BackgroundAttachment{computed.AttachFixed, computed.AttachLocal},
	}
	third := l.BackgroundLayer(2)
	assert.Equal(t, "c.png", third.Image.Source)
	assert.Equal(t, computed.Px(1), third.Position.X, "a list shorter than the pictures starts again")
	assert.Equal(t, computed.BackgroundRepeat{X: computed.TileNoRepeat, Y: computed.TileSpace}, third.Repeat)
	assert.Equal(t, computed.UnderBorder, third.Clip, "a longer one is cut")
	assert.Equal(t, computed.AttachFixed, third.Attachment)
	assert.Equal(t, computed.AttachLocal, l.BackgroundLayer(1).Attachment)
	assert.Equal(t, computed.InitialBox, third.Origin, "no list is the initial value")
	assert.Equal(t, computed.BackgroundSize{}, third.Size)
}

func TestAnUnsetPositionIsTheTopLeftCorner(t *testing.T) {
	var l computed.Look
	p := l.BackgroundLayer(0).Position
	assert.True(t, p.X.IsPercent && p.Y.IsPercent, "0% 0%, as CSS computes it")
	assert.Zero(t, p.X.At(100))
}
