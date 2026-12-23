package media_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/conditions"
	"github.com/lantervale/ember/ui/media"
)

func TestTheMediumIsTheEnginesOwn(t *testing.T) {
	medium := media.Media{
		Width: 800,
		Font:  media.FontUnits{Ex: 8},
	}

	assert.IsType(t, conditions.Media{}, medium)
}
