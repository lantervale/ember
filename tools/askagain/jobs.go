// askagain asks GitHub once more for the jobs of a CI run it never started:
// a job it gave no machine ends cancelled with zero steps, "not acquired by
// Runner", about fifteen minutes after it was queued (ember#1347). Each is
// rerun alone, by its id in the run's latest attempt, and its second run
// read; a job refused twice is left to a person. A job that ran and failed
// is never touched: a second run would hide a failure that varies. The
// report, Markdown for the job summary, counts them.
package main

import (
	"sort"
	"strings"
)

// notAcquiredNote is in the annotation GitHub leaves on a job it never
// found a machine for.
const notAcquiredNote = "was not acquired by Runner"

// Run is a CI run's state.
type Run struct {
	Status     string
	Conclusion string
	Attempt    int
}

// Job is one job of a run's attempt.
type Job struct {
	ID         int64
	Name       string
	Conclusion string
	Steps      int
}

// neverStarted is the jobs GitHub gave no machine, in their names' order:
// cancelled, without a step, with the note. A job cancelled by a newer run
// or while it ran has steps or another note.
func neverStarted(jobs []Job, notes func(int64) []string) []Job {
	var never []Job
	for _, j := range jobs {
		if j.Conclusion != "cancelled" || j.Steps != 0 {
			continue
		}
		if !hasNote(notes(j.ID), notAcquiredNote) {
			continue
		}
		never = append(never, j)
	}
	sort.Slice(never, func(i, k int) bool {
		return never[i].Name < never[k].Name
	})

	return never
}

func hasNote(notes []string, text string) bool {
	for _, n := range notes {
		if strings.Contains(n, text) {
			return true
		}
	}

	return false
}

// failed names the jobs that ran and failed, which are left alone.
func failed(jobs []Job) []string {
	var names []string
	for _, j := range jobs {
		if j.Conclusion == "failure" {
			names = append(names, j.Name)
		}
	}

	return names
}

// byName is the job of that name among jobs, or false.
func byName(jobs []Job, name string) (Job, bool) {
	for _, j := range jobs {
		if j.Name == name {
			return j, true
		}
	}

	return Job{}, false
}
