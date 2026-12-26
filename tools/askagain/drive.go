package main

import (
	"fmt"
	"strings"
)

// api is what the tool asks GitHub.
type api interface {
	Run(run int64) (Run, error)
	Jobs(run int64, attempt int) ([]Job, error)
	Annotations(job int64) ([]string, error)
	Rerun(job int64) error
	// Wait pauses between two readings of a run.
	Wait()
}

const (
	ranAgain      = "ran on the second ask"
	ranAndFailed  = "ran on the second ask and failed: a person reads it"
	refusedAgain  = "refused again: a person runs it until it has run"
	vanished      = "not in the latest attempt: a person looks"
	notAsked      = "not asked"
	unread        = "the run could not be read: a person looks"
	completedRun  = "completed"
	firstAttempt  = 1
	reportHeading = "## Jobs GitHub never started\n\n"
)

// outcome is what a job's second ask gave.
type outcome struct {
	Name string
	What string
}

// drive asks once more for every never-started job of run's first attempt,
// one at a time, and gives the report and the names of the jobs a person
// must see to. Without ask, the jobs are only named.
func drive(a api, run int64, ask bool) (string, []string) {
	state, err := a.Run(run)
	if err != nil {
		return reportHeading + fmt.Sprintf("Run %d could not be read: %v\n", run, err), []string{unread}
	}
	if state.Attempt != firstAttempt {
		return reportHeading + fmt.Sprintf(
			"Run %d is at attempt %d: a later attempt is whoever started it's, nothing asked.\n", run, state.Attempt,
		), nil
	}

	jobs, err := a.Jobs(run, firstAttempt)
	if err != nil {
		return reportHeading + fmt.Sprintf("Run %d's jobs could not be read: %v\n", run, err), []string{unread}
	}
	var unreadNotes []string
	notes := func(id int64) []string {
		found, noteErr := a.Annotations(id)
		if noteErr != nil {
			unreadNotes = append(unreadNotes, fmt.Sprintf("job %d's annotations could not be read: %v", id, noteErr))
		}

		return found
	}
	never := neverStarted(jobs, notes)
	if len(unreadNotes) > 0 {
		return reportHeading + strings.Join(unreadNotes, "\n") + "\n", []string{unread}
	}

	var outcomes []outcome
	var left []string
	for _, j := range never {
		what := notAsked
		if ask {
			what = askAgain(a, run, j.Name)
		}
		outcomes = append(outcomes, outcome{Name: j.Name, What: what})
		if what != ranAgain && what != notAsked {
			left = append(left, j.Name)
		}
	}

	return render(run, never, failed(jobs), outcomes), left
}

// askAgain reruns the job named, by its id in the latest attempt, waits for
// the run to complete again and says what the job did.
func askAgain(a api, run int64, name string) string {
	before, err := a.Run(run)
	if err != nil {
		return "the run could not be read: " + err.Error()
	}
	latest, err := a.Jobs(run, before.Attempt)
	if err != nil {
		return "the latest attempt could not be read: " + err.Error()
	}
	job, ok := byName(latest, name)
	if !ok {
		return vanished
	}
	if err = a.Rerun(job.ID); err != nil {
		return "the rerun was refused: " + err.Error()
	}

	after := awaitNextAttempt(a, run, before.Attempt)
	again, err := a.Jobs(run, after.Attempt)
	if err != nil {
		return "the new attempt could not be read: " + err.Error()
	}
	job, ok = byName(again, name)
	if !ok {
		return vanished
	}

	return outcomeOf(job)
}

// awaitNextAttempt waits until run has completed an attempt after the one
// given: GitHub reads the old attempt as completed for a moment after a
// rerun, so the first reading comes after a wait.
func awaitNextAttempt(a api, run int64, previous int) Run {
	for {
		a.Wait()
		state, err := a.Run(run)
		if err != nil {
			continue
		}
		if state.Attempt > previous && state.Status == completedRun {
			return state
		}
	}
}

func outcomeOf(j Job) string {
	switch {
	case j.Steps == 0:
		return refusedAgain
	case j.Conclusion == "success":
		return ranAgain
	default:
		return ranAndFailed
	}
}

// render is the report: the counts, a table of the second asks, the failed
// jobs left alone.
func render(run int64, never []Job, failedNames []string, outcomes []outcome) string {
	var b strings.Builder
	b.WriteString(reportHeading)
	count := plural(len(never), "job never started", "jobs never started")
	fmt.Fprintf(&b, "Run %d: %s, asked for once more, one at a time.\n\n", run, count)
	if len(outcomes) > 0 {
		b.WriteString("| Job | Second ask |\n|---|---|\n")
		for _, o := range outcomes {
			fmt.Fprintf(&b, "| %s | %s |\n", o.Name, o.What)
		}
		b.WriteString("\n")
	}
	if len(failedNames) > 0 {
		fmt.Fprintf(&b, "Left alone, their tests ran and failed: %s.\n", strings.Join(failedNames, ", "))
	}

	return b.String()
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}

	return fmt.Sprintf("%d %s", n, many)
}
