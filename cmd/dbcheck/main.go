package main

import (
	"errors"
	"fmt"
	"os"

	"NEXUS/models"
	"NEXUS/storage"
)

// printTask prints one task on a single line.
func printTask(t models.Task) {
	fmt.Println("ID", t.ID, "["+t.Status+"]", "("+t.Priority+")", t.Title)
}

func main() {
	url := os.Getenv("NEXUS_DB_URL")
	if url == "" {
		fmt.Println("Error: set the NEXUS_DB_URL environment variable first")
		return
	}

	db, err := storage.OpenDB(url)
	if err != nil {
		fmt.Println("Error: could not connect:", err)
		return
	}
	defer db.Close()

	fmt.Println("Connected to PostgreSQL.")

	// 1. Insert a temporary task

	id, err := storage.InsertTask(db, "temp task", "low")
	if err != nil {
		fmt.Println("Error: could not insert task:", err)
		return
	}
	fmt.Printf("Inserted task with ID: %d\n", id)

	// 2. Update its status

	err = storage.UpdateStatus(db, id, "done")
	if err != nil {
		fmt.Println("Error: could not update status:", err)
		return
	}
	fmt.Println("Status updated.")

	// 3. Update its title

	err = storage.UpdateTitle(db, id, "renamed temp task")
	if err != nil {
		fmt.Println("Error: could not update title:", err)
		return
	}
	fmt.Println("Title updated.")

	// 4. Search (upper case on purpose, to test ILIKE)

	matches, err := storage.SearchTasks(db, "RENAMED")
	if err != nil {
		fmt.Println("Error: could not search tasks:", err)
		return
	}
	fmt.Println("Search found", len(matches), "task(s):")
	for _, t := range matches {
		printTask(t)
	}

	// 5. Count pending tasks

	pending, err := storage.CountPending(db)
	if err != nil {
		fmt.Println("Error: could not count pending tasks:", err)
		return
	}
	fmt.Println("Pending tasks:", pending)

	// 6. Delete the temporary task

	err = storage.DeleteTask(db, id)
	if err != nil {
		fmt.Println("Error: could not delete task:", err)
		return
	}
	fmt.Println("Deleted.")

	// 7. Delete it again: this must report "not found"

	err = storage.DeleteTask(db, id)
	if errors.Is(err, storage.ErrNotFound) {
		fmt.Println("Not found, as expected.")
	} else {
		fmt.Println("Unexpected result:", err)
	}

	// 8. List everything: only the original tasks should remain

	tasks, err := storage.ListTasks(db)
	if err != nil {
		fmt.Println("Error: could not list tasks:", err)
		return
	}
	fmt.Println("All tasks:")
	for _, t := range tasks {
		printTask(t)
	}
}
