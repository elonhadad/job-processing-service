package main

import "context"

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
