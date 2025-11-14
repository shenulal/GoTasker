package task

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestReminderManager_ScheduleReminder(t *testing.T) {
	tests := []struct {
		name        string
		task        *Task
		waitTime    time.Duration
		shouldFire  bool
	}{
		{
			name: "reminder fires for future task",
			task: &Task{
				ID:          "test-1",
				Title:       "Test Task",
				Description: "Test Description",
				DueTime:     time.Now().Add(100 * time.Millisecond),
			},
			waitTime:   200 * time.Millisecond,
			shouldFire: true,
		},
		{
			name: "reminder fires immediately for past task",
			task: &Task{
				ID:          "test-2",
				Title:       "Overdue Task",
				Description: "This is overdue",
				DueTime:     time.Now().Add(-1 * time.Hour),
			},
			waitTime:   100 * time.Millisecond,
			shouldFire: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rm := NewReminderManager()
			rm.Start()
			defer rm.Stop()

			rm.ScheduleReminder(tt.task)

			// Wait for the reminder
			select {
			case msg := <-rm.GetReminderChannel():
				if tt.shouldFire {
					assert.Equal(t, tt.task.ID, msg.TaskID)
					assert.Equal(t, tt.task.Title, msg.Title)
					assert.Equal(t, tt.task.Description, msg.Description)
				} else {
					t.Error("Reminder fired when it shouldn't have")
				}
			case <-time.After(tt.waitTime):
				if tt.shouldFire {
					t.Error("Reminder did not fire within expected time")
				}
			}
		})
	}
}

func TestReminderManager_SendTestReminder(t *testing.T) {
	rm := NewReminderManager()
	rm.Start()
	defer rm.Stop()

	task := &Task{
		ID:          "test-id",
		Title:       "Test Task",
		Description: "Test Description",
		DueTime:     time.Now(),
	}

	err := rm.SendTestReminder(task)
	assert.NoError(t, err)

	// Verify the reminder was received
	select {
	case msg := <-rm.GetReminderChannel():
		assert.Equal(t, task.ID, msg.TaskID)
		assert.Equal(t, task.Title, msg.Title)
	case <-time.After(2 * time.Second):
		t.Error("Test reminder not received")
	}
}

func TestReminderManager_GracefulShutdown(t *testing.T) {
	rm := NewReminderManager()
	rm.Start()

	// Schedule a reminder
	task := &Task{
		ID:      "test-id",
		Title:   "Test Task",
		DueTime: time.Now().Add(5 * time.Second),
	}
	rm.ScheduleReminder(task)

	// Stop should complete without hanging
	done := make(chan bool)
	go func() {
		rm.Stop()
		done <- true
	}()

	select {
	case <-done:
		// Success
	case <-time.After(2 * time.Second):
		t.Error("ReminderManager did not stop gracefully")
	}
}

