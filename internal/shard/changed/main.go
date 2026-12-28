// Command changed prints, on one line, the packages with Chrome tests that a diff touches,
// among the folders its arguments name: what CI runs against Chrome on a pull request. It
// reads the diff's files on the standard input, one a line.
//
//	git diff --name-only origin/main... | go run ./internal/shard/changed ui css kit svg
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lantervale/ember/internal/shard"
)

func main() {
	diff, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "changed:", err)
		os.Exit(1)
	}

	files := strings.Split(strings.TrimSpace(string(diff)), "\n")
	packages := shard.Changed(os.DirFS("."), files, os.Args[1:])
	fmt.Fprintln(os.Stdout, strings.Join(packages, " "))
}
