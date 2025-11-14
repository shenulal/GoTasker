package task

import "errors"

var (
	// ErrTaskNotFound is returned when a task is not found
	ErrTaskNotFound = errors.New("task not found")

	// ErrInvalidTitle is returned when the title is invalid
	ErrInvalidTitle = errors.New("title cannot be empty")

	// ErrInvalidDueTime is returned when the due time is invalid
	ErrInvalidDueTime = errors.New("due time cannot be zero")

	// ErrInvalidStatus is returned when the status is invalid
	ErrInvalidStatus = errors.New("invalid status")

	// ErrInvalidTaskID is returned when the task ID is invalid
	ErrInvalidTaskID = errors.New("invalid task ID")
)

