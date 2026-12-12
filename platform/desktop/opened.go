package desktop

import (
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"
)

// systemOpens is what the system has handed the program to open, which
// AppKit fills while the loop polls events and the loop emits as each
// frame begins.
var systemOpens opens //nolint:gochecknoglobals // AppKit calls back with no state of ours

// opens is what the system has handed the program to open since the last
// frame: files and links, each kept in the order they came.
type opens struct {
	files []string
	links []string
}

func (q *opens) file(path string) { q.files = append(q.files, path) }

func (q *opens) link(url string) { q.links = append(q.links, url) }

// emit emits what was opened since it last ran into w, the files as one
// FilesOpened and each link as a LinkOpened, and forgets it.
func (q *opens) emit(w *world.World) {
	if len(q.files) > 0 {
		opened := platform.FilesOpened{Paths: q.files}
		world.Emit(w, opened)
	}
	for _, url := range q.links {
		opened := platform.LinkOpened{URL: url}
		world.Emit(w, opened)
	}
	q.files = nil
	q.links = nil
}
