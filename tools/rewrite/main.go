// Rewrite makes the mechanical changes of "ember without CSS" (ember#867)
// in the Go code of a module, its pages' included: ember, the game or light, all the same way.
// Each change is a rule, run by its name; without one, it lists them.
//
//	go run ./tools/rewrite -rule text,elements [-w] [folder of a module]...
//
// It reports what it would change, and with -w changes it. What a rule
// names and cannot rewrite is listed, with the reason, and ends the run
// with 1. docs/design/rewrite-tool.md is its page.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/lantervale/ember/tools/rewrite/internal/move"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the command, given its arguments, and gives its exit code: 0 when
// all is done, 1 when something is left, 2 when nothing could be.
func run(args []string, out, complaints io.Writer) int {
	flags := flag.NewFlagSet("rewrite", flag.ContinueOnError)
	flags.SetOutput(complaints)
	names := flags.String("rule", "", "the rules to run, by name, apart by commas")
	write := flags.Bool("w", false, "write the files; without it, only report")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *names == "" {
		for _, r := range rules() {
			fmt.Fprintf(out, "%-10s %s\n", r.Name, r.About)
		}
		return 0
	}
	chosen, err := choose(*names)
	if err != nil {
		fmt.Fprintln(complaints, err)
		return 2
	}

	modules := flags.Args()
	if len(modules) == 0 {
		modules = []string{"."}
	}
	code := 0
	for _, dir := range modules {
		report, wrong := move.Run(dir, chosen, *write)
		if wrong != nil {
			fmt.Fprintf(complaints, "%s: %v\n", dir, wrong)
			return 2
		}
		tell(out, dir, report, *write)
		if slices.ContainsFunc(report.Left, func(l move.Left) bool { return !l.Expected }) {
			code = 1
		}
	}

	return code
}

// choose are the rules called names.
func choose(names string) ([]move.Rule, error) {
	var chosen []move.Rule
	for name := range strings.SplitSeq(names, ",") {
		at := slices.IndexFunc(rules(), func(r move.Rule) bool { return r.Name == name })
		if at < 0 {
			return nil, fmt.Errorf("no rule is called %q", name)
		}
		chosen = append(chosen, rules()[at])
	}

	return chosen, nil
}

// tell writes what became of the module in dir.
func tell(out io.Writer, dir string, report move.Report, written bool) {
	references := 0
	for _, c := range report.Changed {
		references += c.References
		fmt.Fprintf(out, "%s: %d\n", c.File, c.References)
	}
	expected := 0
	for _, l := range report.Left {
		kind := "left"
		if l.Expected {
			kind = "stays"
			expected++
		}
		fmt.Fprintf(out, "%s: %s\n", kind, l)
	}
	done := "to rewrite"
	if written {
		done = "rewritten"
	}
	fmt.Fprintf(
		out,
		"%s: %d references %s in %d files, %d left, %d stay in their own package\n",
		dir,
		references,
		done,
		len(report.Changed),
		len(report.Left)-expected,
		expected,
	)
}
