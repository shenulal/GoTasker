package task

import (
	"context"
	"log"
	"time"
)

// Service defines the interface for task business logic
type Service interface {
	CreateTask(ctx context.Context, req *CreateTaskRequest) (*Task, error)
	GetTask(ctx context.Context, id string) (*Task, error)
	GetAllTasks(ctx context.Context) ([]*Task, error)
	UpdateTask(ctx context.Context, id string, req *UpdateTaskRequest) (*Task, error)
	DeleteTask(ctx context.Context, id string) error
}

// TaskService implements the Service interface
type TaskService struct {
	repo            Repository
	reminderManager *ReminderManager
}

// NewTaskService creates a new task service
func NewTaskService(repo Repository, reminderManager *ReminderManager) *TaskService {
	return &TaskService{
		repo:            repo,
		reminderManager: reminderManager,
	}
}

// CreateTask creates a new task
func (s *TaskService) CreateTask(ctx context.Context, req *CreateTaskRequest) (*Task, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Create task entity
	task := &Task{
		Title:       req.Title,
		Description: req.Description,
		DueTime:     req.DueTime,
	}

	// Save to database
	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}

	// Schedule reminder if due time is in the future
	if task.DueTime.After(time.Now()) {
		s.reminderManager.ScheduleReminder(task)
		log.Printf("Scheduled reminder for task %s at %s", task.ID, task.DueTime.Format(time.RFC3339))
	}

	return task, nil
}

// GetTask retrieves a task by ID
func (s *TaskService) GetTask(ctx context.Context, id string) (*Task, error) {
	if id == "" {
		return nil, ErrInvalidTaskID
	}

	return s.repo.GetByID(ctx, id)
}

// GetAllTasks retrieves all tasks
func (s *TaskService) GetAllTasks(ctx context.Context) ([]*Task, error) {
	return s.repo.GetAll(ctx)
}

// UpdateTask updates an existing task
func (s *TaskService) UpdateTask(ctx context.Context, id string, req *UpdateTaskRequest) (*Task, error) {
	if id == "" {
		return nil, ErrInvalidTaskID
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Get existing task
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.DueTime != nil {
		task.DueTime = *req.DueTime
		// Reschedule reminder if due time changed and is in the future
		if task.DueTime.After(time.Now()) {
			s.reminderManager.ScheduleReminder(task)
			log.Printf("Rescheduled reminder for task %s at %s", task.ID, task.DueTime.Format(time.RFC3339))
		}
	}
	if req.Status != nil {
		task.Status = *req.Status
	}

	// Save updates
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

// DeleteTask deletes a task
func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	if id == "" {
		return ErrInvalidTaskID
	}

	return s.repo.Delete(ctx, id)
}

