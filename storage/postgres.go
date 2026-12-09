package storage

import (
	"NEXUS/models"
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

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
	result, err := db.Exec("DELETE FROM books WHERE id = $1", id)
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrTaskNotFound
	}
	return nil
}
