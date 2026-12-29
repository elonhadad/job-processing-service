package main

import "time"

type Job struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Status         string   `json:"status"`
	Tags           []string `json:"tags"`
	claimToken     string
	leaseExpiresAt time.Time
}

type CreateJobRequest struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type UpdateJobRequest struct {
	Status string `json:"status"`
}
