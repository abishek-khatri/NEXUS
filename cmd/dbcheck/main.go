package main

import (
	"fmt"
	"os"

	"NEXUS/storage"
)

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

	tasks, err := storage.InsertTask(db, "task from Go", "low")
	if err != nil {
		fmt.Println("Error: couldnt insert into the task", err)
		return
	} else {
		fmt.Println("Inserted task with ID:%d", tasks.ID)
	}

	tasks, err := storage.ListTasks(db)
	if err != nil {
		fmt.Println("Error: could not list tasks:", err)
		return
	}

	for _, t := range tasks {
		fmt.Println("ID", t.ID, "["+t.Status+"]", "("+t.Priority+")", t.Title)
	}
}
