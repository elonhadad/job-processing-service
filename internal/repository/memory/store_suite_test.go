package memory

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestJobStore(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "JobStore Suite")
}
