package app

import (
	"context"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/jobs"
)

func TestJobHistoryServiceListsNewestFirstAndGetsJob(t *testing.T) {
	store, err := jobs.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	older, err := jobs.New("https://example.com/older", "older", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	newer, err := jobs.New("https://example.com/newer", "newer", "", "", now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	for _, job := range []jobs.Job{older, newer} {
		if err := store.Save(context.Background(), job); err != nil {
			t.Fatal(err)
		}
	}
	service, err := NewJobHistoryService(store)
	if err != nil {
		t.Fatal(err)
	}
	got, err := service.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != newer.ID || got[1].ID != older.ID {
		t.Fatalf("unexpected order: %#v", got)
	}
	found, err := service.Get(context.Background(), older.ID)
	if err != nil || found.ID != older.ID {
		t.Fatalf("Get = %#v, %v", found, err)
	}
}
