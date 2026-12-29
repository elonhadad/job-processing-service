package main

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("JobProcessor", func() {
	var fake *FakeRepository
	var ctx context.Context

	BeforeEach(func() {
		fake = &FakeRepository{
			job: Job{
				ID:     "my-job",
				Status: StatusPending,
			},
			findErr:     nil,
			completeErr: ErrCannotComplete,
		}
		ctx = context.Background()
	})
	Describe("Process fake", func() {
		When("completing a pending job fails", func() {
			It("returns ErrCannotComplete", func() {
				processor := NewJobProcessor(fake)
				err := processor.Process(context.Background(), "my-job")
				Expect(err).To(MatchError(ErrCannotComplete))
				Expect(fake.completeCalls).To(Equal(1))
			})
		})
		When("complete succeed", func() {
			It("return nil", func() {
				fake.completeErr = nil
				processor := NewJobProcessor(fake)
				err := processor.Process(context.Background(), "my-job")
				Expect(err).To(BeNil())
				Expect(fake.completeCalls).To(Equal(1))

			})
		})
		When("status is done", func() {
			It("return nil", func() {
				fake.job.Status = StatusDone
				processor := NewJobProcessor(fake)
				err := processor.Process(context.Background(), "my-job")
				Expect(err).To(BeNil())
				Expect(fake.completeCalls).To(Equal(0))

			})
		})
		When("job dont exists", func() {
			It("return ErrJobNotFound", func() {
				fake.findErr = ErrJobNotFound
				processor := NewJobProcessor(fake)
				err := processor.Process(context.Background(), "my-job-2")
				Expect(err).To(MatchError(ErrJobNotFound))
				Expect(fake.completeCalls).To(Equal(0))

			})
		})
		When("status is unrecognized", func() {
			It("returns ErrUnrecognizedStatus", func() {
				fake.job.Status = "failed"
				processor := NewJobProcessor(fake)

				err := processor.Process(context.Background(), "my-job")
				Expect(err).To(MatchError(ErrUnrecognizedStatus))
				Expect(fake.completeCalls).To(Equal(0))
			})
		})
		When("context is canceled before processing starts", func() {
			It("returns context.Canceled error", func() {
				ctx, cancel := context.WithCancel(context.Background())
				processor := NewJobProcessor(fake)
				cancel()
				err := processor.Process(ctx, "my-job")
				Expect(err).To(MatchError(context.Canceled))
				Expect(fake.completeCalls).To(Equal(0))
				Expect(fake.findCalls).To(Equal(0))
			})
		})
		When("repository Find returns a deadline exceeded error", func() {
			It("propagates the error without completing the job", func() {
				fake.findErr = context.DeadlineExceeded
				processor := NewJobProcessor(fake)
				err := processor.Process(ctx, "my-job")
				Expect(err).To(MatchError(context.DeadlineExceeded))
				Expect(fake.findCalls).To(Equal(1))
				Expect(fake.completeCalls).To(Equal(0))
			})
		})
		When("repository Complete returns a deadline exceeded error", func() {
			It("propagates the Complete error", func() {
				fake.completeErr = context.DeadlineExceeded
				processor := NewJobProcessor(fake)
				err := processor.Process(ctx, "my-job")
				Expect(err).To(MatchError(context.DeadlineExceeded))
				Expect(fake.findCalls).To(Equal(1))
				Expect(fake.completeCalls).To(Equal(1))
			})
		})
	})
	Describe("Process with real JobStore", func() {
		When("real JobStore with pending status job", func() {
			It("completes a pending job and remains idempotent", func() {
				store := NewJobStore()
				err := store.Add(ctx, "job", "some title")
				Expect(err).To(BeNil())
				process := NewJobProcessor(store)
				err = process.Process(context.Background(), "job")
				Expect(err).To(BeNil())
				job, err := store.Find(ctx, "job")
				Expect(err).To(BeNil())
				Expect(job.Status).To(Equal(StatusDone))
				err = process.Process(context.Background(), "job")
				Expect(err).To(BeNil())
				job, err = store.Find(ctx, "job")
				Expect(err).To(BeNil())
				Expect(job.Status).To(Equal(StatusDone))
			})
		})
	})
	Describe("procces with context", func() {
		When("context is canceled before process", func() {
			It("return context.Canceled", func() {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				store := NewJobStore()
				err := store.Add(ctx, "job", "some title")
				Expect(err).To(MatchError(context.Canceled))
				process := NewJobProcessor(store)
				err = process.Process(ctx, "job")
				Expect(err).To(MatchError(context.Canceled))
				ctx = context.Background()
				_, err = store.Find(ctx, "job")

				Expect(err).To(MatchError(ErrJobNotFound))
			})
		})
	})

})

type FakeRepository struct {
	job                Job
	findErr            error
	findCalls          int
	completeErr        error
	completeCalls      int
	claimOK            bool
	claimErr           error
	claimCalls         int
	completeClaimOK    bool
	completeClaimErr   error
	completeClaimCalls int
}

func (f *FakeRepository) Find(ctx context.Context, id string) (Job, error) {
	f.findCalls++
	return f.job, f.findErr
}

func (f *FakeRepository) Complete(ctx context.Context, id string) error {
	f.completeCalls++
	return f.completeErr
}

func (f *FakeRepository) Add(ctx context.Context, id string, title string) error {
	return nil
}

func (f *FakeRepository) Claim(ctx context.Context, id string, claimToken string, leaseDuration time.Duration) (bool, error) {
	f.claimCalls++
	return f.claimOK, f.claimErr
}

func (f *FakeRepository) CompleteClaim(ctx context.Context, id string, claimToken string) (bool, error) {
	f.completeClaimCalls++
	return f.completeClaimOK, f.completeClaimErr
}
