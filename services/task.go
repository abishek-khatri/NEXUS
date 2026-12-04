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
	return tasks, fmt.Errorf("no task found with ID %d", id)

}

func CreateTask(tasks []models.Task, title string, priority string, dailyLimit int, id int) ([]models.Task, error) {

	if len(tasks) >= dailyLimit {
		return tasks, fmt.Errorf("daily limit reached")
	}
	newTask := models.Task{ID: id, Title: title, Status: "pending", Priority: priority}
	return append(tasks, newTask), nil

}

func MarkTaskDone(tasks []models.Task, id int) error {

	for i := range tasks {
		if tasks[i].ID == id {
			if tasks[i].Status == "done" {
				return fmt.Errorf("The task %d already done.", id)
			} else {
				tasks[i].MarkDone()
				return nil
			}
		}
	}

	return fmt.Errorf("No task found with that ID %d", id)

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
		return fmt.Errorf("task title cannot be empty")
	}
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Rename(newTitle)
			return nil
		}
	}

	return fmt.Errorf("no task found with ID %d", id)
}
