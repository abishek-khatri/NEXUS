package services

import "errors"

var (
	ErrTaskNotFound = errors.New("Task not found")
	ErrLimitReached = errors.New("daily task limit reached")
	ErrAlreadyDone  = errors.New("task is already done")
	ErrEmptyTitle   = errors.New("task title cannot be empty")
)
