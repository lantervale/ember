package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const notAcquired = "The job was not acquired by Runner of type hosted even after multiple attempts"

func notes(byJob map[int64][]string) func(int64) []string {
	return func(id int64) []string {
		return byJob[id]
	}
}

func TestOnlyACancelledJobWithoutAStepThatGitHubNeverAcquiredIsNeverStarted(t *testing.T) {
	jobs := []Job{
		{ID: 1, Name: "chrome macos-latest 4/5", Conclusion: "cancelled", Steps: 0},
		{ID: 2, Name: "chrome macos-latest 3/5", Conclusion: "success", Steps: 14},
		{ID: 3, Name: "chrome ubuntu-latest 4/5", Conclusion: "failure", Steps: 14},
		{ID: 4, Name: "chrome windows-latest 1/5", Conclusion: "cancelled", Steps: 9},
		{ID: 5, Name: "chrome macos-latest 1/5", Conclusion: "cancelled", Steps: 0},
	}
	annotations := notes(map[int64][]string{
		1: {
			notAcquired,
			"Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times.",
		},
		4: {"The operation was canceled."},
		5: {"The run was canceled by a newer run."},
	})

	never := neverStarted(jobs, annotations)

	assert.Equal(t, []Job{jobs[0]}, never)
}

func TestAJobWhoseTestsFailedIsNamedAndLeftAlone(t *testing.T) {
	jobs := []Job{
		{ID: 3, Name: "chrome ubuntu-latest 4/5", Conclusion: "failure", Steps: 14},
		{ID: 6, Name: "web (Chrome, WebGPU)", Conclusion: "failure", Steps: 12},
		{ID: 2, Name: "chrome macos-latest 3/5", Conclusion: "success", Steps: 14},
	}

	assert.Equal(t, []string{"chrome ubuntu-latest 4/5", "web (Chrome, WebGPU)"}, failed(jobs))
}

func TestNeverStartedJobsComeInTheirNamesOrder(t *testing.T) {
	jobs := []Job{
		{ID: 9, Name: "chrome macos-latest 4/5", Conclusion: "cancelled", Steps: 0},
		{ID: 8, Name: "chrome macos-latest 1/5", Conclusion: "cancelled", Steps: 0},
	}
	annotations := notes(map[int64][]string{8: {notAcquired}, 9: {notAcquired}})

	never := neverStarted(jobs, annotations)

	assert.Equal(t, []string{"chrome macos-latest 1/5", "chrome macos-latest 4/5"}, []string{never[0].Name, never[1].Name})
}
