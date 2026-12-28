package conditions_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/values"
)

func TestTheInitialUnitsAreCSSsFallbacksOffASixteenPixelFont(t *testing.T) {
	t.Parallel()
	u := conditions.InitialUnits(conditions.Media{Width: 800, Height: 600})

	assert.Equal(t, 16.0, u.Em)
	assert.Equal(t, 16.0, u.Rem)
	assert.Equal(t, 8.0, u.Rel[values.UnitEx], "ex is half an em")
	assert.Equal(t, 8.0, u.Rel[values.UnitRch], "the root's ch is half an em too")
	assert.Equal(t, 16.0, u.Rel[values.UnitCap])
	assert.InDelta(t, 19.2, u.Rel[values.UnitLh], 1e-9, "lines 1.2 em apart")
	assert.Equal(t, 8.0, u.Rel[values.UnitVw])
	assert.Equal(t, 6.0, u.Rel[values.UnitVh])
	assert.Equal(t, 6.0, u.Rel[values.UnitVmin])
	assert.Equal(t, 8.0, u.Rel[values.UnitVmax])
	assert.Equal(t, 8.0, u.Rel[values.UnitCqw], "a container unit stands for the viewport")
	assert.Equal(t, 6.0, u.Rel[values.UnitCqmin])
}

func TestTheInitialUnitsTakeTheMediumsFont(t *testing.T) {
	t.Parallel()
	m := conditions.Media{Width: 100, Height: 100, Font: conditions.FontUnits{Ex: 7, Ch: 9, Cap: 11, Ic: 15, Line: 20}}

	u := conditions.InitialUnits(m)

	assert.Equal(t, 7.0, u.Rel[values.UnitEx])
	assert.Equal(t, 9.0, u.Rel[values.UnitCh])
	assert.Equal(t, 11.0, u.Rel[values.UnitRcap], "the root's too")
	assert.Equal(t, 15.0, u.Rel[values.UnitIc])
	assert.Equal(t, 20.0, u.Rel[values.UnitLh])
}
