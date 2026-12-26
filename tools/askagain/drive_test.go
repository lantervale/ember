package main

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeRun is a CI run as GitHub would answer about it: its jobs per attempt,
// and what each rerun of a job does to the next attempt.
type fakeRun struct {
	attempts [][]Job
	notes    map[int64][]string
	// onRerun gives the next attempt's version of a job rerun, by name.
	onRerun map[string]Job
	reruns  []int64
	polls   int
}

func (f *fakeRun) Run(int64) (Run, error) {
	return Run{Status: "completed", Conclusion: "failure", Attempt: len(f.attempts)}, nil
}

func (f *fakeRun) Jobs(_ int64, attempt int) ([]Job, error) {
	return f.attempts[attempt-1], nil
}

func (f *fakeRun) Annotations(id int64) ([]string, error) {
	return f.notes[id], nil
}

func (f *fakeRun) Rerun(id int64) error {
	f.reruns = append(f.reruns, id)
	last := f.attempts[len(f.attempts)-1]
	next := make([]Job, 0, len(last))
	for _, j := range last {
		was := j.ID
		if was == id {
			j = f.onRerun[j.Name]
		}
		j.ID = was + 100
		next = append(next, j)
	}
	f.attempts = append(f.attempts, next)

	return nil
}

func (f *fakeRun) Wait() {
	f.polls++
}

func TestANeverStartedJobIsAskedForOnceAndItsSecondRunRead(t *testing.T) {
	run := &fakeRun{
		attempts: [][]Job{{
			{ID: 1, Name: "chrome macos-latest 4/5", Conclusion: "cancelled", Steps: 0},
			{ID: 2, Name: "chrome macos-latest 3/5", Conclusion: "success", Steps: 14},
		}},
		notes: map[int64][]string{1: {notAcquired}},
		onRerun: map[string]Job{
			"chrome macos-latest 4/5": {Name: "chrome macos-latest 4/5", Conclusion: "success", Steps: 14},
		},
	}

	report, left := drive(run, 42, true)

	assert.Equal(t, []int64{1}, run.reruns)
	assert.Empty(t, left)
	assert.Contains(t, report, "1 job never started")
	assert.Contains(t, report, "| chrome macos-latest 4/5 | ran on the second ask |")
	assert.Positive(t, run.polls)
}

func TestAJobRefusedTwiceIsLeftToAPersonAndTheNextOneStillAsked(t *testing.T) {
	run := &fakeRun{
		attempts: [][]Job{{
			{ID: 1, Name: "chrome macos-latest 1/5", Conclusion: "cancelled", Steps: 0},
			{ID: 2, Name: "chrome macos-latest 4/5", Conclusion: "cancelled", Steps: 0},
			{ID: 3, Name: "chrome ubuntu-latest 4/5", Conclusion: "failure", Steps: 14},
		}},
		notes: map[int64][]string{1: {notAcquired}, 2: {notAcquired}},
		onRerun: map[string]Job{
			"chrome macos-latest 1/5": {Name: "chrome macos-latest 1/5", Conclusion: "cancelled", Steps: 0},
			"chrome macos-latest 4/5": {Name: "chrome macos-latest 4/5", Conclusion: "success", Steps: 14},
		},
	}

	report, left := drive(run, 42, true)

	assert.Equal(t, []int64{1, 102}, run.reruns)
	assert.Equal(t, []string{"chrome macos-latest 1/5"}, left)
	assert.Contains(t, report, "2 jobs never started")
	assert.Contains(t, report, "| chrome macos-latest 1/5 | refused again: a person runs it until it has run |")
	assert.Contains(t, report, "| chrome macos-latest 4/5 | ran on the second ask |")
	assert.Contains(t, report, "chrome ubuntu-latest 4/5")
	assert.NotContains(t, report, "| chrome ubuntu-latest 4/5 | ran")
}

func TestTheSecondAskUsesTheJobsIdInTheLatestAttempt(t *testing.T) {
	run := &fakeRun{
		attempts: [][]Job{{
			{ID: 1, Name: "chrome macos-latest 1/5", Conclusion: "cancelled", Steps: 0},
			{ID: 2, Name: "chrome macos-latest 4/5", Conclusion: "cancelled", Steps: 0},
		}},
		notes: map[int64][]string{1: {notAcquired}, 2: {notAcquired}},
		onRerun: map[string]Job{
			"chrome macos-latest 1/5": {Name: "chrome macos-latest 1/5", Conclusion: "success", Steps: 14},
			"chrome macos-latest 4/5": {Name: "chrome macos-latest 4/5", Conclusion: "success", Steps: 14},
		},
	}

	report, left := drive(run, 42, true)

	// GitHub copies the jobs it did not rerun into the new attempt under new
	// ids: the second ask names the job by its id there, not in the first.
	assert.Equal(t, []int64{1, 102}, run.reruns)
	assert.Empty(t, left)
	assert.Contains(t, report, "2 jobs never started")
}

func TestARunWithoutANeverStartedJobAsksForNothing(t *testing.T) {
	run := &fakeRun{
		attempts: [][]Job{{
			{ID: 3, Name: "chrome ubuntu-latest 4/5", Conclusion: "failure", Steps: 14},
			{ID: 2, Name: "chrome macos-latest 3/5", Conclusion: "success", Steps: 14},
		}},
	}

	report, left := drive(run, 42, true)

	assert.Empty(t, run.reruns)
	assert.Empty(t, left)
	assert.Contains(t, report, "0 jobs never started")
}

func TestALaterAttemptIsLeftToWhoeverStartedIt(t *testing.T) {
	run := &fakeRun{attempts: [][]Job{
		{{ID: 1, Name: "chrome macos-latest 4/5", Conclusion: "cancelled", Steps: 0}},
		{{Name: "chrome macos-latest 4/5", Conclusion: "cancelled", Steps: 0}},
	}, notes: map[int64][]string{1: {notAcquired}, 11: {notAcquired}}}

	report, left := drive(run, 42, true)

	assert.Empty(t, run.reruns)
	assert.Empty(t, left)
	assert.Contains(t, report, "attempt 2")
}

type brokenRun struct{ fakeRun }

func (brokenRun) Run(int64) (Run, error) {
	return Run{}, errors.New("HTTP 502")
}

func TestAnAPIErrorIsReported(t *testing.T) {
	report, left := drive(&brokenRun{}, 42, true)

	require.Equal(t, []string{unread}, left)
	assert.Contains(t, report, "HTTP 502")
}

type noNotes struct{ fakeRun }

func (noNotes) Annotations(int64) ([]string, error) {
	return nil, errors.New("HTTP 403: Resource not accessible by integration")
}

func TestUnreadableAnnotationsAreNamedNotTakenForNoNote(t *testing.T) {
	run := &noNotes{fakeRun{attempts: [][]Job{{
		{ID: 1, Name: "chrome macos-latest 4/5", Conclusion: "cancelled", Steps: 0},
	}}}}

	report, left := drive(run, 42, true)

	assert.Empty(t, run.reruns)
	assert.Equal(t, []string{unread}, left)
	assert.Contains(t, report, "job 1's annotations could not be read: HTTP 403")
}

func TestWithoutAskingTheNeverStartedJobsAreOnlyNamed(t *testing.T) {
	run := &fakeRun{
		attempts: [][]Job{{
			{ID: 1, Name: "chrome macos-latest 4/5", Conclusion: "cancelled", Steps: 0},
			{ID: 3, Name: "chrome ubuntu-latest 4/5", Conclusion: "failure", Steps: 14},
		}},
		notes: map[int64][]string{1: {notAcquired}},
	}

	report, left := drive(run, 42, false)

	assert.Empty(t, run.reruns)
	assert.Empty(t, left)
	assert.Contains(t, report, "| chrome macos-latest 4/5 | not asked |")
	assert.Contains(t, report, "chrome ubuntu-latest 4/5")
}
