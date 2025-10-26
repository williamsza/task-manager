package input

import "task-manager/internal/domain/model"

// TaskInputPort define como a aplicação recebe comandos/consultas
type TaskInputPort interface {
	// Comandos
	CreateTask(task *model.Task) (*model.Task, error)
	UpdateTask(task *model.Task) error
	DeleteTask(id string) error

	// Consultas
	GetTaskByID(id string) (*model.Task, error)
	ListTasks(filters TaskFilters) ([]*model.Task, error)
}

// TaskFilters encapsula critérios de busca
type TaskFilters struct {
	Status     *model.TaskStatus
	OrderByKey string
}
