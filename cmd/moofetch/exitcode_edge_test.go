package main

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/sebasinmas/MooFetch/internal/auth"
	"github.com/sebasinmas/MooFetch/internal/domain"
	"github.com/sebasinmas/MooFetch/internal/tui"
)

func TestDetermineExitCode_EdgeCases(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name string
		ctx  context.Context
		err  error
		want int
	}{
		{"nil ctx with general error", nil, errors.New("disk full"), ExitGeneralErr}, //nolint:staticcheck // nil ctx is intentional
		{"canceled ctx overrides usage error", canceled, errors.New("unknown flag: --x"), ExitInterrupted},
		{"wrapped form abort", context.Background(), fmt.Errorf("form: %w", tui.ErrFormAborted), ExitInterrupted},
		{"unknown university is usage", context.Background(), fmt.Errorf("%w: %q", auth.ErrUnknownUniversity, "zzz"), ExitUsageErr},
		{"invalid domain is usage", context.Background(), fmt.Errorf("%w: %q", auth.ErrInvalidDomain, "bad"), ExitUsageErr},
		{"usage keyword is case-insensitive", context.Background(), errors.New("Unknown Flag: --Foo"), ExitUsageErr},
		{"batch: only successes and auth", context.Background(), &BatchError{Results: []domain.Result{
			{}, {Err: domain.ErrAuthenticationFailed},
		}}, ExitAuthErr},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := DetermineExitCode(tc.ctx, tc.err); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}
