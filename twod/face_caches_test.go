package twod //nolint:testpackage // white-box: wraps a face as ui does, through draw.Wrap

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/draw"
)

func TestAFaceBuiltOnTheProgramsIsListedWithTheSharedCachesAndAPagesIsNot(t *testing.T) {
	before := len(caches.Shared.List())

	Regular().With(Fallback(Mono()))

	assert.Len(t, caches.Shared.List(), before+1, "a program's face with fallbacks has atlases of its own to list")

	df, err := draw.ParseFace("page", gomono.TTF)
	require.NoError(t, err)
	page, ok := draw.Wrap(df).(*Face)
	require.True(t, ok)

	page.With(Fallback(Mono()))

	assert.Len(t, caches.Shared.List(), before+1, "a page's face is its Document's to list, and goes with it")
	assert.Same(t, df, draw.Unwrap(page), "ui reads a page face's atlases through draw")
}
