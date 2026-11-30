package main

type Job struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Status string   `json:"status"`
	Tags   []string `json:"tags"`
}

type CreateJobRequest struct {
    ID    string `json:"id"`
    Title string `json:"title"`
}

type UpdateJobRequest struct {
    Status string `json:"status"`
}