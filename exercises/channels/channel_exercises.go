package channels

import (
	"context"
	"time"
)

func waitForJob(ctx context.Context) error {
	select {
	case <-time.After(5 * time.Second):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func sendJob(ctx context.Context, jobs chan string, jobID string) error {
	select {
	case jobs <- jobID:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func trySendJob(jobs chan string, jobID string) bool {
	select {
	case jobs <- jobID:
		return true

	default:
		return false
	}
}
