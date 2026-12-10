package services

import (
	"errors"
	"testing"

	"NEXUS/models"
)

// TestCheckLimit checks whether the daily task limit is reached.
func TestCheckLimit(t *testing.T) {
	tests := []struct {
		name    string
		pending int
		limit   int
		wantErr error
	}{
		{"no tasks", 0, 5, nil},
		{"room left", 2, 5, nil},
		{"one slot left", 4, 5, nil},
		{"limit reached", 5, 5, ErrLimitReached},
		{"above limit", 7, 5, ErrLimitReached},
		{"zero limit", 0, 0, ErrLimitReached},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckLimit(tc.pending, tc.limit)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf(
					"CheckLimit() error = %v, want %v",
					err,
					tc.wantErr,
				)
			}
		})
	}
}

// TestValidatePriority checks valid and invalid priorities.
func TestValidatePriority(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"low", "low", nil},
		{"medium", "medium", nil},
		{"high", "high", nil},
		{"uppercase", "HIGH", ErrInvalidPriority},
		{"unknown word", "urgent", ErrInvalidPriority},
		{"empty", "", ErrInvalidPriority},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidatePriority(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf(
					"ValidatePriority() error = %v, want %v",
					err,
					tc.wantErr,
				)
			}
		})
	}
}

// TestCheckCanMarkDone checks whether a task can be marked as done.
func TestCheckCanMarkDone(t *testing.T) {
	tests := []struct {
		name    string
		task    models.Task
		wantErr error
	}{
		{
			name: "pending task",
			task: models.Task{
				ID:     1,
				Status: models.StatusPending,
			},
			wantErr: nil,
		},
		{
			name: "already done task",
			task: models.Task{
				ID:     2,
				Status: models.StatusDone,
			},
			wantErr: ErrAlreadyDone,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckCanMarkDone(tc.task)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf(
					"CheckCanMarkDone() error = %v, want %v",
					err,
					tc.wantErr,
				)
			}
		})
	}
}
