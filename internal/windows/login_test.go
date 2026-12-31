//go:build windows && (amd64 || arm64)

package windows

import (
	"errors"
	"testing"
)

func TestStartupEnabled(t *testing.T) {
	queryErr := errors.New("registry denied")
	for _, test := range []struct {
		name        string
		run         string
		runFound    bool
		runErr      error
		approved    []byte
		found       bool
		approvedErr error
		want        bool
		wantErr     error
	}{
		{"run missing", "", false, nil, nil, false, nil, false, nil},
		{"run differs", "old command", true, nil, nil, false, nil, false, nil},
		{"run query error", "", false, queryErr, nil, false, nil, false, queryErr},
		{"approval missing", "command", true, nil, nil, false, nil, true, nil},
		{"approval empty", "command", true, nil, nil, true, nil, true, nil},
		{"approval enabled", "command", true, nil, []byte{2, 0, 0}, true, nil, true, nil},
		{"approval disabled", "command", true, nil, []byte{3, 0, 0}, true, nil, false, nil},
		{"approval query error", "command", true, nil, nil, false, queryErr, false, queryErr},
	} {
		t.Run(test.name, func(t *testing.T) {
			approvedCalled := false
			got, err := startupEnabled(
				"app",
				"command",
				func(string) (string, bool, error) {
					return test.run, test.runFound, test.runErr
				},
				func(string) ([]byte, bool, error) {
					approvedCalled = true
					return test.approved, test.found, test.approvedErr
				},
			)
			if got != test.want || !errors.Is(err, test.wantErr) {
				t.Fatalf("startupEnabled = %v, %v; want %v, %v", got, err, test.want, test.wantErr)
			}
			if test.runErr != nil || !test.runFound || test.run != "command" {
				if approvedCalled {
					t.Fatal("StartupApproved was queried without a matching Run entry")
				}
			} else if !approvedCalled {
				t.Fatal("StartupApproved was not queried for a matching Run entry")
			}
		})
	}
}
