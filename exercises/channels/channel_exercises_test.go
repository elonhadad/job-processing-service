package channels

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("channel exercise", func() {

	Describe("sendJob", func() {
		When("trying to add job-2 after cancel ctx", func() {
			It("returns context.Canceled error", func() {
				jobs := make(chan string, 1)
				jobs <- "job-1"
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				err := sendJob(ctx, jobs, "job-2")
				Expect(err).To(MatchError(context.Canceled))
				Expect(<-jobs).To(Equal("job-1"))
			})
			When("trying to add job-2 after cancel ctx", func() {
				It("returns context.Canceled error", func() {
					jobs := make(chan string, 1)
					results := make(chan error, 1)

					jobs <- "job-1"
					ctx, cancel := context.WithCancel(context.Background())

					go func() {
						results <- sendJob(ctx, jobs, "job-2")
					}()
					Consistently(results).ShouldNot(Receive())
					cancel()
					Eventually(results).Should(Receive(MatchError(context.Canceled)))

					Expect(<-jobs).To(Equal("job-1"))
				})
			})
			When("trying to add job-2 after timoute ctx", func() {
				It("returns context.DeadlineExceeded error", func() {
					jobs := make(chan string, 1)
					jobs <- "job-1"
					ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
					defer cancel()
					err := sendJob(ctx, jobs, "job-2")
					Expect(err).To(MatchError(context.DeadlineExceeded))
					Expect(<-jobs).To(Equal("job-1"))
				})
			})
			When("trying to add job-2 after cancel ctx", func() {
				It("returns context.Canceled error", func() {
					jobs := make(chan string, 1)
					results := make(chan error, 1)

					jobs <- "job-1"
					ctx, cancel := context.WithCancel(context.Background())

					go func() {
						results <- sendJob(ctx, jobs, "job-2")
					}()
					Consistently(results).ShouldNot(Receive())
					cancel()
					Eventually(results).Should(Receive(MatchError(context.Canceled)))

					Expect(<-jobs).To(Equal("job-1"))
				})
			})
		})
	})
	Describe("trySendJob", func() {
		When("Channel is Full", func() {
			It("validate that trySendJob returns false", func() {
				jobs := make(chan string, 1)
				jobs <- "job-1"
				succeed := trySendJob(jobs, "job-2")
				Expect(succeed).To(BeFalse())
				Expect(<-jobs).To(Equal("job-1"))
			})
		})
		When("Channel is not Full", func() {
			It("validate that trySendJob returns true", func() {
				jobs := make(chan string, 2)
				jobs <- "job-1"
				succeed := trySendJob(jobs, "job-2")
				Expect(succeed).To(BeTrue())
				Expect(<-jobs).To(Equal("job-1"))
				Expect(<-jobs).To(Equal("job-2"))
			})
		})
	})
})
