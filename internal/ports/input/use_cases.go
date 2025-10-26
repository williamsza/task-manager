package input

import "task-manager/internal/domain/model"

// NotificationUseCase define as operações relacionadas a notificações
type NotificationUseCase interface {
	// ProcessDeadlineNotifications verifica e notifica tarefas próximas do prazo
	ProcessDeadlineNotifications() error
}

// TaskQueryUseCase define as operações de consulta
type TaskQueryUseCase interface {
	// ListTasks retorna tarefas ordenadas por deadline com filtros opcionais
	ListTasks(filters TaskFilters) ([]*model.Task, error)

	// GetTaskByID retorna uma tarefa específica
	GetTaskByID(id string) (*model.Task, error)
}

// TaskCommandUseCase define as operações de comando
type TaskCommandUseCase interface {
	// CreateTask cria uma nova tarefa
	CreateTask(task *model.Task) (*model.Task, error)

	// UpdateTask atualiza uma tarefa existente
	UpdateTask(task *model.Task) error

	// DeleteTask remove uma tarefa
	DeleteTask(id string) error
}

// NOTE: TaskFilters is defined in input/task_port.go to keep input-port types centralized.
