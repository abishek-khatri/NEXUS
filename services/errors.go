package services

import "errors"

var (
	ErrInvalidPriority=errors.New("the priority should be high,medium,low ")
	ErrTaskNotFound = errors.New("Task not found")
	ErrLimitReached = errors.New("daily task limit reached")
	ErrAlreadyDone  = errors.New("task is already done")
	ErrEmptyTitle   = errors.New("task title cannot be empty")
)
