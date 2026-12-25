package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Graceful Shutdown", func() {
	It("waits for an active request to complete", func() {
		started := make(chan struct{})
		release := make(chan struct{})
		shutdownStarted := make(chan struct{})
		shutdownDone := make(chan error, 1)

		type RequestResult struct {
			StatusCode int
			Err        error
		}

		result := make(chan RequestResult, 1)

		var once sync.Once

		finishRequest := func() {
			once.Do(func() {
				close(release)
			})
		}

		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(started)
			<-release
			w.WriteHeader(http.StatusOK)
		})

		server := httptest.NewServer(handler)
		DeferCleanup(server.Close)
		DeferCleanup(finishRequest)

		server.Config.RegisterOnShutdown(func() {
			close(shutdownStarted)
		})

		client := server.Client()
		client.Timeout = 8 * time.Second

		go func() {
			response, err := client.Get(server.URL)
			if err != nil {
				result <- RequestResult{Err: err}
				return
			}

			defer response.Body.Close()
			result <- RequestResult{StatusCode: response.StatusCode}
		}()

		Eventually(started, 2*time.Second).Should(BeClosed())

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		go func() {
			shutdownDone <- server.Config.Shutdown(ctx)
		}()

		Eventually(shutdownStarted, 2*time.Second).Should(BeClosed())

		Consistently(shutdownDone, 200*time.Millisecond).ShouldNot(Receive())

		finishRequest()

		var actual RequestResult

		Eventually(result, 3*time.Second).Should(Receive(&actual))
		Expect(actual.Err).NotTo(HaveOccurred())
		Expect(actual.StatusCode).To(Equal(http.StatusOK))

		Eventually(shutdownDone, 3*time.Second).Should(Receive(BeNil()))
	})
})
