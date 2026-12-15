package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/geom"
)

func names(r *caches.Registry) []string {
	var out []string
	for _, s := range r.Stats() {
		out = append(out, s.Name)
	}

	return out
}

func TestADocumentListsItsCachesAndEmptiedTheyLayOutTheSame(t *testing.T) {
	d := NewDocument(CSS("p { font-weight: bold; margin: 3px }"))
	d.Body().Append(P(Text("the quick brown fox jumps over the lazy dog, again and again")))
	d.Layout(geom.V2(200, 300))
	before := boxes(d.tree.Root)

	assert.Equal(t, []string{"measured text", "shaped runs"}, names(d.Caches()))
	assert.Contains(t, names(caches.Shared), "parsed sheets")
	assert.Positive(t, d.Caches().Stats()[0].Entries, "the words measured are held")

	d.Caches().EmptyAll()
	caches.Shared.EmptyAll()
	d.Layout(geom.V2(210, 300))
	d.Layout(geom.V2(200, 300))

	assert.Equal(t, before, boxes(d.tree.Root), "laid out again from nothing kept, the same")
	assert.Positive(t, d.Caches().Stats()[0].Entries, "and held again")
}
