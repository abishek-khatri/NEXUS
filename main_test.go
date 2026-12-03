package main

import (
	"testing"
)

func TestTaskMarkDone(t *testing.T) {
	type testCase struct {
		Name string

		Task *Task
	}

	validate := func(t *testing.T, tc *testCase) {
		t.Run(tc.Name, func(t *testing.T) {
			tc.Task.MarkDone()
		})
	}

	validate(t, &testCase{})
}

func TestMarkTaskDone(t *testing.T) {
	type testCase struct {
		Name string

		Tasks []Task
		Id    int
	}

	validate := func(t *testing.T, tc *testCase) {
		t.Run(tc.Name, func(t *testing.T) {
			markTaskDone(tc.Tasks, tc.Id)
		})
	}

	validate(t, &testCase{})
}
