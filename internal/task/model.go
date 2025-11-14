package task

import (
	"time"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	StatusPending   TaskStatus = "pending"
	StatusCompleted TaskStatus = "completed"
)

// Task represents a task entity
type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueTime     time.Time  `json:"due_time"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateTaskRequest represents the request body for creating a task
type CreateTaskRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DueTime     time.Time `json:"due_time"`
}

// UpdateTaskRequest represents the request body for updating a task
type UpdateTaskRequest struct {
	Title       *string     `json:"title,omitempty"`
	Description *string     `json:"description,omitempty"`
	DueTime     *time.Time  `json:"due_time,omitempty"`
	Status      *TaskStatus `json:"status,omitempty"`
}

// Validate validates the CreateTaskRequest
func (r *CreateTaskRequest) Validate() error {
	if r.Title == "" {
		return ErrInvalidTitle
	}
	if r.DueTime.IsZero() {
		return ErrInvalidDueTime
	}
	return nil
}

// Validate validates the UpdateTaskRequest
func (r *UpdateTaskRequest) Validate() error {
	if r.Title != nil && *r.Title == "" {
		return ErrInvalidTitle
	}
	if r.DueTime != nil && r.DueTime.IsZero() {
		return ErrInvalidDueTime
	}
	if r.Status != nil && *r.Status != StatusPending && *r.Status != StatusCompleted {
		return ErrInvalidStatus
	}
	return nil
}

