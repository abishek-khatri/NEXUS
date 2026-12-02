package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	const appName = "NEXUS"
	const version = "1.0.0"

	tasks := []string{}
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
			title, err := getTaskTitle(reader, "")
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			tasks = createTask(tasks, title, dailyLimit)

		case "5":
			viewTasks(tasks)

		case "6":
			number, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("Invalid input. Enter a valid number.")
				break
			}
			tasks = deleteTask(tasks, number)

		case "7":
			keyword, err := getTaskTitle(reader, "Search Keyword:")
			if err != nil {
				fmt.Println("Invalid keyword:", err)
				break
			}
			searchTasks(tasks, keyword)

		case "8":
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

	username := strings.TrimSpace(input)

	return username, nil

}

// Get daily task limit

func getDailyLimit(reader *bufio.Reader) (int, error) {

	fmt.Print("Enter your daily task limit: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	input = strings.TrimSpace(input)

	limit, err := strconv.Atoi(input)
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
	fmt.Println("6. Delete Tasks")
	fmt.Println("7. Search Tasks")
	fmt.Println("8. Exit")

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

func showSystemStatus(appName string, version string, status string, tasks []string) {

	fmt.Println("\n========== SYSTEM STATUS ==========")
	fmt.Println("Application:", appName)
	fmt.Println("Version:", version)
	fmt.Println("Status:", status)
	fmt.Println("Total tasks:", len(tasks))

}

// Display task summary

func showTaskSummary(tasks []string, dailyLimit int) {

	remaining := calculateRemaining(dailyLimit, len(tasks))

	fmt.Println("\n========== TASK SUMMARY ==========")
	fmt.Println("Total tasks:", len(tasks))
	fmt.Println("Daily Limit:", dailyLimit)
	fmt.Println("Remaining tasks:", remaining)

}

// Display daily capacity

func showDailyCapacity(tasks []string, dailyLimit int) {

	remaining := calculateRemaining(dailyLimit, len(tasks))

	fmt.Println("\n========== DAILY CAPACITY ==========")
	fmt.Println("Daily Limit:", dailyLimit)
	fmt.Println("Tasks Created:", len(tasks))
	fmt.Println("Remaining Capacity:", remaining)

	if remaining == 0 {
		fmt.Println("You have reached your daily task limit!")
	} else {
		fmt.Println("You can create", remaining, "more tasks.")
	}

}

func showTaskGreeting(username string, dailyLimit int) {
	fmt.Println("Hello,", username)
	if dailyLimit == 0 {
		fmt.Println("You have not allocated any tasks for today.")
	} else if dailyLimit >= 1 && dailyLimit <= 5 {
		fmt.Println("You have a light workload today")
	} else {
		fmt.Println("You have a busy day ahead!")
	}
}

// Calculate remaining capacity

func calculateRemaining(limit int, total int) int {

	return limit - total

}

// Create a task and return the updated slice

func createTask(tasks []string, title string, dailyLimit int) []string {
	if len(tasks) >= dailyLimit {
		fmt.Println("Daily task limit reached!")
		return tasks
	}

	tasks = append(tasks, title)
	fmt.Println("Task created successfully!")
	return tasks
}

// Display all tasks

func viewTasks(tasks []string) {
	if len(tasks) == 0 {
		fmt.Println("No tasks yet.")
		return
	}

	for i, title := range tasks {
		fmt.Println(i+1, title)
	}
}

// Get task title

func getTaskTitle(reader *bufio.Reader, prompt string) (string, error) {

	fmt.Print(prompt)
	fmt.Print("please enter the task you want to add:")

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	input = strings.TrimSpace(input)

	if input == "" {
		return "", fmt.Errorf("task title cannot be empty")
	}

	return input, nil
}

func getTaskNumber(reader *bufio.Reader) (int, error) {
	fmt.Println("Enter the task number")
	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	input = strings.TrimSpace(input)
	number, err := strconv.Atoi(input)
	if err != nil {
		return 0, nil
	}
	return number, nil
}

func deleteTask(tasks []string, number int) []string {

	if number <= 0 || number > len(tasks) {
		fmt.Println("please enter a valid number")
		return tasks
	} else {
		index := number - 1

		tasks = append(tasks[:index], tasks[index+1:]...)

		fmt.Println("task deleted")

		return tasks

	}

}

func searchTasks(task []string, keyword string) {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	found := false

	for i, Task := range task {
		if strings.Contains(strings.ToLower(Task), keyword) {
			fmt.Printf("%d. %s\n", i+1, Task)
			found = true

		}
	}
	if !found {
		fmt.Println("No matching tasks")
	}
}
