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
	if err != nil {
		fmt.Println("Error converting to integer:", err)
		return
	}

	fmt.Println("\n Welcome to NEXUS,", username)
	fmt.Println("your daily task limit is :", limit)
	fmt.Println("NEXUS IS READY")

}
