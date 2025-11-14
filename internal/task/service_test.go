package task

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository is a mock implementation of Repository
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Create(ctx context.Context, task *Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *MockRepository) GetByID(ctx context.Context, id string) (*Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Task), args.Error(1)
}

func (m *MockRepository) GetAll(ctx context.Context) ([]*Task, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Task), args.Error(1)
}

func (m *MockRepository) Update(ctx context.Context, task *Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *MockRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestTaskService_CreateTask(t *testing.T) {
	tests := []struct {
		name        string
		request     *CreateTaskRequest
		setupMock   func(*MockRepository)
		expectError bool
		errorType   error
	}{
		{
			name: "successful task creation",
			request: &CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
				DueTime:     time.Now().Add(24 * time.Hour),
			},
			setupMock: func(m *MockRepository) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*task.Task")).Return(nil)
			},
			expectError: false,
		},
		{
			name: "empty title",
			request: &CreateTaskRequest{
				Title:       "",
				Description: "Test Description",
				DueTime:     time.Now().Add(24 * time.Hour),
			},
			setupMock:   func(m *MockRepository) {},
			expectError: true,
			errorType:   ErrInvalidTitle,
		},
		{
			name: "zero due time",
			request: &CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
				DueTime:     time.Time{},
			},
			setupMock:   func(m *MockRepository) {},
			expectError: true,
			errorType:   ErrInvalidDueTime,
		},
		{
			name: "repository error",
			request: &CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
				DueTime:     time.Now().Add(24 * time.Hour),
			},
			setupMock: func(m *MockRepository) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*task.Task")).
					Return(errors.New("database error"))
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			tt.setupMock(mockRepo)

			reminderManager := NewReminderManager()
			service := NewTaskService(mockRepo, reminderManager)

			task, err := service.CreateTask(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorType != nil {
					assert.ErrorIs(t, err, tt.errorType)
				}
				assert.Nil(t, task)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, task)
				assert.Equal(t, tt.request.Title, task.Title)
				assert.Equal(t, tt.request.Description, task.Description)
				assert.Equal(t, StatusPending, task.Status)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestTaskService_GetTask(t *testing.T) {
	tests := []struct {
		name        string
		taskID      string
		setupMock   func(*MockRepository)
		expectError bool
		errorType   error
	}{
		{
			name:   "successful retrieval",
			taskID: "test-id",
			setupMock: func(m *MockRepository) {
				m.On("GetByID", mock.Anything, "test-id").Return(&Task{
					ID:    "test-id",
					Title: "Test Task",
				}, nil)
			},
			expectError: false,
		},
		{
			name:        "empty task ID",
			taskID:      "",
			setupMock:   func(m *MockRepository) {},
			expectError: true,
			errorType:   ErrInvalidTaskID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRepository)
			tt.setupMock(mockRepo)

			reminderManager := NewReminderManager()
			service := NewTaskService(mockRepo, reminderManager)

			task, err := service.GetTask(context.Background(), tt.taskID)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorType != nil {
					assert.ErrorIs(t, err, tt.errorType)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, task)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

