package storage

import (
	"NEXUS/models"
	"database/sql"

	"errors"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// ErrNotFound is returned when no task matches the given ID.
var ErrNotFound = errors.New("task not found")

func OpenDB(url string) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil

}

func ListTasks(db *sql.DB) ([]models.Task, error) {
	rows, err := db.Query("SELECT id,title,status,priority FROM tasks ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := []models.Task{}

	for rows.Next() {
		var t models.Task
		err := rows.Scan(&t.ID, &t.Title, &t.Status, &t.Priority)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)

	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func InsertTask(db *sql.DB, title string, priority string) (int, error) {
	var id int

	err := db.QueryRow("INSERT INTO tasks(title,priority) VALUES($1,$2)  RETURNING id", title, priority).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func DeleteTask(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
func GetTask(db *sql.DB, id int) (models.Task, error) {
	var t models.Task
	err := db.QueryRow("SELECT id, title, status, priority FROM tasks WHERE id = $1", id).Scan(&t.ID, &t.Title, &t.Status, &t.Priority)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Task{}, ErrNotFound
	}
	if err != nil {
		return models.Task{}, err
	}
	return t, nil
}

func UpdateTitle(db *sql.DB, id int, title string) error {
	result, err := db.Exec("UPDATE tasks SET title = $1 WHERE id = $2", title, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
func UpdateStatus(db *sql.DB, id int, status string) error {
	result, err := db.Exec("UPDATE tasks SET status = $1 WHERE id = $2", status, id)
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrNotFound
	}

	return nil
}

// SearchTasks returns the tasks whose title contains the keyword, ignoring case.
func SearchTasks(db *sql.DB, keyword string) ([]models.Task, error) {
	pattern := "%" + keyword + "%"

	rows, err := db.Query(
		"SELECT id, title, status, priority FROM tasks WHERE title ILIKE $1 ORDER BY id",
		pattern,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []models.Task{}

	for rows.Next() {
		var t models.Task

		err := rows.Scan(&t.ID, &t.Title, &t.Status, &t.Priority)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, t)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// CountPending returns how many tasks are still pending.
func CountPending(db *sql.DB) (int, error) {
	var count int

	err := db.QueryRow("SELECT COUNT(*) FROM tasks WHERE status = $1", models.StatusPending).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
