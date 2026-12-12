package desktop //nolint:testpackage // tests the unexported queue of what the system opens

import (
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
)

func TestWhatTheSystemOpensIsEmittedOnceAsTheNextFrameBegins(t *testing.T) {
	w := world.New()
	var files world.Reader[platform.FilesOpened]
	var links world.Reader[platform.LinkOpened]
	var gotFiles []platform.FilesOpened
	var gotLinks []platform.LinkOpened
	w.On(world.Update, "read", func(f world.Frame) {
		for e := range files.Read(f.World) {
			gotFiles = append(gotFiles, e)
		}
		for e := range links.Read(f.World) {
			gotLinks = append(gotLinks, e)
		}
	})
	var q opens
	q.file("/tmp/a.txt")
	q.link("light://home")
	q.file("/tmp/b.txt")
	q.link("https://example.org/")

	q.emit(w)
	w.RunFrames(1)

	assert.Equal(t, []platform.FilesOpened{{Paths: []string{"/tmp/a.txt", "/tmp/b.txt"}}}, gotFiles,
		"the files of a frame come together")
	assert.Equal(t, []platform.LinkOpened{{URL: "light://home"}, {URL: "https://example.org/"}}, gotLinks,
		"each link on its own, in the order the system sent them")

	q.emit(w)
	w.RunFrames(1)

	assert.Len(t, gotFiles, 1, "emitted once")
	assert.Len(t, gotLinks, 2)
}

func TestNothingOpenedEmitsNothing(t *testing.T) {
	w := world.New()
	var files world.Reader[platform.FilesOpened]
	var q opens

	q.emit(w)
	w.RunFrames(1)

	assert.Zero(t, files.Count(w))
}
