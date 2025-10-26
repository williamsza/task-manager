package model

import (
	"testing"
	"time"
)

func TestValidateTask(t *testing.T) {
	now := time.Now()
	future := now.Add(24 * time.Hour)

	tests := []struct {
		name    string
		task    *Task
		wantErr bool
	}{
		{
			name: "tarefa válida",
			task: &Task{
				Title:    "Implementar autenticação",
				Status:   TaskStatusPending,
				Deadline: future,
			},
			wantErr: false,
		},
		{
			name: "título vazio",
			task: &Task{
				Title:    "",
				Status:   TaskStatusPending,
				Deadline: future,
			},
			wantErr: true,
		},
		{
			name: "título muito curto",
			task: &Task{
				Title:    "ab",
				Status:   TaskStatusPending,
				Deadline: future,
			},
			wantErr: true,
		},
		{
			name: "status inválido",
			task: &Task{
				Title:    "Tarefa teste",
				Status:   "invalid_status",
				Deadline: future,
			},
			wantErr: true,
		},
		{
			name: "deadline zerada",
			task: &Task{
				Title:    "Tarefa teste",
				Status:   TaskStatusPending,
				Deadline: time.Time{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTask(tt.task)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTask() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTask_ShouldNotify(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name     string
		task     *Task
		expected bool
	}{
		{
			name: "deve notificar: deadline em 12h",
			task: &Task{
				Status:   TaskStatusPending,
				Deadline: now.Add(12 * time.Hour),
				Notified: false,
			},
			expected: true,
		},
		{
			name: "não notifica: já notificado",
			task: &Task{
				Status:   TaskStatusPending,
				Deadline: now.Add(12 * time.Hour),
				Notified: true,
			},
			expected: false,
		},
		{
			name: "não notifica: status completed",
			task: &Task{
				Status:   TaskStatusCompleted,
				Deadline: now.Add(12 * time.Hour),
				Notified: false,
			},
			expected: false,
		},
		{
			name: "não notifica: deadline passou",
			task: &Task{
				Status:   TaskStatusPending,
				Deadline: now.Add(-1 * time.Hour),
				Notified: false,
			},
			expected: false,
		},
		{
			name: "não notifica: deadline muito longe",
			task: &Task{
				Status:   TaskStatusPending,
				Deadline: now.Add(48 * time.Hour),
				Notified: false,
			},
			expected: false,
		},
		{
			name:     "não notifica: task nil",
			task:     nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.task.ShouldNotify(); got != tt.expected {
				t.Errorf("Task.ShouldNotify() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

func TestTask_MarkNotified(t *testing.T) {
	t.Run("marca como notificado", func(t *testing.T) {
		task := &Task{
			Notified:  false,
			UpdatedAt: time.Now().Add(-1 * time.Hour),
		}
		task.MarkNotified()
		if !task.Notified {
			t.Error("Task.MarkNotified() não marcou como notificado")
		}
		if time.Since(task.UpdatedAt) > time.Second {
			t.Error("Task.MarkNotified() não atualizou UpdatedAt")
		}
	})

	t.Run("não pânico com task nil", func(t *testing.T) {
		var task *Task
		task.MarkNotified() // não deve panic
	})
}
