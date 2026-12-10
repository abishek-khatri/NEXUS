package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"NEXUS/models"
	"NEXUS/services"
	"NEXUS/storage"
)

func main() {
	const appName = "NEXUS"
	const version = "1.0.0"

	status := "Online"
	reader := bufio.NewReader(os.Stdin)

	// 1. Display welcome screen.
	showWelcome(appName, version)

	// 2. Get username.
	username, err := getUsername(reader)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// 3. Get daily task limit.
	dailyLimit, err := getDailyLimit(reader)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	showTaskGreeting(username, dailyLimit)

	// 4. Get database URL from environment variable.
	dbURL := os.Getenv("DATABASE_URL")

	if dbURL == "" {
		fmt.Println("Error: DATABASE_URL environment variable is not set.")
		return
	}

	// 5. Connect to PostgreSQL.
	db, err := storage.OpenDB(dbURL)
	if err != nil {
		fmt.Println("Error: could not connect to database:", err)
		return
	}
	defer db.Close()

	fmt.Println("Connected to PostgreSQL successfully!")

	// 6. Main application loop.
	for {
		showMenu()

		choice, err := getChoice(reader)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		switch choice {

		// 1. View system status.
		case "1":
			tasks, err := storage.ListTasks(db)
			if err != nil {
				fmt.Println("Error retrieving tasks:", err)
				break
			}

			showSystemStatus(appName, version, status, len(tasks))

		// 2. View task summary.
		case "2":
			tasks, err := storage.ListTasks(db)
			if err != nil {
				fmt.Println("Error retrieving tasks:", err)
				break
			}

			pending, err := storage.CountPending(db)
			if err != nil {
				fmt.Println("Error counting pending tasks:", err)
				break
			}

			showTaskSummary(len(tasks), pending, dailyLimit)

		// 3. View daily capacity.
		case "3":
			pending, err := storage.CountPending(db)
			if err != nil {
				fmt.Println("Error counting pending tasks:", err)
				break
			}

			showDailyCapacity(pending, dailyLimit)

		// 4. Create a task.
		case "4":
			pending, err := storage.CountPending(db)
			if err != nil {
				fmt.Println("Error counting pending tasks:", err)
				break
			}

			err = services.CheckLimit(pending, dailyLimit)
			if err != nil {
				fmt.Println("Error:", err)
				break
			}

			title, err := getTaskTitle(reader, "Enter task title: ")
			if err != nil {
				fmt.Println("Error:", err)
				break
			}

			priority, err := getPriority(reader)
			if err != nil {
				fmt.Println("Error:", err)
				break
			}

			err = services.ValidatePriority(priority)
			if err != nil {
				fmt.Println("Error:", err)
				break
			}

			_, err = storage.InsertTask(db, title, priority)
			if err != nil {
				fmt.Println("Error creating task:", err)
				break
			}

			fmt.Println("Task created successfully!")

		// 5. View all tasks.
		case "5":
			tasks, err := storage.ListTasks(db)
			if err != nil {
				fmt.Println("Error retrieving tasks:", err)
				break
			}

			viewTasks(tasks)

		// 6. Delete a task.
		case "6":
			id, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("Invalid input:", err)
				break
			}

			err = storage.DeleteTask(db, id)
			if err != nil {
				if errors.Is(err, storage.ErrNotFound) {
					fmt.Println("No task with that ID. Choose option 5 to see the IDs.")
				} else {
					fmt.Println("Error deleting task:", err)
				}
				break
			}

			fmt.Println("Task deleted successfully!")

		// 7. Search tasks.
		case "7":
			keyword, err := getTaskTitle(reader, "Search keyword: ")
			if err != nil {
				fmt.Println("Invalid keyword:", err)
				break
			}

			matches, err := storage.SearchTasks(db, keyword)
			if err != nil {
				fmt.Println("Error searching tasks:", err)
				break
			}

			if len(matches) == 0 {
				fmt.Println("No matching tasks.")
				break
			}

			viewTasks(matches)

		// 8. Mark a task as done.
		case "8":
			id, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("Invalid input:", err)
				break
			}

			task, err := storage.GetTask(db, id)
			if err != nil {
				if errors.Is(err, storage.ErrNotFound) {
					fmt.Println("No task with that ID.")
				} else {
					fmt.Println("Error retrieving task:", err)
				}
				break
			}

			err = services.CheckCanMarkDone(task)
			if err != nil {
				fmt.Println("Error:", err)
				break
			}

			err = storage.UpdateStatus(db, id, models.StatusDone)
			if err != nil {
				fmt.Println("Error updating task:", err)
				break
			}

			fmt.Println("Task marked as done!")

		// 9. Update a task title.
		case "9":
			id, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("Invalid input:", err)
				break
			}

			newTitle, err := getTaskTitle(reader, "Enter the new title: ")
			if err != nil {
				fmt.Println("Error:", err)
				break
			}

			// Check whether the task exists.
			_, err = storage.GetTask(db, id)
			if err != nil {
				if errors.Is(err, storage.ErrNotFound) {
					fmt.Println("No task with that ID.")
				} else {
					fmt.Println("Error retrieving task:", err)
				}
				break
			}

			err = storage.UpdateTitle(db, id, newTitle)
			if err != nil {
				fmt.Println("Error updating task:", err)
				break
			}

			fmt.Println("Task updated successfully!")

		// 10. Exit.
		case "10":
			fmt.Println("Shutting down NEXUS...")
			fmt.Println("Goodbye,", username)
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}

// Display welcome screen.
func showWelcome(appName string, version string) {
	fmt.Println("===============================")
	fmt.Println("         ", appName)
	fmt.Println("   PERSONAL COMMAND CENTER")
	fmt.Println("===============================")
	fmt.Println("Version:", version)
	fmt.Println("===============================")
}

// Get username.
func getUsername(reader *bufio.Reader) (string, error) {
	fmt.Print("Enter your name: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(input), nil
}

// Get daily task limit.
func getDailyLimit(reader *bufio.Reader) (int, error) {
	fmt.Print("Enter your daily task limit: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	limit, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		return 0, fmt.Errorf("please enter a valid number")
	}

	if limit < 0 {
		return 0, fmt.Errorf("task limit cannot be negative")
	}

	return limit, nil
}

// Display menu.
func showMenu() {
	fmt.Println("\n========== NEXUS MENU ==========")
	fmt.Println("1. View system status")
	fmt.Println("2. View task summary")
	fmt.Println("3. View daily capacity")
	fmt.Println("4. Create a task")
	fmt.Println("5. View tasks")
	fmt.Println("6. Delete a task")
	fmt.Println("7. Search tasks")
	fmt.Println("8. Mark a task as done")
	fmt.Println("9. Update a task title")
	fmt.Println("10. Exit")
}

// Read menu choice.
func getChoice(reader *bufio.Reader) (string, error) {
	fmt.Print("Enter your choice: ")

	choice, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(choice), nil
}

// Display system status.
func showSystemStatus(appName string, version string, status string, total int) {
	fmt.Println("\n========== SYSTEM STATUS ==========")
	fmt.Println("Application:", appName)
	fmt.Println("Version:", version)
	fmt.Println("Status:", status)
	fmt.Println("Total tasks:", total)
}

// Display task summary.
func showTaskSummary(total int, pending int, dailyLimit int) {
	remaining := calculateRemaining(dailyLimit, pending)

	fmt.Println("\n========== TASK SUMMARY ==========")
	fmt.Println("Total tasks:", total)
	fmt.Println("Pending tasks:", pending)
	fmt.Println("Daily Limit:", dailyLimit)
	fmt.Println("Remaining tasks:", remaining)
}

// Display daily capacity.
func showDailyCapacity(pending int, dailyLimit int) {
	remaining := calculateRemaining(dailyLimit, pending)

	fmt.Println("\n========== DAILY CAPACITY ==========")
	fmt.Println("Daily Limit:", dailyLimit)
	fmt.Println("Pending tasks:", pending)
	fmt.Println("Remaining Capacity:", remaining)

	if remaining <= 0 {
		fmt.Println("You have reached your daily task limit!")
	} else {
		fmt.Println("You can create", remaining, "more tasks.")
	}
}

// Display greeting.
func showTaskGreeting(username string, dailyLimit int) {
	fmt.Println("Hello,", username)

	if dailyLimit == 0 {
		fmt.Println("You have not allocated any tasks for today.")
	} else if dailyLimit <= 5 {
		fmt.Println("You have a light workload today")
	} else {
		fmt.Println("You have a busy day ahead!")
	}
}

// Calculate remaining capacity.
func calculateRemaining(limit int, used int) int {
	return limit - used
}

// Display all tasks.
func viewTasks(tasks []models.Task) {
	if len(tasks) == 0 {
		fmt.Println("No tasks yet.")
		return
	}

	for _, t := range tasks {
		printTask(t)
	}
}

// Print one task on a single line.
func printTask(t models.Task) {
	fmt.Println("ID", t.ID, "["+t.Status+"]", "("+t.Priority+")", t.Title)
}

// Get a line of text (task title or keyword).
func getTaskTitle(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	input = strings.TrimSpace(input)

	if input == "" {
		return "", fmt.Errorf("input cannot be empty")
	}

	return input, nil
}

// Get a task ID from the user.
func getTaskNumber(reader *bufio.Reader) (int, error) {
	fmt.Print("Enter the task ID: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	number, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		return 0, fmt.Errorf("please enter a valid number")
	}

	return number, nil
}

// Read a priority.
func getPriority(reader *bufio.Reader) (string, error) {
	fmt.Print("Enter priority (low, medium, high): ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.ToLower(strings.TrimSpace(input)), nil
}
