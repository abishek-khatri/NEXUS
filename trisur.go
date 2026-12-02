package main

import "fmt"

func fulli() {
	type note struct {
		Text string
		Done bool
	}
	notes := []note{{Text: "call  mom", Done: false}}
	notes[0].Done = true
	fmt.Println(notes[0])
}
