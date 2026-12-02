package main

import (
	"testing"
)

func TestFulli(t *testing.T) {
	type testCase struct {
		Name string
	}

	validate := func(t *testing.T, tc *testCase) {
		t.Run(tc.Name, func(t *testing.T) {
			fulli()
		})
	}

	validate(t, &testCase{})
}
