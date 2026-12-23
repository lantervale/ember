package agent_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/agent"
)

func TestAColourAttributeReadsAsHTMLsLegacyColours(t *testing.T) {
	tests := map[string]struct {
		value string
		want  uint32
	}{
		"a name":                               {"red", 0xff0000},
		"a name in capitals, spaces round it":  {" RebeccaPurple\n", 0x663399},
		"three digits after a #":               {"#fA0", 0xffaa00},
		"three digits alone, one a channel":    {"fA0", 0x0f0a00},
		"six digits":                           {"#123456", 0x123456},
		"six digits alone":                     {"123456", 0x123456},
		"four digits, filled to six":           {"#abcd", 0xabcd00},
		"a word that is no colour":             {"chucknorris", 0xc00000},
		"a function of CSS":                    {"rgb(1, 2, 3)", 0x001000},
		"a # alone":                            {"#", 0x000000},
		"digits past the third not read":       {"#1234567890ab", 0x125690},
		"zeros every channel starts with":      {"000100020003", 0x010203},
		"only the last eight digits a channel": {"ff12000000ff34000000ff56000000", 0x123456},
		"no more than 128 characters":          {strings.Repeat("0", 128) + "ffff", 0x000000},
		"a character out of the first plane":   {"\U0001F600ff", 0x00ff00},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, given := agent.LegacyColour(test.value)

			assert.True(t, given)
			assert.Equalf(t, test.want, got, "%#06x, want %#06x", got, test.want)
		})
	}
}

func TestAnEmptyOrTransparentColourAttributeSaysNothing(t *testing.T) {
	for _, value := range []string{"", " \t\n", "transparent", " Transparent "} {
		_, given := agent.LegacyColour(value)

		assert.False(t, given, "%q", value)
	}
}
