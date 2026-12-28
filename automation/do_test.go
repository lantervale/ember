package automation_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/world"
)

// recorded draws elements of these names, as widgets do each frame.
func recorded(auto *automation.Automation, names ...string) {
	for _, name := range names {
		auto.Take(name)
		auto.Record(automation.Element{ID: name})
	}
}

func TestAnActOnANameThatIsNotThereSaysWhichAre(t *testing.T) {
	auto := automation.New(automation.Recording())
	done := auto.Queue("settings/nmae", automation.ActType, "Ada")

	for i := range uint64(40) {
		recorded(auto, "settings/name", "settings/save")
		auto.EndFrame(i)
	}

	err := (<-done).Err
	require.ErrorIs(t, err, automation.ErrNotFound)
	assert.EqualError(t, err, "automation: element not drawn: settings/nmae; drawn are settings/name, settings/save")
}

func TestTheNamesOfALongScreenAreCut(t *testing.T) {
	auto := automation.New(automation.Recording())
	done := auto.Queue("save", automation.ActPress, nil)
	var names []string
	for i := range 30 {
		names = append(names, fmt.Sprint("row-", i))
	}

	for i := range uint64(40) {
		recorded(auto, names...)
		auto.EndFrame(i)
	}

	err := (<-done).Err
	assert.ErrorContains(t, err, "row-0, row-1, ")
	assert.ErrorContains(t, err, "row-19 and 10 more")
}

func TestAnActInAWorldThatDrawsNothingSaysSo(t *testing.T) {
	auto := automation.New(automation.Recording())
	w := world.New()
	auto.Build(w)

	_, err := auto.Do(w, "save", automation.ActPress, nil)

	require.EqualError(t, err, "automation: element not drawn: save; nothing is drawn")
}

func TestAnActWithoutRecordingSaysHowToTurnItOn(t *testing.T) {
	auto := automation.New()

	_, err := auto.Do(world.New(), "save", automation.ActPress, nil)

	require.ErrorContains(t, err, "automation.Recording()")
}
