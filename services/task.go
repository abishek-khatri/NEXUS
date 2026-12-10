package services

import (
	"fmt"
	"strings"

	"NEXUS/models"
)

// CountPending returns how many tasks are still pending.
func CountPending(tasks []models.Task) int {
	count := 0

	for _, t := range tasks {
		if t.Status == models.StatusPending {
			count++
		}
	}

	return count
}
func CheckCanMarkDone(t models.Task) error {
	if t.Status == models.StatusDone {
		return fmt.Errorf("task %d: %w", t.ID, ErrAlreadyDone)
	}
	return nil
}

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

// CreateTask adds a new pending task after checking the limit, priority and title.
func CreateTask(tasks []models.Task, title string, priority string, dailyLimit int, id int) ([]models.Task, error) {
	err := CheckLimit(tasks, dailyLimit)
	if err != nil {
		return tasks, err
	}

	err = ValidatePriority(priority)
	if err != nil {
		return tasks, err
	}

	title = strings.TrimSpace(title)
	if title == "" {
		return tasks, ErrEmptyTitle
	}

	newTask := models.Task{
		ID:       id,
		Title:    title,
		Status:   models.StatusPending,
		Priority: priority,
	}

	return append(tasks, newTask), nil
}

// DeleteTask removes the task with the given ID.
func DeleteTask(tasks []models.Task, id int) ([]models.Task, error) {
	for i, t := range tasks {
		if t.ID == id {
			return append(tasks[:i], tasks[i+1:]...), nil
		}
	}

	return tasks, fmt.Errorf("task %d: %w", id, ErrTaskNotFound)
}

// MarkTaskDone sets the task with the given ID to done.
func MarkTaskDone(tasks []models.Task, id int) error {
	for i := range tasks {
		if tasks[i].ID == id {
			if tasks[i].Status == models.StatusDone {
				return fmt.Errorf("task %d: %w", id, ErrAlreadyDone)
			}
			tasks[i].MarkDone()
			return nil
		}
	}

	return fmt.Errorf("task %d: %w", id, ErrTaskNotFound)
}

// SearchTasks returns every task whose title contains the keyword (case-insensitive).
func SearchTasks(tasks []models.Task, keyword string) []models.Task {
	keyword = strings.ToLower(strings.TrimSpace(keyword))

	var matches []models.Task

	for _, t := range tasks {
		if strings.Contains(strings.ToLower(t.Title), keyword) {
			matches = append(matches, t)
		}
	}

	return matches
}

// RenameTasks changes the title of the task with the given ID.
func RenameTasks(tasks []models.Task, id int, newTitle string) error {
	newTitle = strings.TrimSpace(newTitle)
	if newTitle == "" {
		return ErrEmptyTitle
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Rename(newTitle)
			return nil
		}
	}

	return fmt.Errorf("task %d: %w", id, ErrTaskNotFound)
}
