package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PostgresRepository Integration", func() {
	It("allows only one concurrent claim for the same job", func() {
		databaseURL := os.Getenv("TEST_DATABASE_URL")
		if databaseURL == "" {
			Skip("TEST_DATABASE_URL is not configured")
		}

		db, err := sql.Open("pgx", databaseURL)
		Expect(err).NotTo(HaveOccurred())
		defer db.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		Expect(db.PingContext(ctx)).To(Succeed())

		repo := &PostgresRepository{db: db}

		jobID := fmt.Sprintf("claim-test-%d", time.Now().UnixNano())
		Expect(repo.Add(ctx, jobID, "Concurrent claim test")).To(Succeed())

		claimed := make(chan claimResult, 2)
		go func() {
			ok, err := repo.Claim(ctx, jobID)
			claimed <- claimResult{claimed: ok, err: err}
		}()

		go func() {
			ok, err := repo.Claim(ctx, jobID)
			claimed <- claimResult{claimed: ok, err: err}
		}()

		first := <-claimed
		second := <-claimed

		Expect(first.err).To(Succeed())
		Expect(second.err).To(Succeed())

		Expect(first.claimed != second.claimed).To(BeTrue())
		job, err := repo.Find(ctx, jobID)
		Expect(err).To(Succeed())
		Expect(job.Status).To(Equal("processing"))
	})
})

type claimResult struct {
	claimed bool
	err     error
}
