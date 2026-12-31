package domain

import "errors"

type Job struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Status string   `json:"status"`
	Tags   []string `json:"tags"`
}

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
