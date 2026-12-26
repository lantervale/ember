package media_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/ui/media"
)

func TestTheMediumIsTheEnginesOwn(t *testing.T) {
	medium := media.Media{
		Width: 800,
		Font:  media.FontUnits{Ex: 8},
	}

	assert.IsType(t, conditions.Media{}, medium)
}

// A condition nobody made holds nowhere, turned round or not.
func TestTheZeroConditionNeverHolds(t *testing.T) {
	var zero media.Condition

	for _, condition := range []media.Condition{zero, media.Not(zero), media.All(zero), media.Any(zero)} {
		assert.False(t, conditions.MatchesMedium(conditions.Asking(condition), media.Media{Width: 800}))
	}
}
