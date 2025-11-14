package task

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// ReminderMessage represents a reminder notification
type ReminderMessage struct {
	TaskID      string
	Title       string
	Description string
	DueTime     time.Time
}

// ReminderManager manages task reminders using goroutines and channels
type ReminderManager struct {
	reminderChan chan ReminderMessage
	stopChan     chan struct{}
	wg           sync.WaitGroup
}

// NewReminderManager creates a new reminder manager
func NewReminderManager() *ReminderManager {
	return &ReminderManager{
		reminderChan: make(chan ReminderMessage, 100),
		stopChan:     make(chan struct{}),
	}
}

// Start begins the reminder worker that listens for reminder messages
func (rm *ReminderManager) Start() {
	rm.wg.Add(1)
	go rm.reminderWorker()
	log.Println("Reminder manager started")
}

// Stop gracefully shuts down the reminder manager
func (rm *ReminderManager) Stop() {
	close(rm.stopChan)
	rm.wg.Wait()
	close(rm.reminderChan)
	log.Println("Reminder manager stopped")
}

// reminderWorker is a background goroutine that processes reminder messages
func (rm *ReminderManager) reminderWorker() {
	defer rm.wg.Done()

	for {
		select {
		case msg := <-rm.reminderChan:
			// Process the reminder
			rm.processReminder(msg)
		case <-rm.stopChan:
			// Drain remaining messages before stopping
			for {
				select {
				case msg := <-rm.reminderChan:
					rm.processReminder(msg)
				default:
					return
				}
			}
		}
	}
}

// processReminder handles a reminder message
func (rm *ReminderManager) processReminder(msg ReminderMessage) {
	log.Printf("⏰ REMINDER: Task '%s' (ID: %s) is due at %s",
		msg.Title,
		msg.TaskID,
		msg.DueTime.Format(time.RFC3339))

	if msg.Description != "" {
		log.Printf("   Description: %s", msg.Description)
	}

	// In a real application, you might:
	// - Send an email notification
	// - Push a notification to a mobile app
	// - Trigger a webhook
	// - Update a notification service
}

// ScheduleReminder schedules a reminder for a task
// This spawns a goroutine that waits until the due time and sends a message
func (rm *ReminderManager) ScheduleReminder(task *Task) {
	rm.wg.Add(1)
	go func() {
		defer rm.wg.Done()

		// Calculate time until due
		now := time.Now()
		duration := task.DueTime.Sub(now)

		// If the task is already overdue, send reminder immediately
		if duration < 0 {
			duration = 0
		}

		// Create a timer
		timer := time.NewTimer(duration)
		defer timer.Stop()

		// Wait for either the timer or stop signal
		select {
		case <-timer.C:
			// Time's up! Send the reminder
			msg := ReminderMessage{
				TaskID:      task.ID,
				Title:       task.Title,
				Description: task.Description,
				DueTime:     task.DueTime,
			}

			// Send to reminder channel (non-blocking)
			select {
			case rm.reminderChan <- msg:
				// Message sent successfully
			case <-rm.stopChan:
				// Manager is stopping, don't send
				return
			default:
				// Channel is full, log warning
				log.Printf("Warning: Reminder channel full, dropping reminder for task %s", task.ID)
			}

		case <-rm.stopChan:
			// Manager is stopping, cancel this reminder
			return
		}
	}()

	log.Printf("Reminder goroutine spawned for task %s (due in %s)",
		task.ID,
		time.Until(task.DueTime).Round(time.Second))
}

// GetReminderChannel returns the reminder channel for testing purposes
func (rm *ReminderManager) GetReminderChannel() <-chan ReminderMessage {
	return rm.reminderChan
}

// SendTestReminder sends a test reminder immediately (for testing)
func (rm *ReminderManager) SendTestReminder(task *Task) error {
	msg := ReminderMessage{
		TaskID:      task.ID,
		Title:       task.Title,
		Description: task.Description,
		DueTime:     task.DueTime,
	}

	select {
	case rm.reminderChan <- msg:
		return nil
	case <-time.After(1 * time.Second):
		return fmt.Errorf("timeout sending test reminder")
	}
}

