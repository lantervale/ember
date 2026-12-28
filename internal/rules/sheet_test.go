package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/fontfaces"
	"github.com/lantervale/ember/internal/rules"
)

func TestASheetIsIndexedOnce(t *testing.T) {
	sheet := &rules.Sheet{Name: "t.css"}
	built := 0
	build := func(of *rules.Sheet) any {
		built++

		return of.Name
	}

	first := sheet.Index(build)
	second := sheet.Index(build)

	assert.Equal(t, "t.css", first)
	assert.Equal(t, first, second)
	assert.Equal(t, 1, built)
}

func TestASheetListsItsFontFaces(t *testing.T) {
	regular := fontfaces.Face{Family: "Body"}
	bold := fontfaces.Face{Family: "Title"}
	sheet := &rules.Sheet{
		Faces: []rules.SheetFontFace{
			{Face: regular},
			{Face: bold, Layer: 1},
		},
	}

	assert.Equal(t, []fontfaces.Face{regular, bold}, sheet.FontFaces())
	assert.Nil(t, (&rules.Sheet{}).FontFaces())
}

func TestASheetWrittenInGoSplitsAndJoinsWithoutALanguage(t *testing.T) {
	whole := &rules.Sheet{
		Name:  "mine",
		Rules: []rules.SheetRule{{Media: []int{1}}, {}},
		Media: []*conditions.List{{}, {}},
	}

	parts := whole.Split()

	require.Len(t, parts, 2)
	assert.Equal(t, whole.Rules[:1], parts[0].Rules)
	assert.Equal(t, whole.Rules[1:], parts[1].Rules)

	joined, warns := rules.CurrentReader().Joined("mine", "", parts)

	assert.Equal(t, whole, joined)
	assert.Empty(t, warns)
}
