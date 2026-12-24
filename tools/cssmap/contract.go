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
		CustomsWorkerPlug RegistrarPlug StyleReaderPlug TryTurnerPlug ImageWriterPlug
		FontDeclarations FontReads RegisteredProperties Shares
		Answers ImageElement
		ElementRead ElementRead.Style ElementRead.Units ElementRead.Place ElementRead.LonghandOf
		ElementRead.SettledLate ElementRead.LineCount ElementRead.SnappedWidth BlankElement HeldValue
		StyledElement StyledElement.Styled StyledElement.Style StyledElement.Applying StyledElement.Inspected
		StyledElement.InspectedPseudo StyledElement.MovingStyle
		InspectedElement InspectedElement.Read InspectedElement.Declaration InspectedElement.InheritsFrom
		InspectedElement.OwnInitial InspectedElement.InTopLayer Found
		Transitions Transitions.Redefine TakesPart`)
}

// taken is a name of the engine that the language uses, and how many times.
type taken struct {
	Name, File string
	Uses       int
}

// takenOfEngine are the names of the engine that the language's declarations
// name, constants and the unplaced left out as in Edges, told apart into
// those of the contract and the rest, each list the most used first. A method of
// an interface counts with it.
func takenOfEngine(s *cut.Study, contract []string) ([]taken, []taken) {
	var agreed, rest []taken
	uses := map[*cut.Decl]int{}
	for n := range namedOfEngine(s) {
		if n.Constant {
			continue
		}
		uses[n]++
	}

	counted := map[cut.Taken]int{}
	for n, times := range uses {
		counted[cut.Taken{Name: n.Name, File: n.File}] += times
	}
	for _, d := range s.Decls {
		if s.Plan.Of(d) != s.Plan.Language {
			continue
		}
		for _, n := range d.Taken {
			counted[n]++
		}
	}

	for n, times := range counted {
		one := taken{Name: n.Name, File: n.File, Uses: times}
		if agreedOn(n.Name, contract) {
			agreed = append(agreed, one)
		} else {
			rest = append(rest, one)
		}
	}
	mostUsedFirst(agreed)
	mostUsedFirst(rest)

	return agreed, rest
}

// agreedOn is whether contract lists name, or the interface name is a method of.
func agreedOn(name string, contract []string) bool {
	if slices.Contains(contract, name) {
		return true
	}
	on, _, isMethod := strings.Cut(name, ".")

	return isMethod && slices.Contains(contractInterfaces(), on)
}

// contractInterfaces are the interfaces of the contract, whose methods the record
// does not list.
func contractInterfaces() []string {
	return []string{"Answers", "ImageElement", "RegisteredProperties"}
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
// place, whose names neither row counts, then those to move by declaring file.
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
