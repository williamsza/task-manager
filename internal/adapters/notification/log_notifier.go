package notification

import (
	"log"
	"task-manager/internal/domain/model"
)

// LogNotifier é um adaptador simples que implementa NotificationPort
type LogNotifier struct{}

func NewLogNotifier() *LogNotifier {
	return &LogNotifier{}
}

func (n *LogNotifier) NotifyTaskDeadlineApproaching(task *model.Task) error {
	log.Printf("ALERTA: Tarefa %s (%s) está próxima do prazo: %s",
		task.ID, task.Title, task.Deadline.Format("2006-01-02 15:04:05"))
	return nil
}
