package httptransport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"example.com/job-processing-service/internal/domain"
	"example.com/job-processing-service/internal/service"
)

type DatabasePinger interface {
	PingContext(ctx context.Context) error
}

// NewRouter wires job and health endpoints to the injected dependencies.
func NewRouter(processor *service.JobProcessor, pinger DatabasePinger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		readinessHandler(w, r, pinger)
	})
	mux.HandleFunc("GET /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		jobHandler(w, r, processor)
	})
	mux.HandleFunc("POST /jobs", func(w http.ResponseWriter, r *http.Request) {
		createJobHandler(w, r, processor)
	})
	mux.HandleFunc("PATCH /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		updateJobHandler(w, r, processor)
	})

	return mux
}

func updateJobHandler(w http.ResponseWriter, r *http.Request, processor *service.JobProcessor) {

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read the body", http.StatusBadRequest)
		return
	}

	var request updateJobRequest

	err = json.Unmarshal(data, &request)
	if err != nil || request.Status != "done" {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	err = processor.Process(r.Context(), r.PathValue("id"))

	if err != nil {
		if errors.Is(err, domain.ErrJobNotFound) {
			http.Error(w, "job not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to update job", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func createJobHandler(w http.ResponseWriter, r *http.Request, p *service.JobProcessor) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read the body", http.StatusBadRequest)
		return
	}

	var request createJobRequest

	err = json.Unmarshal(data, &request)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	err = p.CreateJob(r.Context(), request.ID, request.Title)

	if err != nil {
		if errors.Is(err, domain.ErrEmptyID) || errors.Is(err, domain.ErrEmptyTitle) {
			http.Error(w, "invalid job data", http.StatusBadRequest)
			return
		}

		if errors.Is(err, domain.ErrDuplicateJob) {
			http.Error(w, "job already exists", http.StatusConflict)
			return
		}

		http.Error(w, "failed to create job", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func jobHandler(w http.ResponseWriter, r *http.Request, processor *service.JobProcessor) {
	id := r.PathValue("id")

	job, err := processor.GetJob(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrJobNotFound) {
			http.Error(w, "job not found", http.StatusNotFound)
			return
		}

		http.Error(w, "failed to get the job", http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(job)
	if err != nil {
		http.Error(w, "failed to encode job", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

func readinessHandler(w http.ResponseWriter, r *http.Request, pinger DatabasePinger) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()

	if err := pinger.PingContext(ctx); err != nil {
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}
