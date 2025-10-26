package model

import (
	"errors"
	"time"
)

type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
)

func (s TaskStatus) Validate() error {
	switch s {
	case TaskStatusPending, TaskStatusInProgress, TaskStatusCompleted:
		return nil
	default:
		return errors.New("status inválido")
	}
}

// Task representa uma tarefa no sistema
type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Deadline    time.Time  `json:"deadline"`
	// Notified indica se já foi enviada notificação dessa tarefa
	Notified bool `json:"notified"`
}

// ValidateTask valida os campos da tarefa
func ValidateTask(task *Task) error {
	if task.Title == "" {
		return errors.New("título é obrigatório")
	}
	if len(task.Title) < 3 {
		return errors.New("título muito curto")
	}
	if task.Status == "" {
		task.Status = TaskStatusPending
	}
	if err := task.Status.Validate(); err != nil {
		return err
	}
	if task.Deadline.IsZero() {
		return errors.New("data limite é obrigatória")
	}
	return nil
}

// ShouldNotify determina se a tarefa exige notificação (próxima do prazo)
func (t *Task) ShouldNotify() bool {
	if t == nil {
		return false
	}
	if t.Status == TaskStatusCompleted {
		return false
	}
	if t.Notified {
		return false
	}
	// Notifica quando faltar até 24 horas para o deadline (e ainda não passou)
	d := time.Until(t.Deadline)
	if d <= 24*time.Hour && d >= 0 {
		return true
	}
	return false
}

// MarkNotified marca a tarefa como notificada e atualiza o timestamp
func (t *Task) MarkNotified() {
	if t == nil {
		return
	}
	t.Notified = true
	t.UpdatedAt = time.Now()
}
