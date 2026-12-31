package memory

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"example.com/job-processing-service/internal/domain"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("JobStore", func() {
	var store *Store
	var ctx context.Context

	BeforeEach(func() {
		store = New()
		ctx = context.Background()
	})
	It("claims a pending job successfully", func() {
		store := New()
		ctx := context.Background()

		Expect(store.Add(ctx, "job-1", "Send email")).To(Succeed())

		claimed, err := store.Claim(ctx, "job-1", "token-1", 30*time.Second)

		Expect(err).NotTo(HaveOccurred())
		Expect(claimed).To(BeTrue())

		job, err := store.Find(ctx, "job-1")

		Expect(err).NotTo(HaveOccurred())
		Expect(job.Status).To(Equal(domain.StatusProcessing))
	})

	It("rejects a second claim while the lease is active", func() {
		store := New()
		ctx := context.Background()

		Expect(store.Add(ctx, "job-1", "Send email")).To(Succeed())

		claimed, err := store.Claim(ctx, "job-1", "token-1", 30*time.Second)
		Expect(err).NotTo(HaveOccurred())
		Expect(claimed).To(BeTrue())

		claimed, err = store.Claim(ctx, "job-1", "token-2", 30*time.Second)
		Expect(err).NotTo(HaveOccurred())
		Expect(claimed).To(BeFalse())
	})

	It("rejects completion with an incorrect claim token", func() {
		store := New()
		ctx := context.Background()

		Expect(store.Add(ctx, "job-1", "Send email")).To(Succeed())

		claimed, err := store.Claim(ctx, "job-1", "token-1", 30*time.Second)
		Expect(err).NotTo(HaveOccurred())
		Expect(claimed).To(BeTrue())

		completed, err := store.CompleteClaim(ctx, "job-1", "token-2")
		Expect(err).NotTo(HaveOccurred())
		Expect(completed).To(BeFalse())

		job, err := store.Find(ctx, "job-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(job.Status).To(Equal(domain.StatusProcessing))
	})

	It("completes a job with the correct claim token", func() {
		store := New()
		ctx := context.Background()

		Expect(store.Add(ctx, "job-1", "Send email")).To(Succeed())

		claimed, err := store.Claim(ctx, "job-1", "token-1", 30*time.Second)
		Expect(err).NotTo(HaveOccurred())
		Expect(claimed).To(BeTrue())

		completed, err := store.CompleteClaim(ctx, "job-1", "token-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(completed).To(BeTrue())

		job, err := store.Find(ctx, "job-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(job.Status).To(Equal(domain.StatusDone))
		Expect(store.jobs["job-1"].claimToken).To(BeEmpty())
		Expect(store.jobs["job-1"].leaseExpiresAt.IsZero()).To(BeTrue())
	})

	It("allows reclaiming an expired job and rejects the previous owner", func() {
		Expect(store.Add(ctx, "job-1", "Send email")).To(Succeed())

		claimed, err := store.Claim(ctx, "job-1", "token-1", 30*time.Second)
		Expect(err).NotTo(HaveOccurred())
		Expect(claimed).To(BeTrue())

		store.mu.Lock()
		store.jobs["job-1"].leaseExpiresAt = time.Now().Add(-time.Second)
		store.mu.Unlock()

		completed, err := store.CompleteClaim(ctx, "job-1", "token-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(completed).To(BeFalse())

		claimed, err = store.Claim(ctx, "job-1", "token-2", 30*time.Second)
		Expect(err).NotTo(HaveOccurred())
		Expect(claimed).To(BeTrue())

		completed, err = store.CompleteClaim(ctx, "job-1", "token-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(completed).To(BeFalse())

		completed, err = store.CompleteClaim(ctx, "job-1", "token-2")
		Expect(err).NotTo(HaveOccurred())
		Expect(completed).To(BeTrue())
	})

	It("allows only one concurrent worker to claim a job", func() {
		Expect(store.Add(ctx, "job-1", "Send email")).To(Succeed())

		type result struct {
			claimed bool
			err     error
		}

		results := make(chan result, 2)
		start := make(chan struct{})

		for _, token := range []string{"token-1", "token-2"} {
			go func(token string) {
				<-start

				claimed, err := store.Claim(ctx, "job-1", token, 30*time.Second)
				results <- result{claimed: claimed, err: err}
			}(token)
		}

		close(start)

		first := <-results
		second := <-results

		Expect(first.err).NotTo(HaveOccurred())
		Expect(second.err).NotTo(HaveOccurred())
		Expect(first.claimed != second.claimed).To(BeTrue())
	})

	Describe("Add", func() {
		When("a valid job is provided", func() {
			It("creates a job with pending status", func() {
				err := store.Add(ctx, "job-1", "Send email")
				Expect(err).To(BeNil())
				job, err := store.Find(ctx, "job-1")
				Expect(err).To(BeNil())
				Expect(job.ID).To(Equal("job-1"))
				Expect(job.Status).To(Equal(domain.StatusPending))
			})
		})
		When("a job with the same ID already exists", func() {
			It("rejects the duplicate and preserves the original job", func() {
				err := store.Add(ctx, "my-job", "Hello World!")
				Expect(err).To(BeNil())
				duplicateErr := store.Add(ctx, "my-job", "will fail")
				Expect(duplicateErr).To(MatchError(domain.ErrDuplicateJob))
				Expect(duplicateErr.Error()).To(ContainSubstring("my-job"))
				job, err := store.Find(ctx, "my-job")
				Expect(err).To(BeNil())
				Expect(job.Title).To(Equal("Hello World!"))
				Expect(job.Status).To(Equal(domain.StatusPending))
				Expect(store.jobs).To(HaveLen(1))
			})
		})
		When("an invalid job is provided", func() {
			It("rejects invalid job details with specific errors", func() {
				err := store.Add(ctx, "", "some title")
				Expect(err).To(MatchError(domain.ErrEmptyID))
				err = store.Add(ctx, "my-job", "")
				Expect(err).To(MatchError(domain.ErrEmptyTitle))
				job, err := store.Find(ctx, "my-job")
				Expect(job).To(Equal(domain.Job{}))
				Expect(err).To(MatchError(domain.ErrJobNotFound))
				Expect(store.jobs).To(BeEmpty())
			})
		})
	})
	Describe("Complete", func() {
		When("a pending job exists", func() {
			It("marks the job as done and supports repated completion", func() {
				err := store.Add(ctx, "my-job", "hello-world")
				Expect(err).To(BeNil())
				job, err := store.Find(ctx, "my-job")
				Expect(err).To(BeNil())
				Expect(job.Status).To(Equal(domain.StatusPending))
				err = store.Complete(ctx, "my-job")
				Expect(store.jobs["my-job"].Status).To(Equal(domain.StatusDone))
				Expect(err).To(BeNil())
				job, err = store.Find(ctx, "my-job")
				Expect(err).To(BeNil())
				err = store.Complete(ctx, "my-job")
				Expect(err).To(BeNil())
				Expect(store.jobs["my-job"].Status).To(Equal(domain.StatusDone))
				job, err = store.Find(ctx, "my-job")
				Expect(err).To(BeNil())
				err = store.Complete(ctx, "my-job-2")
				Expect(err).To((MatchError(domain.ErrJobNotFound)))
			})
		})
	})
	Describe("Find", func() {
		When("a job is returned to the caller", func() {
			It("does not allow external mutations to affect the stored job", func() {
				err := store.Add(ctx, "my-job", "testing")
				Expect(err).To(BeNil())
				job, err := store.Find(ctx, "my-job")
				Expect(err).To(BeNil())
				job.Status = "canceled"
				job, _ = store.Find(ctx, "my-job")
				Expect(job.Status).To(Equal(domain.StatusPending))
			})
		})
		When("context is cancel and call find", func() {
			It("return context.canceled", func() {
				err := store.Add(ctx, "my-job", "testing")
				Expect(err).To(BeNil())
				ctxx, cancel := context.WithCancel(ctx)
				cancel()
				job, err := store.Find(ctxx, "my-job")
				Expect(err).To(MatchError(context.Canceled))
				Expect(job).To(Equal(domain.Job{}))

			})
		})
	})
	Describe("Tags", func() {
		When("copied struct is modified", func() {
			It("does not affect the stored job's tags", func() {
				err := store.Add(ctx, "my-job", "testing")
				Expect(err).To(BeNil())
				store.jobs["my-job"].Tags = []string{"tag1", "tag2"}
				job, err := store.Find(ctx, "my-job")
				Expect(err).To(BeNil())
				job.Tags[0] = "new-tag"
				job, _ = store.Find(ctx, "my-job")
				Expect(job.Tags).To(Equal([]string{"tag1", "tag2"}))

			})
		})
		When("a job does not exist", func() {
			It("returns false and a zero-value Job without panicking", func() {
				job, err := store.Find(ctx, "my-job")
				Expect(err).To(MatchError(domain.ErrJobNotFound))
				Expect(job).To(Equal(domain.Job{}))
			})
		})
	})
	Describe("AddFromFile", func() {
		When("file with valid title", func() {
			It(" create new job with the tile", func() {
				path := filepath.Join(GinkgoT().TempDir(), "job.txt")
				err := os.WriteFile(path, []byte("hi from file"), 0600)
				Expect(err).To(Succeed())
				Expect(store.AddFromFile("file-job", path)).To(Succeed())

				job, err := store.Find(ctx, "file-job")
				Expect(err).To(BeNil())
				Expect(job.Title).To(Equal("hi from file"))
			})
		})
		When("path is wrong", func() {
			It("return err and job store is empty", func() {
				path := filepath.Join(GinkgoT().TempDir(), "missing.txt")
				err := store.AddFromFile("file-job", path)
				Expect(err).Error().To(MatchError(os.ErrNotExist))
				Expect(store.jobs).To(BeEmpty())
			})
		})
		When("file is empty", func() {
			It("return ErrEmptyTitle and job store is empty", func() {
				path := filepath.Join(GinkgoT().TempDir(), "job.txt")
				err := os.WriteFile(path, []byte(""), 0600)
				Expect(err).To(Succeed())

				err = store.AddFromFile("file-job", path)
				Expect(err).To(HaveOccurred())
				Expect(err).To(MatchError(domain.ErrEmptyTitle))
				Expect(store.jobs).To(BeEmpty())
			})
		})
	})
	Describe("SetTags", func() {
		When("Job is not exist", func() {
			It("return ErrJobNotFound and store remain empty", func() {
				tags := []string{"one", "two", "three"}
				err := store.SetTags("my-job", tags)
				Expect(err).To(MatchError(domain.ErrJobNotFound))
				Expect(store.jobs).To(BeEmpty())
			})
		})
		When("set tags and change them in the original array", func() {
			It("validate that the tags didnt changed", func() {
				err := store.Add(ctx, "my-job", "first job")
				Expect(err).To(BeNil())
				tags := []string{"one", "two", "three"}
				err = store.SetTags("my-job", tags)
				Expect(err).To(BeNil())
				tags[0] = "no-one"
				Expect(store.jobs["my-job"].Tags[0]).To(Equal("one"))
			})
		})
	})
	Describe("MostCommonTag", func() {
		When("there is no tags", func() {
			It("MostCommonTag return false", func() {
				err := store.Add(ctx, "my-job", "first job")
				Expect(err).To(BeNil())
				_, _, exist := store.MostCommonTag()
				Expect(exist).To(BeFalse())
			})
		})
		When("there is winner tag", func() {
			It("return the winner tag with the most occured", func() {
				err := store.Add(ctx, "my-job", "first job")
				Expect(err).To(BeNil())
				tags := []string{"one", "two", "three"}
				err = store.SetTags("my-job", tags)
				Expect(err).To(Succeed())
				err = store.Add(ctx, "my-job-2", "second job")
				Expect(err).To(BeNil())
				tags = []string{"one"}
				err = store.SetTags("my-job-2", tags)
				Expect(err).To(BeNil())
				tag, instance, exist := store.MostCommonTag()
				Expect(exist).To(BeTrue())
				Expect(tag).To(Equal("one"))
				Expect(instance).To(Equal(2))
			})
		})
		When("there is a draw", func() {
			It("return the write tag (alphabetical)", func() {
				err := store.Add(ctx, "my-job", "first job")
				Expect(err).To(BeNil())
				tags := []string{"one", "two", "three"}
				err = store.SetTags("my-job", tags)
				Expect(err).To(BeNil())
				err = store.Add(ctx, "my-job-2", "second job")
				Expect(err).To(BeNil())
				tags = []string{"one", "two"}
				err = store.SetTags("my-job-2", tags)
				Expect(err).To(BeNil())
				tag, instance, exist := store.MostCommonTag()
				Expect(exist).To(BeTrue())
				Expect(tag).To(Equal("one"))
				Expect(instance).To(Equal(2))
			})
		})
	})
})
