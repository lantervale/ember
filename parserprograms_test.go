package ember_test

import (
	"path"
	"slices"
	"strings"
	"testing"
)

// proofsOfTheCut are the programs that set no CSS text and get the parser all the
// same. Both leave the list at the cut of decision 0299, which they prove.
var proofsOfTheCut = []string{ //nolint:gochecknoglobals // the guarded list
	// The kit and typed styles only: free once the kit's look is not text.
	"examples/53-pointer-lock",
	// ui alone: free once ui does not import the parser.
	"examples/95-selectors",
}

// parserPrograms are the other examples and games whose imports lead to the parser.
// They set CSS text of their own, or their kit does. The list only shrinks.
var parserPrograms = []string{ //nolint:gochecknoglobals // the guarded list
	"examples/09-window",
	"examples/10-multi-window",
	"examples/11-files",
	"examples/12-menus",
	"examples/13-notifications",
	"examples/14-tray-and-dock",
	"examples/15-ui-elements",
	"examples/16-layout",
	"examples/17-controls",
	"examples/18-text-editing",
	"examples/19-themes",
	"examples/20-hud-over-world",
	"examples/21-custom-elements",
	"examples/22-testing-ui",
	"examples/50-emoji",
	"examples/92-ui-kit",
	"examples/93-html-elements",
	"examples/94-behaviours",
	"examples/internal/look3d",
	"games/2048",
	"games/flap",
	"games/snake",
	"games/tetris",
}

// parserPackages are the CSS language: the folder it is in, and the name it keeps.
var parserPackages = []string{"ui/css", "css"} //nolint:gochecknoglobals // a fixed list

func TestOnlyTheListedProgramsReachTheParser(t *testing.T) {
	imports, programs := importGraph(sourceFiles(t))
	listed := slices.Concat(proofsOfTheCut, parserPrograms)

	for _, program := range programs {
		chain := wayToTheParser(imports, program)
		isListed := slices.Contains(listed, program)
		if len(chain) > 0 && !isListed {
			t.Errorf("%s reaches the CSS parser: %s", program, strings.Join(chain, " > "))
		}
		if len(chain) == 0 && isListed {
			t.Errorf("%s no longer reaches the CSS parser: take it off its list", program)
		}
	}
	for _, program := range listed {
		if !slices.Contains(programs, program) {
			t.Errorf("%s is no program of examples or games: take it off its list", program)
		}
	}
}

func TestTheWayToTheParserIsTheShortest(t *testing.T) {
	imports := map[string][]string{
		"examples/typed": {"ui/style", "world"},
		"examples/kit":   {"world", "kit", "look"},
		"look":           {"css"},
		"kit":            {"ui"},
		"ui":             {"ui/style", "ui/css"},
		"ui/css":         {"ui/style"},
	}
	ways := map[string][]string{
		"examples/typed": nil,
		"examples/kit":   {"examples/kit", "look", "css"},
		"ui":             {"ui", "ui/css"},
	}

	for from, want := range ways {
		if way := wayToTheParser(imports, from); !slices.Equal(way, want) {
			t.Errorf("from %s: %v, want %v", from, way, want)
		}
	}
}

// importGraph is what each package of the module imports of it, and the programs
// among the examples and the games.
func importGraph(sources []sourceFile) (map[string][]string, []string) {
	imports := map[string][]string{}
	var programs []string
	for _, f := range sources {
		folder := path.Dir(f.path)
		imports[folder] = append(imports[folder], f.imports...)

		shown := strings.HasPrefix(folder, "examples/") || strings.HasPrefix(folder, "games/")
		if f.program && shown && !slices.Contains(programs, folder) {
			programs = append(programs, folder)
		}
	}

	return imports, programs
}

// wayToTheParser are the packages from one to the parser, both included, by the
// fewest imports; nil where none leads there.
func wayToTheParser(imports map[string][]string, from string) []string {
	ways := [][]string{{from}}
	seen := map[string]bool{from: true}
	for len(ways) > 0 {
		way := ways[0]
		ways = ways[1:]

		last := way[len(way)-1]
		if slices.Contains(parserPackages, last) {
			return way
		}
		for _, next := range imports[last] {
			if !seen[next] {
				seen[next] = true
				ways = append(ways, append(slices.Clone(way), next))
			}
		}
	}

	return nil
}
