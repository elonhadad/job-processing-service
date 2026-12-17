package main

import (
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Config", func() {

	Describe("getDurationOrDefault", func() {
		BeforeEach(func() {
			originalValue, originalExists := os.LookupEnv("SHUTDOWN_TIMEOUT")

			DeferCleanup(func() {
				if originalExists {
					Expect(os.Setenv("SHUTDOWN_TIMEOUT", originalValue)).To(Succeed())
					return
				}

				Expect(os.Unsetenv("SHUTDOWN_TIMEOUT")).To(Succeed())
			})
		})
		DescribeTable("addition",
			func(value string, expected time.Duration) {
				Expect(os.Setenv("SHUTDOWN_TIMEOUT", value)).To(Succeed())
				result := getDurationOrDefault("SHUTDOWN_TIMEOUT", 10*time.Second)
				Expect(result).To(Equal(expected))
			},
			Entry("valid seconds", "20s", 20*time.Second),
			Entry("valid milliseconds", "500ms", 500*time.Millisecond),
			Entry("invalid duration", "invalid", 10*time.Second),
			Entry("empty string", "", 10*time.Second),
			Entry("negative numbers", "-5s", 10*time.Second),
			Entry("zero value", "0s", 10*time.Second),
		)
		It("returns fallback when the environment variable is missing", func() {
			Expect(os.Unsetenv("SHUTDOWN_TIMEOUT")).To(Succeed())
			result := getDurationOrDefault("SHUTDOWN_TIMEOUT", 10*time.Second)
			Expect(result).To(Equal(10 * time.Second))
		})
	})

	Describe("getEnvOrDefault", func() {
		var originalValue string
		var originalExists bool

		BeforeEach(func() {
			originalValue, originalExists = os.LookupEnv("HTTP_ADDR")
			err := os.Setenv("HTTP_ADDR", ":9090")
			Expect(err).NotTo(HaveOccurred())
		})
		AfterEach(func() {
			if originalExists {
				err := os.Setenv("HTTP_ADDR", originalValue)
				Expect(err).NotTo(HaveOccurred())
			} else {
				err := os.Unsetenv("HTTP_ADDR")
				Expect(err).NotTo(HaveOccurred())
			}
		})

		When("Environment variable exists", func() {
			It("return the port from parameter", func() {
				port := getEnvOrDefault("HTTP_ADDR", ":8080")
				Expect(port).To(Equal(":9090"))

			})
		})
		When("Environment variable does not exist", func() {
			It("return the default port", func() {
				err := os.Unsetenv("HTTP_ADDR")
				Expect(err).NotTo(HaveOccurred())
				port := getEnvOrDefault("HTTP_ADDR", ":8080")
				Expect(port).To(Equal(":8080"))
			})
		})
		When("Environment variable is empty", func() {
			It("return return the default port", func() {
				err := os.Setenv("HTTP_ADDR", "")
				Expect(err).NotTo(HaveOccurred())
				port := getEnvOrDefault("HTTP_ADDR", ":8080")
				Expect(port).To(Equal(":8080"))
			})
		})
	})
})
