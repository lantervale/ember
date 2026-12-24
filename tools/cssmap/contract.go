package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

// contract are the names of the engine the language keeps naming after the
// cut: the border of decision 0301, as its record lists them. The page's table
// and -contract tell them from the names that must reach zero before the cut.
// A name joins this list only with the record, which the test holds it to.
func contract() []string {
	return strings.Fields(`
		customsWorkerPlug registrarPlug styleReaderPlug tryTurnerPlug imageWriterPlug
		fontDeclarations fontReads registeredProperties shares
		answers imageElement
		elementRead elementRead.style elementRead.units elementRead.place elementRead.longhandOf
		elementRead.settledLate elementRead.lineCount elementRead.snappedWidth blankElement heldValue
		StyledElement StyledElement.styled StyledElement.style StyledElement.applying StyledElement.inspected
		StyledElement.inspectedPseudo StyledElement.movingStyle
		inspectedElement inspectedElement.read inspectedElement.declaration inspectedElement.inheritsFrom
		inspectedElement.ownInitial inspectedElement.inTopLayer found
		Transitions Transitions.redefine takesPart`)
}

// taken is a name of the engine that the language uses, and how many times.
type taken struct {
	Name, File string
	Uses       int
}

// takenOfEngine are the names of the engine that the language's declarations
// name, constants and the unplaced left out as in Edges, told apart into
// those of the contract and the rest, each list the most used first.
func takenOfEngine(s *cut.Study, contract []string) ([]taken, []taken) {
	var agreed, rest []taken
	uses := map[*cut.Decl]int{}
	for n := range namedOfEngine(s) {
		if n.Constant {
			continue
		}
		uses[n]++
	}

	for n, times := range uses {
		one := taken{Name: n.Name, File: n.File, Uses: times}
		if slices.Contains(contract, n.Name) {
			agreed = append(agreed, one)
		} else {
			rest = append(rest, one)
		}
	}
	mostUsedFirst(agreed)
	mostUsedFirst(rest)

	return agreed, rest
}

// namedOfEngine yields each time a declaration of the language names one of
// the engine, the unplaced left out.
func namedOfEngine(s *cut.Study) func(yield func(*cut.Decl) bool) {
	return func(yield func(*cut.Decl) bool) {
		for _, d := range s.Decls {
			if s.Plan.Of(d) != s.Plan.Language {
				continue
			}
			for _, n := range d.Names {
				if s.Plan.Of(n) != engine {
					continue
				}
				if !yield(n) {
					return
				}
			}
		}
	}
}

// constantsOfEngine are the constants of the engine the language names, and how
// many times: left out of the rows, each home having its own copy.
func constantsOfEngine(s *cut.Study) (int, int) {
	names := map[*cut.Decl]bool{}
	uses := 0
	for n := range namedOfEngine(s) {
		if !n.Constant {
			continue
		}
		names[n] = true
		uses++
	}

	return len(names), uses
}

func mostUsedFirst(names []taken) {
	slices.SortFunc(names, func(a, b taken) int {
		if a.Uses != b.Uses {
			return b.Uses - a.Uses
		}

		return strings.Compare(a.Name, b.Name)
	})
}

func contractTable(s *cut.Study) string {
	return contractText(s, contract())
}

// contractText is the table of what the language takes of the engine, the
// contract's names apart from those to move and the files the plan does not
// place, whose names neither row counts, then those to move by declaring file
// and the contract's names the package does not declare today.
func contractText(s *cut.Study, contract []string) string {
	agreed, rest := takenOfEngine(s, contract)

	b := table("Names of the engine the language uses", "Names", "Uses", "The most used first")
	row(b, "The contract of 0301", strconv.Itoa(len(agreed)), strconv.Itoa(sumUses(agreed)), some(namesOf(agreed)))
	row(b, "**To reach zero before the cut**", strconv.Itoa(len(rest)), strconv.Itoa(sumUses(rest)), some(namesOf(rest)))
	unplaced := bare(s.Plan.Homeless(s.Package))
	row(b, "Files homes.go does not place, left out of both rows", strconv.Itoa(len(unplaced)), "", some(unplaced))

	constants, times := constantsOfEngine(s)
	fmt.Fprintf(b, "\nConstants are left out, as in the crossings table: %d, named %d times.\n", constants, times)
	if len(rest) == 0 {
		b.WriteString("\nNothing is left to move.\n")
	} else {
		b.WriteString("\nTo move, by declaring file: " + byFile(rest) + ".\n")
	}
	if undeclared := notDeclared(s, contract); len(undeclared) > 0 {
		b.WriteString("\nOf the contract, declared nowhere in `ui/css` today: " + code(undeclared) + ".\n")
	}

	return b.String()
}

func sumUses(names []taken) int {
	total := 0
	for _, n := range names {
		total += n.Uses
	}

	return total
}

func namesOf(names []taken) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = n.Name
	}

	return out
}

// byFile are the names grouped under their declaring file, the file with the
// most uses first, each name with its uses.
func byFile(names []taken) string {
	files := map[string][]taken{}
	for _, n := range names {
		files[n.File] = append(files[n.File], n)
	}
	order := slices.SortedFunc(func(yield func(string) bool) {
		for file := range files {
			if !yield(file) {
				return
			}
		}
	}, func(a, b string) int {
		if u1, u2 := sumUses(files[a]), sumUses(files[b]); u1 != u2 {
			return u2 - u1
		}

		return strings.Compare(a, b)
	})

	groups := make([]string, len(order))
	for i, file := range order {
		each := make([]string, len(files[file]))
		for j, n := range files[file] {
			each[j] = fmt.Sprintf("`%s` (%d)", n.Name, n.Uses)
		}
		groups[i] = "`" + strings.TrimSuffix(file, ".go") + "`: " + strings.Join(each, ", ")
	}

	return strings.Join(groups, "; ")
}

// notDeclared are the names of the contract that no declaration of the
// package carries: listed ahead of their code, or left behind it.
func notDeclared(s *cut.Study, contract []string) []string {
	declared := map[string]bool{}
	for _, d := range s.Decls {
		declared[d.Name] = true
	}

	var missing []string
	for _, name := range contract {
		if !declared[name] {
			missing = append(missing, name)
		}
	}

	return missing
}
