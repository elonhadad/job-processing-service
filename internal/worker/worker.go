package worker

import (
	"context"
	"fmt"
	"sync"
)

type JobRunner interface {
	Process(ctx context.Context, id string) error
}

func runWorker(ctx context.Context, jobs <-chan string, runner JobRunner) error {
	for {
		select {
		case val, ok := <-jobs:
			if !ok {
				return nil
			}
			if err := runner.Process(ctx, val); err != nil {
				return err
			}

		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// RunPool processes jobs concurrently and cancels the pool when a worker fails.
func RunPool(ctx context.Context, jobs <-chan string, runner JobRunner, workerCount int) error {
	if workerCount < 1 {
		return fmt.Errorf("invalid worker count")
	}

	var wg sync.WaitGroup
	errs := make(chan error, workerCount)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	for i := 0; i < workerCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			if err := runWorker(ctx, jobs, runner); err != nil {
				errs <- err
				cancel()
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		return err
	}
	return nil
}
