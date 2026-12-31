package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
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

		repo := New(db)

		jobID := fmt.Sprintf("claim-test-%d", time.Now().UnixNano())
		Expect(repo.Add(ctx, jobID, "Concurrent claim test")).To(Succeed())

		claimed := make(chan claimResult, 2)
		go func() {
			ok, err := repo.Claim(ctx, jobID, "token1", 30*time.Second)
			claimed <- claimResult{claimed: ok, err: err}
		}()

		go func() {
			ok, err := repo.Claim(ctx, jobID, "token2", 30*time.Second)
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
	It("allows reclaiming a job after its lease expires", func() {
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

		repo := New(db)

		jobID := fmt.Sprintf("reclaim-test-%d", time.Now().UnixNano())
		Expect(repo.Add(ctx, jobID, "Reclaim test")).To(Succeed())

		ok, err := repo.Claim(ctx, jobID, "token1", 30*time.Second)
		Expect(err).To(Succeed())
		Expect(ok).To(BeTrue())

		ok, err = repo.Claim(ctx, jobID, "token2", 30*time.Second)
		Expect(err).To(Succeed())
		Expect(ok).To(BeFalse())

		_, err = db.ExecContext(
			ctx,
			"UPDATE jobs SET lease_expires_at = NOW() - INTERVAL '1 second' WHERE id = $1",
			jobID,
		)
		Expect(err).To(Succeed())

		completed, err := repo.CompleteClaim(ctx, jobID, "token1")
		Expect(err).To(Succeed())
		Expect(completed).To(BeFalse())

		ok, err = repo.Claim(ctx, jobID, "token2", 30*time.Second)
		Expect(err).To(Succeed())
		Expect(ok).To(BeTrue())

		var token string

		err = db.QueryRowContext(
			ctx,
			"SELECT claim_token FROM jobs WHERE id = $1",
			jobID,
		).Scan(&token)

		Expect(err).To(Succeed())
		Expect(token).To(Equal("token2"))

		completed, err = repo.CompleteClaim(ctx, jobID, "token1")
		Expect(err).To(Succeed())
		Expect(completed).To(BeFalse())

		completed, err = repo.CompleteClaim(ctx, jobID, "token2")
		Expect(err).To(Succeed())
		Expect(completed).To(BeTrue())

		job, err := repo.Find(ctx, jobID)
		Expect(err).To(Succeed())
		Expect(job.Status).To(Equal("done"))
	})
})

type claimResult struct {
	claimed bool
	err     error
}
