package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	run := flag.Int64("run", 0, "the CI run's id")
	repo := flag.String("repo", os.Getenv("GITHUB_REPOSITORY"), "owner/name")
	base := flag.String("api", apiBase(), "GitHub's API")
	poll := flag.Duration("poll", time.Minute, "how long between two readings of the run")
	ask := flag.Bool("ask", true, "rerun the never-started jobs; false only names them")
	flag.Parse()
	if *run == 0 || *repo == "" || os.Getenv("GITHUB_TOKEN") == "" {
		fmt.Fprintln(os.Stderr, "askagain -run <id> [-repo owner/name], with GITHUB_TOKEN set")
		os.Exit(2)
	}

	g := &gitHub{
		base:  *base,
		repo:  *repo,
		token: os.Getenv("GITHUB_TOKEN"),
		poll:  *poll,
		http:  &http.Client{Timeout: time.Minute},
	}
	report, left := drive(g, *run, *ask)

	if _, err := os.Stdout.WriteString(report); err != nil {
		os.Exit(2)
	}
	if len(left) > 0 {
		os.Exit(1)
	}
}

func apiBase() string {
	if base := os.Getenv("GITHUB_API_URL"); base != "" {
		return base
	}

	return "https://api.github.com"
}
