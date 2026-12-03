package main

import (
	"bufio"
	"github.com/stretchr/testify/assert"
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

func TestUpdateTask(t *testing.T) {
	type testCase struct {
		Name string

		Reader *bufio.Reader
		Tasks  []Task
		Id     int

		ExpectedSlice []Task
		ExpectedError error
	}

	validate := func(t *testing.T, tc *testCase) {
		t.Run(tc.Name, func(t *testing.T) {
			actualSlice, actualError := updateTask(tc.Reader, tc.Tasks, tc.Id)

			assert.Equal(t, tc.ExpectedSlice, actualSlice)
			assert.Equal(t, tc.ExpectedError, actualError)
		})
	}

	validate(t, &testCase{})
	validate(t, &testCase{})
}
