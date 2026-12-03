package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/sporttrax-inc/sporttrax-cli/internal/api"
	"github.com/sporttrax-inc/sporttrax-cli/internal/auth"
)

func TestExitCodeContract(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"nil", nil, 0},
		{"generic", errors.New("boom"), 1},
		{"canceled", fmt.Errorf("aborted: %w", context.Canceled), 2},
		{"401", &api.StatusError{StatusCode: http.StatusUnauthorized, Message: "unauth"}, 4},
		{"403", &api.StatusError{StatusCode: http.StatusForbidden, Message: "forbidden"}, 4},
		{"not found token", fmt.Errorf("login: %w", auth.ErrNotFound), 4},
		{"host not allowed", fmt.Errorf("egress: %w", auth.ErrHostNotAllowed), 4},
	}
	for _, tc := range cases {
		if got := exitCode(tc.err); got != tc.want {
			t.Errorf("%s: exitCode(%v) = %d, want %d", tc.name, tc.err, got, tc.want)
		}
	}
}
