package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
)

func names(r *caches.Registry) []string {
	var out []string
	for _, s := range r.Stats() {
		out = append(out, s.Name)
	}

	return out
}

func countNamed(r *caches.Registry, name string) int {
	count := 0
	for _, listed := range names(r) {
		if listed == name {
			count++
		}
	}

	return count
}

func TestADocumentListsItsCachesAndEmptiedTheyLayOutTheSame(t *testing.T) {
	d := usualDocument(sheetText("p { font-weight: bold; margin: 3px }"))
	d.Body().Append(P(Text("the quick brown fox jumps over the lazy dog, again and again")))
	d.Layout(geom.V2(200, 300))
	before := boxes(d.tree.Root)

	own := []string{"measured text", "shaped runs", "glyph atlases", "kept layout", "fonts read", "pictures"}
	assert.Equal(t, own, names(d.Caches()))
	assert.Contains(t, names(caches.Shared), "parsed sheets")
	assert.Positive(t, d.Caches().Stats()[0].Entries, "the words measured are held")

	d.Caches().EmptyAll()
	caches.Shared.EmptyAll()
	d.Layout(geom.V2(210, 300))
	d.Layout(geom.V2(200, 300))

	assert.Equal(t, before, boxes(d.tree.Root), "laid out again from nothing kept, the same")
	assert.Positive(t, d.Caches().Stats()[0].Entries, "and held again")
}

func TestADocumentsFacesAtlasesAreItsOwnCacheNotTheSharedOnes(t *testing.T) {
	shared := countNamed(caches.Shared, "glyph atlas")
	doc := usualDocument(sheetText("p { font-family: monospace } em { font-family: serif }"))
	doc.Body().Append(P(Text("drawn in a page's faces, "), Em(Text("two of them"))))
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)

	w.RunFrames(2)

	assert.Equal(t, shared, countNamed(caches.Shared, "glyph atlas"), "the page's faces are not the program's")
	atlases := statsNamed(doc.Caches(), "glyph atlases")
	require.NotNil(t, atlases, "the Document lists its faces' atlases as one cache")
	assert.Positive(t, atlases.Entries, "a font a size drawn at")
	assert.Positive(t, atlases.Bytes)

	doc.Caches().Empty("glyph atlases")
	emptied := statsNamed(doc.Caches(), "glyph atlases")
	assert.Zero(t, emptied.Entries)

	doc.Body().Append(P(Text("new text, set in a font made anew")))
	w.RunFrames(2)

	assert.Positive(t, statsNamed(doc.Caches(), "glyph atlases").Entries, "new text makes the fonts again")
}

func TestTheKeptLayoutTellsWhatThePageKeepsForTheNextOne(t *testing.T) {
	d := usualDocument()
	d.Layout(geom.V2(200, 300))
	bare := statsNamed(d.Caches(), "kept layout")
	require.NotNil(t, bare)

	paragraph := P(Text("the quick brown fox jumps over the lazy dog"))
	d.Body().Append(paragraph)
	d.Layout(geom.V2(200, 300))
	filled := statsNamed(d.Caches(), "kept layout")

	assert.Equal(t, bare.Entries+1, filled.Entries)
	assert.Greater(t, filled.Bytes, bare.Bytes+2000, "nine words and the spaces between them")

	paragraph.Remove()
	d.Layout(geom.V2(200, 300))
	gone := statsNamed(d.Caches(), "kept layout")

	assert.Equal(t, bare.Entries, gone.Entries)
	assert.Less(t, gone.Bytes, filled.Bytes-2000)
}

func statsNamed(r *caches.Registry, name string) *caches.Stats {
	for _, s := range r.Stats() {
		if s.Name == name {
			return &s
		}
	}

	return nil
}
