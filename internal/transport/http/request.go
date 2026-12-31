package httptransport

type createJobRequest struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type updateJobRequest struct {
	Status string `json:"status"`
}
