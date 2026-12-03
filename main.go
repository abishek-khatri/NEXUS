package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Task struct {
	ID       int
	Title    string
	Status   string
	Priority string
}

func (t *Task) MarkDone() {
	t.Status = "done"
}
func (t *Task) Rename(newTitle string) {
	t.Title = newTitle
}

func main() {

	const appName = "NEXUS"
	const version = "1.0.0"

	tasks := []Task{}
	nextID := 1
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
			title, err := getTaskTitle(reader, "Enter task title: ")
			if err != nil {
				fmt.Println("Error:", err)
				break
			}
			priority, err := getPriority(reader)
			if err != nil {
				fmt.Println(err)
				break
			}
			before := len(tasks)
			tasks = createTask(tasks, title, priority, dailyLimit, nextID)
			if len(tasks) > before {
				nextID++
			}

		case "5":
			viewTasks(tasks)

		case "6":
			id, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("Invalid input. Enter a valid number.")
				break
			}
			tasks = deleteTask(tasks, id)

		case "7":
			keyword, err := getTaskTitle(reader, "Search keyword: ")
			if err != nil {
				fmt.Println("Invalid keyword:", err)
				break
			}
			searchTasks(tasks, keyword)

		case "8":
			id, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("please enter a valid id")
			}
			markTaskDone(tasks, id)

		case "9":
			id, err := getTaskNumber(reader)
			if err != nil {
				fmt.Println("please enter a valid id")
				break
			}
			tasks, err = updateTask(reader, tasks, id)
			if err != nil {
				fmt.Println(err)
				break
			}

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
	fmt.Println("6. Delete a task")
	fmt.Println("7. Search tasks")
	fmt.Println("8. Mark a task as done")
	fmt.Println("9. Update Task")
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

func showSystemStatus(appName string, version string, status string, tasks []Task) {

	fmt.Println("\n========== SYSTEM STATUS ==========")
	fmt.Println("Application:", appName)
	fmt.Println("Version:", version)
	fmt.Println("Status:", status)
	fmt.Println("Total tasks:", len(tasks))

}

// Display task summary

func showTaskSummary(tasks []Task, dailyLimit int) {

	remaining := calculateRemaining(dailyLimit, len(tasks))

	fmt.Println("\n========== TASK SUMMARY ==========")
	fmt.Println("Total tasks:", len(tasks))
	fmt.Println("Daily Limit:", dailyLimit)
	fmt.Println("Remaining tasks:", remaining)

}

// Display daily capacity

func showDailyCapacity(tasks []Task, dailyLimit int) {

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

func createTask(reader *bufio.Reader, tasks []Task, title string, priority string, dailyLimit int, id int) []Task {
	if len(tasks) >= dailyLimit {
		fmt.Println("Daily task limit reached!")
		return tasks
	}
	priority, err := getPriority(reader)
	if err != nil {
		fmt.Println(err)
		return tasks
	}
	newTask := Task{ID: id, Title: title, Status: "pending", Priority: priority}
	tasks = append(tasks, newTask)

	fmt.Println("Task created successfully!")
	return tasks
}

// Display all tasks

func viewTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("No tasks yet.")
		return
	}

	for _, t := range tasks {
		fmt.Println("ID", t.ID, "["+t.Status+"]", t.Title)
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

// Delete the task with the given ID

func deleteTask(tasks []Task, id int) []Task {

	for i, t := range tasks {
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			fmt.Println("Task deleted.")
			return tasks
		}
	}

	fmt.Println("No task found with that ID.")
	return tasks
}

// Search tasks by keyword (case-insensitive)

func searchTasks(tasks []Task, keyword string) {

	keyword = strings.ToLower(strings.TrimSpace(keyword))
	found := false

	for _, t := range tasks {
		if strings.Contains(strings.ToLower(t.Title), keyword) {
			fmt.Println("ID", t.ID, "["+t.Status+"]", t.Title)
			found = true
		}
	}

	if !found {
		fmt.Println("No matching tasks.")
	}
}

func markTaskDone(tasks []Task, id int) {
	found := false

	for i := range tasks {
		if tasks[i].ID == id {
			found = true

			if tasks[i].Status == "done" {
				fmt.Println("the task is already done")
			} else {
				tasks[i].MarkDone()
				fmt.Println("task marked as done")
			}
		}
	}

	if found == false {
		fmt.Println("the id you have entered doesnt exist")
	}
}
func updateTask(reader *bufio.Reader, tasks []Task, id int) ([]Task, error) {
	found := false

	for i := range tasks {
		if tasks[i].ID == id {
			found = true
			fmt.Println("please enter teh updated task you want to enter :")
			input, err := reader.ReadString('\n')
			if err != nil {
				return tasks, err
			}
			input = strings.TrimSpace(input)
			if input == "" {
				return tasks, fmt.Errorf("task title cannot be empty")
			}
			tasks[i].Title = input
			fmt.Println("Task updated successfully!")
			return tasks, nil
		}
	}
	if found == false {
		fmt.Println("the id you have entered doesnt exist")
	}
	return tasks, nil
}

func getPriority(reader *bufio.Reader) (string, error) {
	fmt.Println("please enter the priority in high,medium,low")
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("please enter a valid priority")
		return "", err
	}
	input = strings.TrimSpace(strings.ToLower(input))

	if input == "low" || input == "medium" || input == "high" {
		return input, nil
	} else {
		return "", fmt.Errorf("invalid priority: please enter high, medium, or low")
	}
}
