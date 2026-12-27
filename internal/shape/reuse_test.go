package shape_test

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/shape"
)

// written are a text of each script of the fonts in testdata.
var written = []struct{ path, text string }{ //nolint:gochecknoglobals // a list, never changed
	{"testdata/go-features.ttf", "The office affine fluff"},
	{"testdata/go-arabic.ttf", "سلام"},
	{"testdata/noto-devanagari.ttf", "क्षत्रिय हिन्दी"},
	{"testdata/go-kana.ttf", "カタカナ"},
	{"testdata/noto-hebrew.ttf", "שָׁלוֹם"},
}

func TestShapingARunInPlaceAllocatesNothing(t *testing.T) {
	src, f, ok := loadFace(t, "testdata/go-features.ttf", 0)
	require.True(t, ok)
	text := "The office affine fluff"
	p := f.Plan(shape.Script(text), "")
	first := run(t, src, text)
	again := slices.Clone(first)
	p.ShapeIn(again, "", "")

	allocated := testing.AllocsPerRun(100, func() {
		again = append(again[:0], first...)
		p.ShapeIn(again, "of", "it")
	})
	assert.Zero(t, allocated)
}

func TestShapeLeavesItsRunAsItWas(t *testing.T) {
	for _, w := range written {
		src, f, ok := loadFace(t, w.path, 0)
		require.True(t, ok)
		given := run(t, src, w.text)
		before := slices.Clone(given)
		f.Plan(shape.Script(w.text), "").Shape(given)
		assert.Equal(t, before, given, w.text)
	}
}

// TestRunsShapedAtOnceDoNotMix shapes texts of one font on several goroutines, which the
// race detector watches too: what a run was shaped to is its own once ShapeIn returns.
func TestRunsShapedAtOnceDoNotMix(t *testing.T) {
	for _, w := range written {
		src, f, ok := loadFace(t, w.path, 0)
		require.True(t, ok)
		p := f.Plan(shape.Script(w.text), "")

		var wait sync.WaitGroup
		for length := 1; length <= 8; length++ {
			glyphs := run(t, src, strings.Repeat(w.text, length))
			want := hb(p.ShapeIn(slices.Clone(glyphs), "", ""))
			wait.Go(func() {
				for range 200 {
					shaped := p.ShapeIn(slices.Clone(glyphs), "", "")
					if got := hb(shaped); got != want {
						t.Errorf("%q, %d times: %s, want %s", w.text, length, got, want)

						return
					}
				}
			})
		}
		wait.Wait()
	}
}
