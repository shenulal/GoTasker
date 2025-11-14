package task

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockService is a mock implementation of Service
type MockService struct {
	mock.Mock
}

func (m *MockService) CreateTask(ctx context.Context, req *CreateTaskRequest) (*Task, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Task), args.Error(1)
}

func (m *MockService) GetTask(ctx context.Context, id string) (*Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Task), args.Error(1)
}

func (m *MockService) GetAllTasks(ctx context.Context) ([]*Task, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Task), args.Error(1)
}

func (m *MockService) UpdateTask(ctx context.Context, id string, req *UpdateTaskRequest) (*Task, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Task), args.Error(1)
}

func (m *MockService) DeleteTask(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestHandler_CreateTask(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		setupMock      func(*MockService)
		expectedStatus int
	}{
		{
			name: "successful creation",
			requestBody: CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
				DueTime:     time.Now().Add(24 * time.Hour),
			},
			setupMock: func(m *MockService) {
				m.On("CreateTask", mock.Anything, mock.AnythingOfType("*task.CreateTaskRequest")).
					Return(&Task{
						ID:          "test-id",
						Title:       "Test Task",
						Description: "Test Description",
						Status:      StatusPending,
					}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:        "invalid JSON",
			requestBody: "invalid json",
			setupMock:   func(m *MockService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "validation error",
			requestBody: CreateTaskRequest{
				Title:   "",
				DueTime: time.Now(),
			},
			setupMock: func(m *MockService) {
				m.On("CreateTask", mock.Anything, mock.AnythingOfType("*task.CreateTaskRequest")).
					Return(nil, ErrInvalidTitle)
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockService)
			tt.setupMock(mockService)

			handler := NewHandler(mockService)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
			rec := httptest.NewRecorder()

			handler.CreateTask(rec, req)

			assert.Equal(t, tt.expectedStatus, rec.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestHandler_GetTask(t *testing.T) {
	tests := []struct {
		name           string
		taskID         string
		setupMock      func(*MockService)
		expectedStatus int
	}{
		{
			name:   "successful retrieval",
			taskID: "test-id",
			setupMock: func(m *MockService) {
				m.On("GetTask", mock.Anything, "test-id").
					Return(&Task{
						ID:    "test-id",
						Title: "Test Task",
					}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "task not found",
			taskID: "nonexistent",
			setupMock: func(m *MockService) {
				m.On("GetTask", mock.Anything, "nonexistent").
					Return(nil, ErrTaskNotFound)
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockService)
			tt.setupMock(mockService)

			handler := NewHandler(mockService)

			req := httptest.NewRequest(http.MethodGet, "/tasks/"+tt.taskID, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.taskID})
			rec := httptest.NewRecorder()

			handler.GetTask(rec, req)

			assert.Equal(t, tt.expectedStatus, rec.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestHandler_GetAllTasks(t *testing.T) {
	mockService := new(MockService)
	mockService.On("GetAllTasks", mock.Anything).
		Return([]*Task{
			{ID: "1", Title: "Task 1"},
			{ID: "2", Title: "Task 2"},
		}, nil)

	handler := NewHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()

	handler.GetAllTasks(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockService.AssertExpectations(t)
}

