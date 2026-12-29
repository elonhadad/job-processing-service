package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusDone       = "done"
)

var (
	ErrEmptyID              = errors.New("Job ID is required")
	ErrEmptyTitle           = errors.New("Job Title is required")
	ErrDuplicateJob         = errors.New("Job already exist")
	ErrJobNotFound          = errors.New("Job not found")
	ErrCannotComplete       = errors.New("Job status cannot complete")
	ErrEmptyClaimToken      = errors.New("Claim token is required")
	ErrInvalidLeaseDuration = errors.New("Invalid lease duration")
	ErrUnrecognizedStatus   = errors.New("Invalid status")
)

type JobStore struct {
	mu   sync.Mutex
	jobs map[string]*Job
}

func NewJobStore() *JobStore {
	return &JobStore{
		jobs: make(map[string]*Job),
	}
}

func (s *JobStore) Add(ctx context.Context, id string, title string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if id == "" {
		return ErrEmptyID
	}

	if title == "" {
		return ErrEmptyTitle
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exist := s.jobs[id]; exist {
		return fmt.Errorf("job %v: %w", id, ErrDuplicateJob)
	}

	job := &Job{ID: id, Title: title, Status: StatusPending}
	s.jobs[id] = job
	return nil
}

func (s *JobStore) Find(ctx context.Context, id string) (Job, error) {
	if err := ctx.Err(); err != nil {
		return Job{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if job, ok := s.jobs[id]; ok {
		copiedTags := make([]string, len(job.Tags))
		copy(copiedTags, job.Tags)
		copiedJob := *job
		copiedJob.Tags = copiedTags

		return copiedJob, nil
	}
	return Job{}, ErrJobNotFound
}

func (s *JobStore) Complete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	job, exists := s.jobs[id]
	defer s.mu.Unlock()

	if !exists {
		return ErrJobNotFound
	}

	if job.Status != StatusPending && job.Status != StatusDone {
		return ErrUnrecognizedStatus
	}

	job.Status = StatusDone

	return nil
}

func (s *JobStore) Claim(ctx context.Context, id string, claimToken string, leaseDuration time.Duration) (bool, error) {
	if claimToken == "" {
		return false, ErrEmptyClaimToken
	}

	if leaseDuration < time.Millisecond {
		return false, ErrInvalidLeaseDuration
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	if id == "" {
		return false, ErrEmptyID
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if job, ok := s.jobs[id]; ok {
		now := time.Now()
		expiresAt := now.Add(leaseDuration)

		isPending := job.Status == StatusPending

		isExpired := job.Status == StatusProcessing &&
			!job.leaseExpiresAt.IsZero() &&
			!job.leaseExpiresAt.After(now)

		if isPending || isExpired {
			job.claimToken = claimToken
			job.Status = StatusProcessing
			job.leaseExpiresAt = expiresAt
			return true, nil

		}
	}

	return false, nil
}

func (s *JobStore) CompleteClaim(ctx context.Context, id string, claimToken string) (bool, error) {
	if claimToken == "" {
		return false, ErrEmptyClaimToken
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	if id == "" {
		return false, ErrEmptyID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	job, exists := s.jobs[id]
	if !exists {
		return false, nil
	}

	if job.Status != StatusProcessing {
		return false, nil
	}

	if job.claimToken != claimToken {
		return false, nil
	}

	if !job.leaseExpiresAt.After(time.Now()) {
		return false, nil
	}

	job.Status = StatusDone
	job.claimToken = ""
	job.leaseExpiresAt = time.Time{}

	return true, nil
}

func (s *JobStore) AddFromFile(id, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("file in %q: %w", path, err)
	}

	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("read file %q: %w", path, err)
	}

	err = s.Add(context.Background(), id, string(data))
	if err != nil {
		return err
	}

	return nil
}

func (s *JobStore) MostCommonTag() (string, int, bool) {
	count := make(map[string]int)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, val := range s.jobs {
		for _, tag := range val.Tags {
			count[tag]++
		}
	}

	if len(count) == 0 {
		return "", 0, false
	}

	mostcommon := 0
	mosttag := ""
	for key, val := range count {
		if val > mostcommon {
			mostcommon = val
			mosttag = key
		}
		if val == mostcommon {
			if key < mosttag {
				mosttag = key
			}
		}

	}
	return mosttag, mostcommon, true
}

func (s *JobStore) SetTags(id string, tags []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, exists := s.jobs[id]

	if !exists {
		return ErrJobNotFound
	}

	tagsCopy := make([]string, len(tags))
	copy(tagsCopy, tags)

	job.Tags = tagsCopy
	return nil
}
