package domain_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/sebasinmas/MooFetch/internal/domain"
)

type customFatalAuthError struct {
	fatal bool
	msg   string
}

func (e *customFatalAuthError) Error() string {
	return e.msg
}

func (e *customFatalAuthError) IsFatalAuth() bool {
	return e.fatal
}

func TestIsFatalAuth(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "ErrAuthenticationFailed sentinel error",
			err:      domain.ErrAuthenticationFailed,
			expected: true,
		},
		{
			name:     "wrapped ErrAuthenticationFailed",
			err:      fmt.Errorf("moodle plugin error: %w", domain.ErrAuthenticationFailed),
			expected: true,
		},
		{
			name:     "custom error implementing FatalAuthError returning true",
			err:      &customFatalAuthError{fatal: true, msg: "custom auth rejection"},
			expected: true,
		},
		{
			name:     "custom error implementing FatalAuthError returning false without auth keyword",
			err:      &customFatalAuthError{fatal: false, msg: "temporary connection glitch"},
			expected: false,
		},
		{
			name:     "arbitrary error with authentication failed text lowercase",
			err:      errors.New("remote server reported: authentication failed"),
			expected: true,
		},
		{
			name:     "arbitrary error with authentication failed text mixed case",
			err:      errors.New("HTTP 401: Authentication Failed"),
			expected: true,
		},
		{
			name:     "arbitrary unrelated error",
			err:      errors.New("dial tcp: i/o timeout"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := domain.IsFatalAuth(tt.err)
			if result != tt.expected {
				t.Errorf("IsFatalAuth(%v) = %v; want %v", tt.err, result, tt.expected)
			}
		})
	}
}
