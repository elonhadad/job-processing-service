package main

import (
	"context"
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"net/http"
	"net/http/httptest"
)

var _ = Describe("http Handler", func() {
	var processor *JobProcessor

	BeforeEach(func() {
		store := NewJobStore()
		Expect(store.Add(context.Background(), "job-1", "hello for first job")).To(Succeed())
		processor = NewJobProcessor(store)

	})

	Describe("GET /health", func() {
		When("a GET request is received", func() {
			It("returns status 200 and OK body", func() {
				router := newRouter(processor)

				request := httptest.NewRequest(http.MethodGet, "/health", nil)
				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, request)

				Expect(recorder.Code).To(Equal(http.StatusOK))
				Expect(recorder.Body.String()).To(Equal("OK"))
			})
		})
	})
	Describe("GET /jobs/{id}", func() {
		When("a GET request is received", func() {
			It("returns status 200 and job as JSON", func() {
				router := newRouter(processor)

				request := httptest.NewRequest(http.MethodGet, "/jobs/job-1", nil)
				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, request)
				Expect(recorder.Code).To(Equal(http.StatusOK))
				Expect(recorder.Header().Get("Content-Type")).To(Equal("application/json"))
				expected := Job{
					ID:     "job-1",
					Title:  "hello for first job",
					Status: StatusPending,
					Tags:   []string{},
				}

				var actual Job
				Expect(json.Unmarshal(recorder.Body.Bytes(), &actual)).To(Succeed())
				Expect(actual).To(Equal(expected))

			})
			It("returns status 404 for job not found", func() {
				router := newRouter(processor)

				request := httptest.NewRequest(http.MethodGet, "/jobs/job-2", nil)
				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, request)

				Expect(recorder.Code).To(Equal(http.StatusNotFound))
			})
		})
	})
	Describe("POST /health", func() {
		When("a POST request is received", func() {
			It("returns status 405 Method not allowed", func() {
				router := newRouter(processor)

				request := httptest.NewRequest(http.MethodPost, "/health", nil)
				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, request)

				Expect(recorder.Code).To(Equal(http.StatusMethodNotAllowed))
			})
		})
	})
})
