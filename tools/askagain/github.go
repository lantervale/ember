package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// gitHub is the api over GitHub's REST API, with a token.
type gitHub struct {
	base  string
	repo  string
	token string
	poll  time.Duration
	http  *http.Client
}

func (g *gitHub) call(method, path string, out any) error {
	url := g.base + "/repos/" + g.repo + path
	req, err := http.NewRequestWithContext(context.Background(), method, url, bytes.NewReader(nil))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := g.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("%s %s: HTTP %d: %s", method, path, resp.StatusCode, bytes.TrimSpace(body))
	}
	if out == nil {
		return nil
	}

	return json.Unmarshal(body, out)
}

func (g *gitHub) Run(run int64) (Run, error) {
	var answer struct {
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
		Attempt    int    `json:"run_attempt"`
	}
	err := g.call(http.MethodGet, fmt.Sprintf("/actions/runs/%d", run), &answer)

	return Run{Status: answer.Status, Conclusion: answer.Conclusion, Attempt: answer.Attempt}, err
}

func (g *gitHub) Jobs(run int64, attempt int) ([]Job, error) {
	var answer struct {
		Jobs []struct {
			ID         int64  `json:"id"`
			Name       string `json:"name"`
			Conclusion string `json:"conclusion"`
			Steps      []any  `json:"steps"`
		} `json:"jobs"`
	}
	path := fmt.Sprintf("/actions/runs/%d/attempts/%d/jobs?per_page=100", run, attempt)
	if err := g.call(http.MethodGet, path, &answer); err != nil {
		return nil, err
	}

	jobs := make([]Job, 0, len(answer.Jobs))
	for _, j := range answer.Jobs {
		jobs = append(jobs, Job{ID: j.ID, Name: j.Name, Conclusion: j.Conclusion, Steps: len(j.Steps)})
	}

	return jobs, nil
}

func (g *gitHub) Annotations(job int64) ([]string, error) {
	var answer []struct {
		Message string `json:"message"`
	}
	if err := g.call(http.MethodGet, fmt.Sprintf("/check-runs/%d/annotations", job), &answer); err != nil {
		return nil, err
	}

	notes := make([]string, 0, len(answer))
	for _, a := range answer {
		notes = append(notes, a.Message)
	}

	return notes, nil
}

func (g *gitHub) Rerun(job int64) error {
	return g.call(http.MethodPost, fmt.Sprintf("/actions/jobs/%d/rerun", job), nil)
}

func (g *gitHub) Wait() {
	time.Sleep(g.poll)
}
