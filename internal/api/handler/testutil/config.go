package testutil

import (
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/config"
)

// SetupTestConfig initializes config for testing
func SetupTestConfig(t *testing.T) {
	_, err := config.Load()
	if err != nil {
		t.Logf("Warning: config load failed, using defaults: %v", err)
	}
}
