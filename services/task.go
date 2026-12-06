package services

import (
	"NEXUS/models"
	"fmt"
	"strings"
)

func DeleteTask(tasks []models.Task, id int) ([]models.Task, error) {
	for i, t := range tasks {
		if t.ID == id {
			return append(tasks[:i], tasks[i+1:]...), nil

		}
	}
	return tasks, fmt.Errorf("task %d: %w", id, ErrTaskNotFound)

}
func CheckLimit(tasks []models.Task, dailyLimit int) error {

	if len(tasks) >= dailyLimit {
		return ErrLimitReached
	} else {
		return nil
	}
}

func CreateTask(tasks []models.Task, title string, priority string, dailyLimit int, id int) ([]models.Task, error) {
	newTask := models.Task{ID: id, Title: title, Status: "pending", Priority: priority}
	return append(tasks, newTask), nil

}

func MarkTaskDone(tasks []models.Task, id int) error {

	for i := range tasks {
		if tasks[i].ID == id {
			if tasks[i].Status == "done" {
				return ErrAlreadyDone
			} else {
				tasks[i].MarkDone()
				return nil
			}
		}
	}

	return fmt.Errorf("No task found with that ID %d", id)

}
func ValidatePriority(p string)error{
	if p=="low"||p=="medium"||p=="high"{
		return nil
	}
	return ErrInvalidPriority
}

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

	return fmt.Errorf("task %d %w", id, ErrTaskNotFound)
}
