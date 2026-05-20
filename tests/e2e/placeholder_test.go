// Package e2e holds the end-to-end test suite for the AITU SuperApp.
//
// The placeholder test below keeps the `tests` Go module compilable when
// the heavier end-to-end suite is disabled. Real e2e tests live alongside
// it under a build tag (see `go:build integration` in integration_*.go).
package e2e

import "testing"

// TestPlaceholder is a noop guard so `go test ./...` succeeds inside this
// module even when no other test files are present.
func TestPlaceholder(t *testing.T) {
	t.Log("AITU SuperApp e2e test module is alive")
}
