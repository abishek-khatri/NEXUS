package services

import (
	"errors"
	"testing"

	"NEXUS/models"
	"github.com/stretchr/testify/assert"
	"models"
)

// newTask builds a small task for use in tests.
func newTask(id int, status string) models.Task {
	return models.Task{
		ID:       id,
		Title:    "task",
		Status:   status,
		Priority: models.PriorityLow,
	}
}

func TestCheckLimit(t *testing.T) {
	tests := []struct {
		name    string
		tasks   []models.Task
		limit   int
		wantErr error
	}{
		{"no tasks", nil, 2, nil},
		{"room left", []models.Task{newTask(1, models.StatusPending)}, 2, nil},
		{"limit reached", []models.Task{newTask(1, models.StatusPending), newTask(2, models.StatusPending)}, 2, ErrLimitReached},
		{"done tasks do not count", []models.Task{newTask(1, models.StatusDone), newTask(2, models.StatusPending)}, 2, nil},
		{"zero limit", nil, 0, ErrLimitReached},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckLimit(tc.tasks, tc.limit)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("CheckLimit() error = %v, want %v", err, tc.wantErr)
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

func TestDeleteTask(t *testing.T) {
	t.Run("existing ID", func(t *testing.T) {
		tasks := []models.Task{newTask(1, models.StatusPending), newTask(2, models.StatusPending)}

		got, err := DeleteTask(tasks, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("got %d tasks, want 1", len(got))
		}
		if got[0].ID != 2 {
			t.Errorf("remaining task has ID %d, want 2", got[0].ID)
		}
	})

	t.Run("missing ID", func(t *testing.T) {
		tasks := []models.Task{newTask(1, models.StatusPending), newTask(2, models.StatusPending)}

		got, err := DeleteTask(tasks, 9)
		if !errors.Is(err, ErrTaskNotFound) {
			t.Errorf("error = %v, want ErrTaskNotFound", err)
		}
		if len(got) != 2 {
			t.Errorf("got %d tasks, want 2", len(got))
		}
	})
}

func TestCheckCanMarkDone(t *testing.T) {
	type testCase struct {
		Name string

		T models.Task

		ExpectedError error
	}

	validate := func(t *testing.T, tc *testCase) {
		t.Run(tc.Name, func(t *testing.T) {
			actualError := CheckCanMarkDone(tc.T)

			assert.Equal(t, tc.ExpectedError, actualError)
		})
	}

	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
}

func TestCheckLimit(t *testing.T) {
	type testCase struct {
		Name string

		Pending    int
		DailyLimit int

		ExpectedError error
	}

	validate := func(t *testing.T, tc *testCase) {
		t.Run(tc.Name, func(t *testing.T) {
			actualError := CheckLimit(tc.Pending, tc.DailyLimit)

			assert.Equal(t, tc.ExpectedError, actualError)
		})
	}

	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
	validate(t, &testCase{})
}
