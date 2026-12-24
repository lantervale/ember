package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

// shown is how many names a cell tells before it only counts the rest.
const shown = 8

// tables are the page's, by the name of the place each goes to.
func tables(s *cut.Study, users map[string][]string) map[string]string {
	return map[string]string{
		"homes":    homesTable(s),
		"unplaced": unplacedTable(s),
		"edges":    edgesTable(s),
		"contract": contractTable(s),
		"files":    filesTable(s),
		"rows":     rowsTable(s),
		"flags":    flagsTable(s),
		"names":    namesTable(s, users),
		"ready":    code(s.Ready()) + "\n",
		"knots":    knotsTable(s),
		"tangles":  tanglesTable(s),
		"sets":     setsTable(s),
	}
}

func table(columns ...string) *strings.Builder {
	b := &strings.Builder{}
	row(b, columns...)
	b.WriteString(strings.Repeat("|---", len(columns)) + "|\n")

	return b
}

func row(b *strings.Builder, cells ...string) {
	b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
}

// code are names as code, a comma apart.
func code(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = "`" + name + "`"
	}

	return strings.Join(quoted, ", ")
}

// some are the first names, and how many follow.
func some(names []string) string {
	if len(names) <= shown {
		return code(names)
	}

	return fmt.Sprintf("%s and %d more", code(names[:shown]), len(names)-shown)
}

// bare are the names of files without what they all end with.
func bare(files []string) []string {
	names := make([]string, len(files))
	for i, file := range files {
		names[i] = strings.TrimSuffix(file, ".go")
	}

	return names
}

func homesTable(s *cut.Study) string {
	sides := []cut.Side{cut.Free, cut.Readers, cut.Leak, cut.Both}
	b := table("Home", "Files", "Lines", "Token-free", "Readers", "Engine, token leak", "Both")
	for _, home := range s.Plan.Homes {
		files, lines := 0, 0
		of := make(map[cut.Side]int, len(sides))
		for _, f := range s.Files {
			if s.Plan.Files[f.Name] != home {
				continue
			}
			files++
			lines += f.Lines
			of[s.Side(f)]++
		}

		cells := []string{"`" + string(home) + "`", fmt.Sprint(files), fmt.Sprint(lines)}
		for _, side := range sides {
			cells = append(cells, fmt.Sprint(of[side]))
		}
		row(b, cells...)
	}

	return b.String()
}

// unplacedTable are the files homes.go does not place yet.
func unplacedTable(s *cut.Study) string {
	if len(s.Plan.Homeless(s.Package)) == 0 {
		return "None.\n"
	}

	b := table("File", "Lines", "Holds")
	for _, f := range s.Files {
		if s.Plan.Place(f.Name) != cut.Unplaced {
			continue
		}
		row(b, "`"+strings.TrimSuffix(f.Name, ".go")+"`", fmt.Sprint(f.Lines), string(s.Side(f)))
	}

	return b.String()
}

func edgesTable(s *cut.Study) string {
	b := table("From", "To", "0299 allows it", "Times", "What is named, the most first")
	for _, e := range s.Edges() {
		allowed := "no"
		if e.Allowed {
			allowed = "yes"
		}
		row(b, "`"+string(e.From)+"`", "`"+string(e.To)+"`", allowed, fmt.Sprint(e.Count), some(e.Names))
	}

	return b.String()
}

func filesTable(s *cut.Study) string {
	b := table("File", "Lines", "Goes to", "Holds", "Leaves it", "What stops the rest")
	for _, f := range s.Files {
		stop := s.Stop(f.Name)
		leaves := ""
		if stop.Leaves > 0 {
			leaves = fmt.Sprintf("%d of %d", stop.Leaves, stop.Leaves+stop.Stay)
		}
		row(b,
			"`"+strings.TrimSuffix(f.Name, ".go")+"`",
			fmt.Sprint(f.Lines),
			"`"+string(s.Plan.Place(f.Name))+"`",
			string(s.Side(f)),
			leaves,
			stops(s, stop),
		)
	}

	return b.String()
}

// stops are what keeps a file from its home, in one cell.
func stops(s *cut.Study, stop cut.Stop) string {
	var why []string
	if len(stop.Parted) > 0 {
		why = append(why, "methods of "+code(stop.Parted))
	}
	for _, home := range s.Plan.Homes {
		if files := stop.Names[home]; len(files) > 0 {
			why = append(why, "→ `"+string(home)+"`: "+strings.Join(bare(files), ", "))
		}
	}
	if len(stop.Internal) > 0 {
		why = append(why, "imports "+code(stop.Internal))
	}

	return strings.Join(why, "; ")
}

func rowsTable(s *cut.Study) string {
	counts := map[string]map[string]int{}
	for _, r := range s.Rows {
		for _, file := range r.Files {
			if counts[file] == nil {
				counts[file] = map[string]int{}
			}
			counts[file][r.Builder]++
		}
	}

	b := table("File of the reader", "Entries, by what builds them")
	for _, file := range slices.Sorted(maps.Keys(counts)) {
		var built []string
		for _, builder := range slices.Sorted(maps.Keys(counts[file])) {
			built = append(built, fmt.Sprintf("`%s` %d", builder, counts[file][builder]))
		}
		row(b, "`"+strings.TrimSuffix(file, ".go")+"`", strings.Join(built, ", "))
	}

	return b.String()
}

func flagsTable(s *cut.Study) string {
	var properties []string
	for _, r := range s.Rows {
		if r.Flagged {
			properties = append(properties, r.Property)
		}
	}
	slices.Sort(properties)

	return fmt.Sprintf("%d of %d entries: %s.\n", len(properties), len(s.Rows), code(properties))
}

func namesTable(s *cut.Study, users map[string][]string) string {
	b := table("Name", "Goes to", "Named by")
	var unused []string
	for _, n := range s.Exported {
		by := users[n.Name]
		if len(by) == 0 {
			unused = append(unused, n.Name)
			continue
		}
		slices.Sort(by)
		row(b, "`"+n.Name+"`", "`"+string(s.Plan.Of(n.Decl))+"`", code(by))
	}
	fmt.Fprintf(b, "\nNamed by nobody outside `ui/css`, tests apart: %s.\n", code(unused))

	return b.String()
}

func knotsTable(s *cut.Study) string {
	b := table("Declarations", "Files", "Homes", "Types to part from their methods, and the largest knot then left")
	for _, k := range s.Knots() {
		var homes []string
		for _, home := range s.Plan.Homes {
			if n := k.Homes[home]; n > 0 {
				homes = append(homes, fmt.Sprintf("`%s` %d", home, n))
			}
		}
		var hinges []string
		for _, h := range k.Hinges {
			hinges = append(hinges, fmt.Sprintf("`%s` %d", h.Type, h.Left))
		}
		row(b,
			fmt.Sprint(len(k.Decls)),
			some(bare(k.Files)),
			strings.Join(homes, ", "),
			strings.Join(hinges, ", "),
		)
	}

	return b.String()
}

func tanglesTable(s *cut.Study) string {
	b := table("Files", "Which")
	for _, group := range s.FileCycles() {
		slices.Sort(group)
		row(b, fmt.Sprint(len(group)), some(bare(group)))
	}

	return b.String()
}

func setsTable(s *cut.Study) string {
	b := table("Home", "Files that go together", "Files that go alone")
	for _, home := range s.Plan.Homes {
		sets := s.Sets(home)
		var together []string
		for _, group := range sets.Together {
			together = append(together, fmt.Sprintf("**%d**: %s", len(group), strings.Join(bare(group), ", ")))
		}
		row(b, "`"+string(home)+"`", strings.Join(together, "<br>"), strings.Join(bare(sets.Alone), ", "))
	}

	return b.String()
}
