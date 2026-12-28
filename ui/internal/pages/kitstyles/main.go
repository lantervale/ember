// Command kitstyles writes the computed style of every part of the kit, with every option and in
// every container, one element a line, for kitdiff to compare with another commit's: the
// part, its container, the option and the element's place in the part, then its properties,
// all between tabs.
package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

// alone is the container of nothing round the part, where the options are tried two at a time
// as well.
const alone = "nothing"

func main() {
	out := bufio.NewWriter(os.Stdout)
	for _, part := range slices.Sorted(maps.Keys(parts())) {
		for _, container := range slices.Sorted(maps.Keys(containers())) {
			write(out, part, container)
		}
	}
	if err := out.Flush(); err != nil {
		log.Fatal(err)
	}
}

// write writes part in container with each option, all in one page.
func write(out *bufio.Writer, part, container string) {
	page := usual.Document(kit.Theme())
	build, around := parts()[part], containers()[container]
	made := map[string]*ui.Node{}
	all := options()
	if container == alone {
		maps.Copy(all, together())
	}
	names := slices.Sorted(maps.Keys(all))
	for _, name := range names {
		asked := all[name]
		n := build(asked.given()...)
		page.Body().Append(around(n))
		if asked.states != 0 {
			pages.Pin(page, n, asked.states)
		}
		made[name] = n
	}
	page.Layout(geom.V2(800, 600))

	for _, name := range names {
		at := 0
		made[name].Walk(func(n *ui.Node) bool {
			if n.IsText() {
				return false
			}
			at++
			fmt.Fprintf(out, "%s\t%s\t%s\t%d %s%s\n", part, container, name, at, n.TagName(), properties(page, n))

			return true
		})
	}
}

func properties(page *ui.Document, n *ui.Node) string {
	all := &strings.Builder{}
	for _, property := range css.ComputedStyle(page, n) {
		if !strings.HasPrefix(property.Name, "--") {
			fmt.Fprintf(all, "\t%s: %s", property.Name, property.Value)
		}
	}

	return all.String()
}
