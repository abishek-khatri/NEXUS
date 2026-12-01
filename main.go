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

	isRunning := true
	totalTasks := 0
	status := "Online"

	reader := bufio.NewReader(os.Stdin)

	// NEXUS startup screen

	fmt.Println("===============================")
	fmt.Println("         ", appName)
	fmt.Println("   PERSONAL COMMAND CENTER")
	fmt.Println("===============================")

	fmt.Println("Is Running:", isRunning)
	fmt.Println("Total Tasks:", totalTasks)
	fmt.Println("Status:", status)
	fmt.Println("Version:", version)

	fmt.Println("===============================")

	// Get username

	fmt.Print("\nEnter your name: ")

	inputName, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Error reading name:", err)
		return
	}

	username := strings.TrimSpace(inputName)

	// Get daily task limit

	fmt.Print("\nEnter your daily limit: ")

	inputLimit, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Error reading task limit:", err)
		return
	}

	inputLimit = strings.TrimSpace(inputLimit)

	limit, err := strconv.Atoi(inputLimit)

	if err != nil || limit < 0 {
		fmt.Println("Invalid task limit. Please enter a non-negative number.")
		return
	}

	fmt.Println("\nWelcome to NEXUS,", username)
	fmt.Println("Your daily task limit is:", limit)
	fmt.Println("========== NEXUS IS READY ==========")

	// Main Application Loop

	for {

		fmt.Println("\n================================")
		fmt.Println("          NEXUS MENU")
		fmt.Println("================================")

		fmt.Println("1. View system status")
		fmt.Println("2. View task summary")
		fmt.Println("3. Exit")
		fmt.Println("4. View daily capacity")

		fmt.Print("\nEnter your choice (1-4): ")

		choice, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("Error reading choice:", err)
			return
		}

		choice = strings.TrimSpace(choice)

		switch choice {

		case "1":

			fmt.Println("\n========== SYSTEM STATUS ==========")

			fmt.Println("Application:", appName)
			fmt.Println("Is Running:", isRunning)
			fmt.Println("Total Tasks:", totalTasks)
			fmt.Println("Status:", status)
			fmt.Println("Version:", version)

		case "2":

			fmt.Println("\n========== TASK SUMMARY ==========")

			fmt.Println("Total Tasks:", totalTasks)
			fmt.Println("Daily Task Limit:", limit)
			fmt.Println("Remaining Tasks:", limit-totalTasks)

		case "3":

			fmt.Println("\nShutting down NEXUS...")

			isRunning = false

			fmt.Println("Goodbye,", username)
			return

		case "4":

			remainingCapacity := limit - totalTasks

			fmt.Println("\n========== DAILY CAPACITY ==========")

			fmt.Println("Daily Limit:", limit)
			fmt.Println("Tasks Created:", totalTasks)
			fmt.Println("Remaining Capacity:", remainingCapacity)

			if remainingCapacity == 0 {
				fmt.Println("You have reached your daily task limit!")
			} else {
				fmt.Println("You can create", remainingCapacity, "more tasks.")
			}

		default:

			fmt.Println("\nInvalid choice. Please try again.")

		}
	}
}
