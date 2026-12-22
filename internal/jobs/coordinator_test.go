package jobs

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/downloader"
)

type fakeExecutor struct {
	mu              sync.Mutex
	acquireCalls    map[string]int
	processCalls    map[string]int
	processFailOnce bool
	failAcquireName string
	blockAcquire    chan struct{}
}

func (f *fakeExecutor) Acquire(ctx context.Context, job Job) error {
	f.mu.Lock()
	if f.acquireCalls == nil {
		f.acquireCalls = make(map[string]int)
	}
	f.acquireCalls[job.ID]++
	f.mu.Unlock()
	if f.blockAcquire != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-f.blockAcquire:
		}
	}
	if job.Name == f.failAcquireName {
		return errors.New("permanent acquisition error")
	}
	return nil
}

func (f *fakeExecutor) Process(_ context.Context, job Job) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.processCalls == nil {
		f.processCalls = make(map[string]int)
	}
	f.processCalls[job.ID]++
	if f.processFailOnce && f.processCalls[job.ID] == 1 {
		return downloader.ErrTransient
	}
	return nil
}

func (f *fakeExecutor) acquired(id string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.acquireCalls[id]
}

func testCoordinator(t *testing.T, executor Executor, workers, queue int) (*Coordinator, *Store) {
	t.Helper()
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	policy := RetryPolicy{
		MaxAttempts: 2,
		BaseDelay:   time.Millisecond,
		MaxDelay:    5 * time.Millisecond,
		Random:      func() float64 { return 0.5 },
	}
	coordinator, err := NewCoordinator(store, executor, CoordinatorConfig{
		Workers:          workers,
		QueueSize:        queue,
		AcquisitionRetry: policy,
		ProcessingRetry:  policy,
		Sleep:            func(ctx context.Context, _ time.Duration) error { return ctx.Err() },
	})
	if err != nil {
		t.Fatal(err)
	}
	coordinator.Start()
	t.Cleanup(coordinator.Stop)
	return coordinator, store
}

func TestCoordinatorRetriesProcessingWithoutRepeatingAcquisition(t *testing.T) {
	executor := &fakeExecutor{processFailOnce: true}
	coordinator, store := testCoordinator(t, executor, 1, 2)
	job := newTestJob(t)
	result := <-coordinator.Submit(context.Background(), job)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	if !result.Job.Complete() {
		t.Fatalf("job not complete: %+v", result.Job)
	}
	if executor.acquired(job.ID) != 1 || executor.processCalls[job.ID] != 2 {
		t.Fatalf(
			"calls: acquisition=%d processing=%d",
			executor.acquired(job.ID),
			executor.processCalls[job.ID],
		)
	}
	stored, err := store.Load(context.Background(), job.ID)
	if err != nil || !stored.Complete() {
		t.Fatalf("stored job incomplete: %+v, %v", stored, err)
	}
}

func TestCoordinatorContinuesAfterPermanentFailure(t *testing.T) {
	executor := &fakeExecutor{failAcquireName: "bad"}
	coordinator, _ := testCoordinator(t, executor, 2, 2)
	bad := newTestJob(t)
	bad.Name = "bad"
	good := newTestJob(t)
	good.Name = "good"
	badResult := coordinator.Submit(context.Background(), bad)
	goodResult := coordinator.Submit(context.Background(), good)
	if result := <-badResult; result.Err == nil {
		t.Fatal("permanent failure unexpectedly succeeded")
	}
	if result := <-goodResult; result.Err != nil || !result.Job.Complete() {
		t.Fatalf("good job failed: %+v", result)
	}
}

func TestCoordinatorResumeSkipsCompletedAcquisition(t *testing.T) {
	executor := &fakeExecutor{}
	coordinator, store := testCoordinator(t, executor, 1, 2)
	job := newTestJob(t)
	now := time.Now().UTC()
	if err := job.Transition(StageAcquisition, StatusRunning, "", now); err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(StageAcquisition, StatusSucceeded, "", now); err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(StageProcessing, StatusRunning, "", now); err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(StageProcessing, StatusFailed, "interrupted", now); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	result := <-coordinator.Resume(context.Background(), job.ID)
	if result.Err != nil || !result.Job.Complete() {
		t.Fatalf("resume failed: %+v", result)
	}
	if executor.acquired(job.ID) != 0 || executor.processCalls[job.ID] != 1 {
		t.Fatalf(
			"resume repeated acquisition or skipped processing: acquire=%d process=%d",
			executor.acquired(job.ID),
			executor.processCalls[job.ID],
		)
	}
}

func TestCoordinatorCancelActiveJob(t *testing.T) {
	executor := &fakeExecutor{blockAcquire: make(chan struct{})}
	coordinator, _ := testCoordinator(t, executor, 1, 1)
	job := newTestJob(t)
	result := coordinator.Submit(context.Background(), job)
	deadline := time.Now().Add(time.Second)
	for executor.acquired(job.ID) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !coordinator.Cancel(job.ID) {
		t.Fatal("active job was not cancellable")
	}
	got := <-result
	if !errors.Is(got.Err, context.Canceled) {
		t.Fatalf("result error = %v", got.Err)
	}
	if got.Job.Acquisition.Status != StatusCancelled {
		t.Fatalf("stage not marked cancelled: %+v", got.Job.Acquisition)
	}
}

func TestCoordinatorCancelsQueuedJob(t *testing.T) {
	executor := &fakeExecutor{blockAcquire: make(chan struct{})}
	coordinator, _ := testCoordinator(t, executor, 1, 2)
	first := newTestJob(t)
	firstResult := coordinator.Submit(context.Background(), first)
	deadline := time.Now().Add(time.Second)
	for executor.acquired(first.ID) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	queued := newTestJob(t)
	queuedResult := coordinator.Submit(context.Background(), queued)
	if !coordinator.Cancel(queued.ID) {
		t.Fatal("queued job was not cancellable")
	}
	coordinator.Cancel(first.ID)
	close(executor.blockAcquire)
	<-firstResult
	result := <-queuedResult
	if !errors.Is(result.Err, context.Canceled) || result.Job.Acquisition.Status != StatusCancelled {
		t.Fatalf("queued cancellation was not persisted: %+v", result)
	}
}

func TestCoordinatorRejectsDuplicateAndQueueOverflow(t *testing.T) {
	executor := &fakeExecutor{blockAcquire: make(chan struct{})}
	coordinator, _ := testCoordinator(t, executor, 1, 1)
	first := newTestJob(t)
	firstResult := coordinator.Submit(context.Background(), first)
	deadline := time.Now().Add(time.Second)
	for executor.acquired(first.ID) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if duplicate := <-coordinator.Submit(context.Background(), first); !errors.Is(duplicate.Err, ErrJobAlreadyActive) {
		t.Fatalf("duplicate error = %v", duplicate.Err)
	}
	second := newTestJob(t)
	secondResult := coordinator.Submit(context.Background(), second)
	third := newTestJob(t)
	if overflow := <-coordinator.Submit(context.Background(), third); !errors.Is(overflow.Err, ErrQueueFull) {
		t.Fatalf("queue overflow error = %v", overflow.Err)
	}
	coordinator.Cancel(first.ID)
	close(executor.blockAcquire)
	<-firstResult
	<-secondResult
}

func TestCoordinatorStopDrainsAcceptedJobs(t *testing.T) {
	executor := &fakeExecutor{}
	coordinator, _ := testCoordinator(t, executor, 2, 4)
	results := make([]<-chan Result, 3)
	for i := range results {
		results[i] = coordinator.Submit(context.Background(), newTestJob(t))
	}
	coordinator.Stop()
	for _, result := range results {
		got := <-result
		if got.Err != nil || !got.Job.Complete() {
			t.Fatalf("accepted job was not drained during shutdown: %+v", got)
		}
	}
}

func TestCoordinatorResumeInterruptedAcquisition(t *testing.T) {
	executor := &fakeExecutor{}
	coordinator, store := testCoordinator(t, executor, 1, 2)
	job := newTestJob(t)
	if err := job.Transition(StageAcquisition, StatusRunning, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	result := <-coordinator.Resume(context.Background(), job.ID)
	if result.Err != nil || !result.Job.Complete() {
		t.Fatalf("interrupted acquisition did not resume: %+v", result)
	}
	if executor.acquired(job.ID) != 1 {
		t.Fatalf("acquisition attempts = %d, want 1", executor.acquired(job.ID))
	}
}
