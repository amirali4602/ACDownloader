package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/jobs"
)

func TestJobsListAndShowCommandsEmitSanitizedJSON(t *testing.T) {
	dir := t.TempDir()
	store, err := jobs.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	job, err := jobs.New("https://example.com/recording?token=secret#fragment", "lecture", "", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	oldDir := jobsDirFlag
	jobsDirFlag = dir
	defer func() { jobsDirFlag = oldDir }()
	listOut := new(bytes.Buffer)
	jobsListCmd.SetOut(listOut)
	jobsListCmd.SetContext(context.Background())
	if err := jobsListCmd.RunE(jobsListCmd, nil); err != nil {
		t.Fatal(err)
	}
	var listed []jobs.Job
	if err := json.Unmarshal(listOut.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != job.ID {
		t.Fatalf("unexpected list: %#v", listed)
	}
	if bytes.Contains(listOut.Bytes(), []byte("secret")) || bytes.Contains(listOut.Bytes(), []byte("fragment")) {
		t.Fatalf("history leaked URL credentials: %s", listOut.String())
	}
	showOut := new(bytes.Buffer)
	jobsShowCmd.SetOut(showOut)
	jobsShowCmd.SetContext(context.Background())
	if err := jobsShowCmd.RunE(jobsShowCmd, []string{job.ID}); err != nil {
		t.Fatal(err)
	}
	var shown jobs.Job
	if err := json.Unmarshal(showOut.Bytes(), &shown); err != nil {
		t.Fatal(err)
	}
	if shown.ID != job.ID {
		t.Fatalf("shown job ID = %q", shown.ID)
	}
	jobsListCmd.SetOut(nil)
	jobsShowCmd.SetOut(nil)
}
