package main

import (
	"fmt"
)

func fulli() {
	shopping := []string{"milk"}
	shopping = append(shopping, "eggs")
	shopping = append(shopping, "bread")

	for i, shoppings := range shopping {
		fmt.Println(i+1, shoppings)
	}
}
