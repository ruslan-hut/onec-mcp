package onec

import (
	"errors"
	"fmt"
	"testing"
)

func TestIsNotImplemented(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"bare 404", &HTTPStatusError{StatusCode: 404, Body: "Not Found"}, true},
		{"wrapped bare 404", fmt.Errorf("auth status: %w", &HTTPStatusError{StatusCode: 404}), true},
		{"structured 404", &APIError{StatusCode: 404, Code: "not_found"}, false},
		{"bare 500", &HTTPStatusError{StatusCode: 500}, false},
		{"network", errors.New("connection refused"), false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsNotImplemented(tt.err); got != tt.want {
				t.Errorf("IsNotImplemented() = %v, want %v", got, tt.want)
			}
		})
	}
}
