package memory

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"example.com/job-processing-service/internal/domain"
)

// storedJob keeps lease ownership private to the repository.
type storedJob struct {
	domain.Job
	claimToken     string
	leaseExpiresAt time.Time
}

type Store struct {
	mu   sync.Mutex
	jobs map[string]*storedJob
}

// New creates an empty in-memory job store.
func New() *Store {
	return &Store{
		jobs: make(map[string]*storedJob),
	}
}

func (s *Store) Add(ctx context.Context, id string, title string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if id == "" {
		return domain.ErrEmptyID
	}

	if title == "" {
		return domain.ErrEmptyTitle
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exist := s.jobs[id]; exist {
		return fmt.Errorf("job %v: %w", id, domain.ErrDuplicateJob)
	}

	job := &storedJob{Job: domain.Job{ID: id, Title: title, Status: domain.StatusPending}}
	s.jobs[id] = job
	return nil
}

func (s *Store) Find(ctx context.Context, id string) (domain.Job, error) {
	if err := ctx.Err(); err != nil {
		return domain.Job{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if job, ok := s.jobs[id]; ok {
		copiedTags := make([]string, len(job.Tags))
		copy(copiedTags, job.Tags)
		copiedJob := job.Job
		copiedJob.Tags = copiedTags

		return copiedJob, nil
	}
	return domain.Job{}, domain.ErrJobNotFound
}

func (s *Store) Complete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	job, exists := s.jobs[id]
	defer s.mu.Unlock()

	if !exists {
		return domain.ErrJobNotFound
	}

	if job.Status != domain.StatusPending && job.Status != domain.StatusDone {
		return domain.ErrUnrecognizedStatus
	}

	job.Status = domain.StatusDone

	return nil
}

func (s *Store) Claim(ctx context.Context, id string, claimToken string, leaseDuration time.Duration) (bool, error) {
	if claimToken == "" {
		return false, domain.ErrEmptyClaimToken
	}

	if leaseDuration < time.Millisecond {
		return false, domain.ErrInvalidLeaseDuration
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	if id == "" {
		return false, domain.ErrEmptyID
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if job, ok := s.jobs[id]; ok {
		now := time.Now()
		expiresAt := now.Add(leaseDuration)

		isPending := job.Status == domain.StatusPending

		isExpired := job.Status == domain.StatusProcessing &&
			!job.leaseExpiresAt.IsZero() &&
			!job.leaseExpiresAt.After(now)

		if isPending || isExpired {
			job.claimToken = claimToken
			job.Status = domain.StatusProcessing
			job.leaseExpiresAt = expiresAt
			return true, nil

		}
	}

	return false, nil
}

func (s *Store) CompleteClaim(ctx context.Context, id string, claimToken string) (bool, error) {
	if claimToken == "" {
		return false, domain.ErrEmptyClaimToken
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	if id == "" {
		return false, domain.ErrEmptyID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	job, exists := s.jobs[id]
	if !exists {
		return false, nil
	}

	if job.Status != domain.StatusProcessing {
		return false, nil
	}

	if job.claimToken != claimToken {
		return false, nil
	}

	if !job.leaseExpiresAt.After(time.Now()) {
		return false, nil
	}

	job.Status = domain.StatusDone
	job.claimToken = ""
	job.leaseExpiresAt = time.Time{}

	return true, nil
}

func (s *Store) AddFromFile(id, path string) error {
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

func (s *Store) MostCommonTag() (string, int, bool) {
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

func (s *Store) SetTags(id string, tags []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, exists := s.jobs[id]

	if !exists {
		return domain.ErrJobNotFound
	}

	tagsCopy := make([]string, len(tags))
	copy(tagsCopy, tags)

	job.Tags = tagsCopy
	return nil
}
