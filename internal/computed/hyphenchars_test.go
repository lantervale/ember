package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestHyphenCharsLeaveUnsaidWhatFollowsFromTheOthers(t *testing.T) {
	t.Parallel()
	two := computed.HyphenLimit{N: 2}
	auto := computed.HyphenLimit{Auto: true}

	assert.Equal(t, 2, computed.HyphenChars{Count: 3, Limits: [3]computed.HyphenLimit{{N: 5}, two, two}}.Unsaid().Count,
		"a third that is the second")
	assert.Equal(t, 1, computed.HyphenChars{Count: 3, Limits: [3]computed.HyphenLimit{{N: 5}, auto, auto}}.Unsaid().Count,
		"then a second that is auto")
	assert.Equal(t, 3, computed.HyphenChars{Count: 3, Limits: [3]computed.HyphenLimit{{N: 5}, two, {N: 3}}}.Unsaid().Count,
		"three that differ stay said")
	assert.Equal(t, 2, computed.HyphenChars{Count: 2, Limits: [3]computed.HyphenLimit{{N: 5}, two}}.Unsaid().Count)
}
