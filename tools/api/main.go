// Command api writes api.txt, the list of ember's public names, from the Go files under
// the folder it runs in (ember's root). A change that adds, renames or removes a public
// name runs it, and the list changes in the same pull request (TestThePublicAPIIsWritten).
package main

import (
	"fmt"
	"os"

	"github.com/lantervale/ember/internal/apilist"
)

const listFile = "api.txt"

func main() {
	lines, err := apilist.Lines(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}

	err = os.WriteFile(listFile, []byte(apilist.Text(lines)), 0o600)
	if err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stdout, "api: %d names written to %s\n", len(lines), listFile)
}
