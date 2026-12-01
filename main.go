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
	isrunning := true
	totaltasks := 0
	status := "Online"
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("===============================")
	fmt.Println("         ", appName)
	fmt.Println("   PERSONAL COMMAND CENTER      ")
	fmt.Println("===============================")

	fmt.Println("Is Running:", isrunning)
	fmt.Println("Total Tasks:", totaltasks)
	fmt.Println("Status:", status)
	fmt.Println("Version:", version)

	fmt.Println("===============================")

	fmt.Print("\n Enter your name :")
	input_name, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}
	username := strings.TrimSpace(input_name)

	fmt.Print("\nenter your daily limit:")
	input_limit, err1 := reader.ReadString('\n')
	if err1 != nil {
		fmt.Println("Error reading input:", err1)
		return
	}
	input := strings.TrimSpace(input_limit)
	limit, err := strconv.Atoi(input)
	if err != nil || limit < 0 {
		fmt.Println("Invalid task limit")
		return
	}

	fmt.Println("\n Welcome to NEXUS,", username)
	fmt.Println("your daily task limit is :", limit)
	fmt.Println("==========NEXUS IS READY============")

	// Main Application Loop
	for {

		fmt.Println("What would you like to do today?")
		fmt.Println("1. View system status")
		fmt.Println("2. View task summary")
		fmt.Println("3. EXIT")

		fmt.Print("Enter a choice (1-3): ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Println("=======================System Status:==================================")
			fmt.Println("Is Running:", isrunning)
			fmt.Println("Total Tasks:", totaltasks)
			fmt.Println("Status:", status)
			fmt.Println("Version:", version)

		case "2":
			fmt.Println("\n---TASK SUMMARY---")
			fmt.Println("total task :", totaltasks)
			fmt.Println("your task limit", limit)
			fmt.Println("your remaining task:", limit-totaltasks)

		case "3":
			fmt.Println("\n shutting down the NEXUS...")
			isrunning = false
			fmt.Println("Goodbye", username)
			return

		default:
			fmt.Println("\n Invalid choice , please enter again")
		}
	}
}
