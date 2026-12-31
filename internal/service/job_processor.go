package service

import (
	"context"
	"fmt"
	"time"

	"example.com/job-processing-service/internal/domain"
)

type JobRepository interface {
	Find(ctx context.Context, id string) (domain.Job, error)
	Complete(ctx context.Context, id string) error
	Add(ctx context.Context, id string, title string) error
	Claim(ctx context.Context, id string, claimToken string, leaseDuration time.Duration) (bool, error)
	CompleteClaim(ctx context.Context, id string, claimToken string) (bool, error)
}

type JobProcessor struct {
	repo JobRepository
}

func NewJobProcessor(repo JobRepository) *JobProcessor {
	return &JobProcessor{repo: repo}
}

func (p *JobProcessor) GetJob(ctx context.Context, id string) (domain.Job, error) {
	job, err := p.repo.Find(ctx, id)
	if err != nil {
		return domain.Job{}, fmt.Errorf("Job id:%q :%w", id, err)
	}
	return job, nil
}

func (p *JobProcessor) CreateJob(ctx context.Context, id string, title string) error {
	err := p.repo.Add(ctx, id, title)
	if err != nil {
		return fmt.Errorf("create job %q: %w", id, err)
	}

	return nil
}

func (p *JobProcessor) Process(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	job, err := p.repo.Find(ctx, id)

	if err != nil {
		return fmt.Errorf("find job %q: %w", id, err)
	}

	if job.Status == domain.StatusDone {
		return nil
	}

	if job.Status == domain.StatusPending {
		err = p.repo.Complete(ctx, id)
		if err != nil {
			return fmt.Errorf("Job %q: %w", id, err)
		}
		return nil
	}

	return fmt.Errorf("job %q: %w", id, domain.ErrUnrecognizedStatus)
}
