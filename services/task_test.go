package services

import (
	"errors"
	"testing"

	"NEXUS/models"
)

func TestCheckLimit(t *testing.T) {
	tests := []struct {
		name    string
		pending int
		limit   int
		wantErr error
	}{
		{"no pending tasks", 0, 2, nil},
		{"room left", 1, 2, nil},
		{"limit reached", 2, 2, ErrLimitReached},
		{"over the limit", 3, 2, ErrLimitReached},
		{"zero limit", 0, 0, ErrLimitReached},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckLimit(tc.pending, tc.limit)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("CheckLimit(%d, %d) error = %v, want %v", tc.pending, tc.limit, err, tc.wantErr)
			}
		})
	}
}

func TestValidatePriority(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"low", "low", false},
		{"medium", "medium", false},
		{"high", "high", false},
		{"unknown word", "urgent", true},
		{"empty", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidatePriority(tc.input)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidatePriority(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
			if tc.wantErr && !errors.Is(err, ErrInvalidPriority) {
				t.Errorf("ValidatePriority(%q) error = %v, want ErrInvalidPriority", tc.input, err)
			}
		})
	}
}

func TestCheckCanMarkDone(t *testing.T) {
	tests := []struct {
		name    string
		task    models.Task
		wantErr error
	}{
		{"pending task", models.Task{ID: 1, Status: models.StatusPending}, nil},
		{"done task", models.Task{ID: 2, Status: models.StatusDone}, ErrAlreadyDone},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckCanMarkDone(tc.task)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("CheckCanMarkDone() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
