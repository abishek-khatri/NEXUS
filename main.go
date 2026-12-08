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
	const dataFile = "tasks.json"

	status := "Online"

	reader := bufio.NewReader(os.Stdin)

	showWelcome(appName, version)

	username, err := getUsername(reader)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	dailyLimit, err := getDailyLimit(reader)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	showTaskGreeting(username, dailyLimit)

	// Load saved tasks from the file

	tasks, err := storage.Load(dataFile)
	if err != nil {
		fmt.Println("Error: could not load tasks:", err)
		return
	}
	nextID := nextTaskID(tasks)

	// Main application loop

	for {

		showMenu()

		choice, err := getChoice(reader)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		switch choice {

		case "1":
			showSystemStatus(appName, version, status, tasks)

		case "2":
			showTaskSummary(tasks, dailyLimit)

		case "3":
			showDailyCapacity(tasks, dailyLimit)

		case "4":
			err := services.CheckLimit(tasks, dailyLimit)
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

			tasks, err = services.CreateTask(tasks, title, priority, dailyLimit, nextID)
			if err != nil {
				fmt.Println("Error:", err)
				break
			}
			nextID++
			fmt.Println("Task created successfully!")
			saveTasks(dataFile, tasks)

		case "5":
			viewTasks(tasks)

		case "6":
			id, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("Invalid input. Enter a valid number.")
				break
			}

			tasks, err = services.DeleteTask(tasks, id)
			if err != nil {
				if errors.Is(err, services.ErrTaskNotFound) {
					fmt.Println("No task with that ID. Choose option 5 to see the IDs.")
				} else {
					fmt.Println("Error:", err)
				}
				break
			}
			fmt.Println("Task deleted.")
			saveTasks(dataFile, tasks)

		case "7":
			keyword, err := getTaskTitle(reader, "Search keyword: ")
			if err != nil {
				fmt.Println("Invalid keyword:", err)
				break
			}

			matches := services.SearchTasks(tasks, keyword)
			if len(matches) == 0 {
				fmt.Println("No matching tasks.")
				break
			}
			for _, t := range matches {
				printTask(t)
			}

		case "8":
			id, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("Invalid input. Enter a valid number.")
				break
			}

			err = services.MarkTaskDone(tasks, id)
			if err != nil {
				fmt.Println("Error:", err)
				break
			}
			fmt.Println("Task marked as done.")
			saveTasks(dataFile, tasks)

		case "9":
			id, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("Invalid input. Enter a valid number.")
				break
			}

			newTitle, err := getTaskTitle(reader, "Enter the new title: ")
			if err != nil {
				fmt.Println("Error:", err)
				break
			}

			err = services.RenameTasks(tasks, id, newTitle)
			if err != nil {
				fmt.Println("Error:", err)
				break
			}
			fmt.Println("Task updated successfully!")
			saveTasks(dataFile, tasks)

		case "10":
			fmt.Println("Shutting down NEXUS...")
			fmt.Println("Goodbye,", username)
			return

		default:
			fmt.Println("Invalid choice. Try again.")

		}
	}
}

// Display welcome screen

func showWelcome(appName string, version string) {

	fmt.Println("===============================")
	fmt.Println("         ", appName)
	fmt.Println("   PERSONAL COMMAND CENTER")
	fmt.Println("===============================")
	fmt.Println("Version:", version)
	fmt.Println("===============================")

}

// Get username

func getUsername(reader *bufio.Reader) (string, error) {

	fmt.Print("Enter your name: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(input), nil

}

// Get daily task limit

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

// Display menu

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

// Read menu choice

func getChoice(reader *bufio.Reader) (string, error) {

	fmt.Print("Enter your choice: ")

	choice, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(choice), nil

}

// Display system status

func showSystemStatus(appName string, version string, status string, tasks []models.Task) {

	fmt.Println("\n========== SYSTEM STATUS ==========")
	fmt.Println("Application:", appName)
	fmt.Println("Version:", version)
	fmt.Println("Status:", status)
	fmt.Println("Total tasks:", len(tasks))

}

// Display task summary

func showTaskSummary(tasks []models.Task, dailyLimit int) {

	pending := services.CountPending(tasks)
	remaining := calculateRemaining(dailyLimit, pending)

	fmt.Println("\n========== TASK SUMMARY ==========")
	fmt.Println("Total tasks:", len(tasks))
	fmt.Println("Pending tasks:", pending)
	fmt.Println("Daily Limit:", dailyLimit)
	fmt.Println("Remaining tasks:", remaining)

}

// Display daily capacity

func showDailyCapacity(tasks []models.Task, dailyLimit int) {

	pending := services.CountPending(tasks)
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

// Calculate remaining capacity

func calculateRemaining(limit int, used int) int {

	return limit - used

}

// Display all tasks

func viewTasks(tasks []models.Task) {

	if len(tasks) == 0 {
		fmt.Println("No tasks yet.")
		return
	}

	for _, t := range tasks {
		printTask(t)
	}

}

// Print one task on a single line

func printTask(t models.Task) {

	fmt.Println("ID", t.ID, "["+t.Status+"]", "("+t.Priority+")", t.Title)

}

// Work out the next free ID: one more than the highest ID in use

func nextTaskID(tasks []models.Task) int {

	highest := 0

	for _, t := range tasks {
		if t.ID > highest {
			highest = t.ID
		}
	}

	return highest + 1

}

// Save tasks to the file; on failure print a warning and carry on

func saveTasks(path string, tasks []models.Task) {

	err := storage.Save(path, tasks)
	if err != nil {
		fmt.Println("Warning: could not save tasks:", err)
	}

}

// Get a line of text (task title or keyword)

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

// Get a task ID from the user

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

// Read a priority; the rule for valid values lives in services.ValidatePriority

func getPriority(reader *bufio.Reader) (string, error) {

	fmt.Print("Enter priority (low, medium, high): ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.ToLower(strings.TrimSpace(input)), nil

}
