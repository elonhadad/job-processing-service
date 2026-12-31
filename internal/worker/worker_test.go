package worker

import (
	"context"
	"sync"

	"example.com/job-processing-service/internal/domain"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Worker", func() {
	It("processes all jobs before returning", func() {
		fakeRunner := fakeJobRunner{}
		jobs := make(chan string, 3)

		jobs <- "job-1"
		jobs <- "job-2"
		jobs <- "job-3"

		close(jobs)

		err := runWorker(context.Background(), jobs, &fakeRunner)
		Expect(err).ToNot(HaveOccurred())
		Expect(fakeRunner.processedIDs).To(Equal(
			[]string{"job-1", "job-2", "job-3"},
		))
	})
	It("returns an error when the context is canceled", func() {
		fakeRunner := fakeJobRunner{}
		jobs := make(chan string, 3)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := runWorker(ctx, jobs, &fakeRunner)
		Expect(fakeRunner.processedIDs).To(BeEmpty())
		Expect(err).To(MatchError(context.Canceled))
	})

	It("stops when processing a job fails", func() {
		fakeRunner := fakeJobRunner{
			err: domain.ErrCannotComplete,
		}

		jobs := make(chan string, 3)

		jobs <- "job-1"
		jobs <- "job-2"
		close(jobs)

		err := runWorker(context.Background(), jobs, &fakeRunner)
		Expect(fakeRunner.processedIDs).To(Equal(
			[]string{"job-1"},
		))
		Expect(err).To(HaveOccurred())
		Expect(err).To(Equal(domain.ErrCannotComplete))

	})

	It("processes all jobs using multiple workers", func() {
		fakeRunner := fakeJobRunner{}
		jobs := make(chan string, 5)

		jobs <- "job-1"
		jobs <- "job-2"
		jobs <- "job-3"
		jobs <- "job-4"
		jobs <- "job-5"

		close(jobs)
		err := RunPool(context.Background(), jobs, &fakeRunner, 3)
		Expect(err).ToNot(HaveOccurred())
		Expect(fakeRunner.processedIDs).To(ConsistOf(
			"job-1",
			"job-2",
			"job-3",
			"job-4",
			"job-5",
		))

	})

	It("rejects an invalid worker count", func() {
		fakeRunner := fakeJobRunner{}
		jobs := make(chan string, 3)
		err := RunPool(context.Background(), jobs, &fakeRunner, 0)
		Expect(err).To(HaveOccurred())
		Expect(err).To(MatchError("invalid worker count"))
	})

})

type fakeJobRunner struct {
	mu           sync.Mutex
	processedIDs []string
	err          error
}

func (f *fakeJobRunner) Process(ctx context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.processedIDs = append(f.processedIDs, id)
	return f.err
}
