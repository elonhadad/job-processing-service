package main

import (
	"context"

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
			err: ErrCannotComplete,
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
		Expect(err).To(Equal(ErrCannotComplete))

	})

})

type fakeJobRunner struct {
	processedIDs []string
	err          error
}

func (f *fakeJobRunner) Process(ctx context.Context, id string) error {
	f.processedIDs = append(f.processedIDs, id)
	return f.err
}
