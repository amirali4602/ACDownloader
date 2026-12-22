package jobs

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/amirali4602/ACDownloader/internal/downloader"
)

var (
	ErrCoordinatorStopped = errors.New("job coordinator is stopped")
	ErrQueueFull          = errors.New("job queue is full")
	ErrJobAlreadyActive   = errors.New("job is already active")
)

type Executor interface {
	Acquire(context.Context, Job) error
	Process(context.Context, Job) error
}

type Result struct {
	Job Job
	Err error
}

type CoordinatorConfig struct {
	Workers          int
	QueueSize        int
	AcquisitionRetry RetryPolicy
	ProcessingRetry  RetryPolicy
	Now              func() time.Time
	Sleep            func(context.Context, time.Duration) error
}

type queuedJob struct {
	ctx    context.Context
	job    Job
	result chan Result
}

type Coordinator struct {
	store    *Store
	executor Executor
	config   CoordinatorConfig
	queue    chan queuedJob
	mu       sync.Mutex
	started  bool
	stopped  bool
	workers  sync.WaitGroup
	stopDone chan struct{}
	active   map[string]context.CancelFunc
}

func NewCoordinator(store *Store, executor Executor, config CoordinatorConfig) (*Coordinator, error) {
	if store == nil || executor == nil {
		return nil, fmt.Errorf("%w: store and executor are required", ErrInvalidJob)
	}
	if config.Workers <= 0 {
		config.Workers = 2
	}
	if config.QueueSize <= 0 {
		config.QueueSize = 32
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	if config.Sleep == nil {
		config.Sleep = sleepContext
	}
	if config.AcquisitionRetry.MaxAttempts == 0 {
		config.AcquisitionRetry = DefaultRetryPolicy()
	}
	if config.ProcessingRetry.MaxAttempts == 0 {
		config.ProcessingRetry = DefaultRetryPolicy()
	}
	return &Coordinator{
		store:    store,
		executor: executor,
		config:   config,
		queue:    make(chan queuedJob, config.QueueSize),
		stopDone: make(chan struct{}),
		active:   make(map[string]context.CancelFunc),
	}, nil
}

func (c *Coordinator) Start() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.started || c.stopped {
		return
	}
	c.started = true
	for range c.config.Workers {
		c.workers.Add(1)
		go c.worker()
	}
}

func (c *Coordinator) Submit(ctx context.Context, job Job) <-chan Result {
	result := make(chan Result, 1)
	if ctx == nil {
		ctx = context.Background()
	}
	if err := job.Validate(); err != nil {
		result <- Result{Job: job, Err: err}
		close(result)
		return result
	}
	jobCtx, cancel := context.WithCancel(ctx)
	c.mu.Lock()
	if !c.started || c.stopped {
		c.mu.Unlock()
		cancel()
		result <- Result{Job: job, Err: ErrCoordinatorStopped}
		close(result)
		return result
	}
	if _, exists := c.active[job.ID]; exists {
		c.mu.Unlock()
		cancel()
		result <- Result{Job: job, Err: ErrJobAlreadyActive}
		close(result)
		return result
	}
	c.active[job.ID] = cancel
	select {
	case c.queue <- queuedJob{ctx: jobCtx, job: job, result: result}:
		c.mu.Unlock()
	default:
		delete(c.active, job.ID)
		c.mu.Unlock()
		cancel()
		result <- Result{Job: job, Err: ErrQueueFull}
		close(result)
	}
	return result
}

// Resume reloads a persisted job and continues only the unfinished stage. A
// stage left running by a previous process is marked interrupted and retried.
func (c *Coordinator) Resume(ctx context.Context, id string) <-chan Result {
	if ctx == nil {
		ctx = context.Background()
	}
	c.mu.Lock()
	_, active := c.active[id]
	c.mu.Unlock()
	if active {
		result := make(chan Result, 1)
		result <- Result{Err: ErrJobAlreadyActive}
		close(result)
		return result
	}
	job, err := c.store.Load(ctx, id)
	if err != nil {
		result := make(chan Result, 1)
		result <- Result{Err: err}
		close(result)
		return result
	}
	now := c.config.Now()
	for _, stage := range []Stage{StageAcquisition, StageProcessing} {
		state := job.stage(stage)
		if state.Status == StatusRunning {
			if err := job.Transition(stage, StatusFailed, "interrupted", now); err != nil {
				result := make(chan Result, 1)
				result <- Result{Job: job, Err: err}
				close(result)
				return result
			}
		}
	}
	if err := c.store.Save(ctx, job); err != nil {
		result := make(chan Result, 1)
		result <- Result{Job: job, Err: err}
		close(result)
		return result
	}
	return c.Submit(ctx, job)
}

func (c *Coordinator) Cancel(id string) bool {
	c.mu.Lock()
	cancel, ok := c.active[id]
	c.mu.Unlock()
	if ok {
		cancel()
	}
	return ok
}

func (c *Coordinator) Stop() {
	c.mu.Lock()
	if c.stopped {
		done := c.stopDone
		c.mu.Unlock()
		<-done
		return
	}
	c.stopped = true
	close(c.queue)
	c.mu.Unlock()
	c.workers.Wait()
	close(c.stopDone)
}

func (c *Coordinator) worker() {
	defer c.workers.Done()
	for item := range c.queue {
		job, err := c.run(item.ctx, item.job)
		item.result <- Result{Job: job, Err: err}
		close(item.result)
		c.mu.Lock()
		if cancel, ok := c.active[item.job.ID]; ok {
			cancel()
			delete(c.active, item.job.ID)
		}
		c.mu.Unlock()
	}
}

func (c *Coordinator) run(ctx context.Context, job Job) (Job, error) {
	if ctx.Err() != nil {
		stage := StageAcquisition
		if job.Acquisition.Status == StatusSucceeded {
			stage = StageProcessing
		}
		return c.cancelStage(job, stage, ctx.Err())
	}
	if err := c.store.Save(ctx, job); err != nil {
		return job, err
	}
	if job.Acquisition.Status != StatusSucceeded {
		updated, err := c.runStage(ctx, job, StageAcquisition)
		job = updated
		if err != nil {
			return job, err
		}
	}
	if job.Processing.Status != StatusSucceeded {
		updated, err := c.runStage(ctx, job, StageProcessing)
		job = updated
		if err != nil {
			return job, err
		}
	}
	return job, nil
}

func (c *Coordinator) runStage(ctx context.Context, job Job, stage Stage) (Job, error) {
	policy := c.config.AcquisitionRetry
	execute := c.executor.Acquire
	if stage == StageProcessing {
		policy = c.config.ProcessingRetry
		execute = c.executor.Process
	}
	for {
		if ctx.Err() != nil {
			return c.cancelStage(job, stage, ctx.Err())
		}
		state := job.stage(stage)
		if state.Status == StatusFailed || state.Status == StatusCancelled {
			if err := job.Transition(stage, StatusPending, "", c.config.Now()); err != nil {
				return job, err
			}
		}
		if err := job.Transition(stage, StatusRunning, "", c.config.Now()); err != nil {
			return job, err
		}
		if saveErr := c.store.Save(ctx, job); saveErr != nil {
			if ctx.Err() != nil {
				return c.cancelStage(job, stage, ctx.Err())
			}
			return job, saveErr
		}
		err := execute(ctx, job)
		if err == nil {
			if transitionErr := job.Transition(stage, StatusSucceeded, "", c.config.Now()); transitionErr != nil {
				return job, transitionErr
			}
			if saveErr := c.store.Save(ctx, job); saveErr != nil {
				return job, saveErr
			}
			return job, nil
		}
		if ctx.Err() != nil {
			return c.cancelStage(job, stage, ctx.Err())
		}
		retryAfter := retryAfterValue(err)
		delay, retry := policy.NextDelay(job.stage(stage).Attempts, err, retryAfter, c.config.Now())
		errorCode := "permanent_failure"
		if IsTransient(err) {
			errorCode = "transient_failure"
		}
		if transitionErr := job.Transition(stage, StatusFailed, errorCode, c.config.Now()); transitionErr != nil {
			return job, transitionErr
		}
		if retry {
			retryAt := c.config.Now().Add(delay).UTC()
			job.stage(stage).RetryAt = &retryAt
		}
		if saveErr := c.store.Save(ctx, job); saveErr != nil {
			return job, saveErr
		}
		if !retry {
			return job, err
		}
		if sleepErr := c.config.Sleep(ctx, delay); sleepErr != nil {
			return c.cancelStage(job, stage, sleepErr)
		}
	}
}

func (c *Coordinator) cancelStage(job Job, stage Stage, cause error) (Job, error) {
	state := job.stage(stage)
	if state.Status == StatusRunning || state.Status == StatusFailed || state.Status == StatusPending {
		if err := job.Transition(stage, StatusCancelled, "", c.config.Now()); err != nil {
			return job, errors.Join(cause, err)
		}
		if err := c.store.Save(context.Background(), job); err != nil {
			return job, errors.Join(cause, err)
		}
	}
	return job, cause
}

func retryAfterValue(err error) string {
	var status *downloader.HTTPStatusError
	if errors.As(err, &status) {
		return status.RetryAfter
	}
	return ""
}

func sleepContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
