package services

import (
	"fmt"

	"NEXUS/models"
)

// CheckLimit returns ErrLimitReached when the pending tasks fill the daily limit.
func CheckLimit(pending int, dailyLimit int) error {
	if pending >= dailyLimit {
		return ErrLimitReached
	}
	return nil
}

// ValidatePriority returns ErrInvalidPriority unless p is low, medium or high.
func ValidatePriority(p string) error {
	switch p {
	case models.PriorityLow, models.PriorityMedium, models.PriorityHigh:
		return nil
	default:
		return ErrInvalidPriority
	}
}

// CheckCanMarkDone returns ErrAlreadyDone if the task is already done.
func CheckCanMarkDone(t models.Task) error {
	if t.Status == models.StatusDone {
		return fmt.Errorf("task %d: %w", t.ID, ErrAlreadyDone)
	}
	return nil
}
