package dom //nolint:testpackage // reads the list a parent keeps

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// settledList is a list of count rows with no mark on it nor below.
func settledList(count int) (*Node, []*Node) {
	list := NewElement(Ul)
	for range count {
		list.Append(NewElement(Li))
	}
	rows := list.Children()
	for _, n := range append(rows, list) {
		n.pipe.Dirty = 0
		ClearBelow(n)
	}

	return list, rows
}

func markedIn(n *Node) []*Node {
	var children []*Node
	for marked := MarkedOf(n); marked.More(); {
		children = append(children, marked.Child())
	}

	return children
}

func TestAParentOfManyListsItsMarkedChildrenOnce(t *testing.T) {
	list, rows := settledList(100)

	rows[7].AddClass("a")
	rows[3].AddClass("a")
	rows[7].AddClass("b")

	assert.True(t, ListsMarked(list))
	assert.Equal(t, []*Node{rows[7], rows[3]}, markedIn(list))

	ClearBelow(list)
	assert.False(t, ListsMarked(list))
	rows[7].AddClass("c")
	assert.Equal(t, []*Node{rows[7]}, markedIn(list), "listed again once cleared")
}

func TestAParentWalksAllItsChildrenWhereItCannotTell(t *testing.T) {
	cases := map[string]func(list *Node, rows []*Node){
		"many marked": func(_ *Node, rows []*Node) {
			for _, row := range rows[:40] {
				row.AddClass("a")
			}
		},
		"one taken out and put back": func(list *Node, rows []*Node) {
			rows[7].AddClass("a")
			rows[7].Remove()
			list.InsertBefore(rows[7], rows[20])
		},
		"one added": func(list *Node, rows []*Node) {
			rows[7].AddClass("a")
			list.Append(NewElement(Li))
		},
		"one taken out, css having run": func(list *Node, rows []*Node) {
			rows[7].AddClass("a")
			rows[9].Remove()
			list.pipe.Dirty &^= DirtyTree
		},
		"all to walk, then one marked": func(list *Node, rows []*Node) {
			rows[7].AddClass("a")
			WalkAll(list)
			rows[8].AddClass("a")
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			list, rows := settledList(100)

			change(list, rows)

			assert.False(t, ListsMarked(list))
			assert.Equal(t, list.Children(), markedIn(list))
			for _, row := range rows {
				assert.False(t, row.pipe.listed)
			}
		})
	}
}

func TestAParentOfFewWalksThemAll(t *testing.T) {
	list, rows := settledList(listsFrom - 1)

	rows[7].AddClass("a")

	assert.Equal(t, rows, markedIn(list))
}

// What is marked below is told through MarkAbove alone, which lists it: a flag written by hand
// would have a parent pass over the child it is for.
func TestTheFlagBelowIsWrittenHereAlone(t *testing.T) {
	written := regexp.MustCompile(`Dirty\s*(\|=|&\^=|=)[^=].*DirtyDescendant`)
	root := filepath.Join("..", "..")
	files := 0

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && strings.HasPrefix(entry.Name(), ".") && path != root {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || filepath.Base(path) == "marked.go" {
			return nil
		}
		files++
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		assert.Empty(t, written.FindAllString(string(source), -1), path)

		return nil
	})

	require.NoError(t, err)
	assert.Greater(t, files, 500, "the module's files")
}

// A walk of the marked children asks for no memory, listed or not: a restyle makes one at
// each parent it passes.
//
// Not parallel: AllocsPerRun refuses a parallel test.
func TestAWalkOfTheMarkedChildrenAllocatesNothing(t *testing.T) {
	many, rows := settledList(100)
	rows[7].AddClass("a")
	few, _ := settledList(10)

	for _, list := range []*Node{many, few} {
		seen := 0
		allocated := testing.AllocsPerRun(20, func() {
			for marked := MarkedOf(list); marked.More(); {
				if !marked.Child().IsText() {
					seen++
				}
			}
		})

		assert.Zero(t, allocated)
		assert.Positive(t, seen)
	}
}
