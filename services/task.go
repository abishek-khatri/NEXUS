package services

import (
	"NEXUS/models"
	"fmt"
)

func DeleteTask(tasks []models.Task, id int) ([]models.Task, error) {
	for i, t := range tasks {
		if t.ID == id {
			return append(tasks[:i], tasks[i+1:]...), nil

		}
	}
	return tasks, fmt.Errorf("no task found with ID %d", id)

}
