package storage

import (
	"encoding/json"
	"errors"
	"os"

	"NEXUS/models"
)

// Save writes the tasks to a JSON file.
func Save(path string, tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// Load reads the tasks from a JSON file.
// A missing file is not an error: it just means there are no tasks yet.
func Load(path string) ([]models.Task, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []models.Task{}, nil
	}
	if err != nil {
		return nil, err
	}

	var tasks []models.Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}
