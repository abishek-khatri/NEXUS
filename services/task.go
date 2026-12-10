package services

import (
	"fmt"

	"NEXUS/models"
)

func CheckLimit(pending int, dailyLimit int) error {
	if pending >= dailyLimit {
		return ErrLimitReached
	}
	return nil
}

func ValidatePriority(p string) error {
	switch p {
	case models.PriorityLow, models.PriorityMedium, models.PriorityHigh:
		return nil
	default:
		return ErrInvalidPriority
	}
}

func CheckCanMarkDone(t models.Task) error {
	if t.Status == models.StatusDone {
		return fmt.Errorf("task %d: %w", t.ID, ErrAlreadyDone)
	}

	return nil
}
