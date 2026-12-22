package shape_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/shape"
)

func TestLettersJoinAcrossRunesAsTheyDoAcrossStrings(t *testing.T) {
	cases := []struct {
		before, after string
		joins         bool
	}{
		{"سلا", "م", true},
		{"ab", "cd", false},
		{"", "", false},
		{"سل", "", true},
		{"", "َم", true},
		{"abَ", "cd", false},
		{"a", "\u200Dم", true},
	}
	for _, c := range cases {
		assert.Equal(t, shape.JoinsAcross(c.before, c.after), shape.JoinsAcrossRunes([]rune(c.before), []rune(c.after)),
			"%q|%q as strings", c.before, c.after)
		assert.Equal(t, c.joins, shape.JoinsAcrossRunes([]rune(c.before), []rune(c.after)), "%q|%q", c.before, c.after)
	}
}
