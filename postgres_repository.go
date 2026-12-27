package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresRepository struct {
	db *sql.DB
}

func (repo *PostgresRepository) Find(ctx context.Context, id string) (Job, error) {
	row := repo.db.QueryRowContext(
		ctx,
		"SELECT id, title, status FROM jobs WHERE id = $1",
		id,
	)
	var job Job

	err := row.Scan(&job.ID, &job.Title, &job.Status)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Job{}, ErrJobNotFound
		}
		return Job{}, fmt.Errorf("job id:%q %w", id, err)
	}
	job.Tags = []string{}
	return job, nil
}

func (repo *PostgresRepository) Add(ctx context.Context, id, title string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if id == "" {
		return ErrEmptyID
	}

	if title == "" {
		return ErrEmptyTitle
	}

	_, err := repo.db.ExecContext(
		ctx,
		"INSERT INTO jobs (id, title) VALUES ($1, $2)",
		id,
		title,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "jobs_pkey" {
			return ErrDuplicateJob
		}

		return fmt.Errorf("add job %q: %w", id, err)
	}

	return nil
}

func (repo *PostgresRepository) Complete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if id == "" {
		return ErrEmptyID
	}

	result, err := repo.db.ExecContext(
		ctx,
		"UPDATE jobs SET status = 'done' WHERE id = $1",
		id,
	)
	if err != nil {
		return fmt.Errorf("complete job %q: %w", id, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check affected rows for job %q: %w", id, err)
	}

	if affected == 0 {
		return ErrJobNotFound
	}

	return nil
}

func (repo *PostgresRepository) Claim(ctx context.Context, id string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	if id == "" {
		return false, ErrEmptyID
	}

	result, err := repo.db.ExecContext(
		ctx,
		"UPDATE jobs SET status = 'processing' WHERE id = $1 AND status = 'pending'",
		id,
	)
	if err != nil {
		return false, fmt.Errorf("claim job %q: %w", id, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check affected rows for job %q: %w", id, err)
	}

	return affected == 1, nil
}
