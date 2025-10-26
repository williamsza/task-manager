package output

import "task-manager/internal/domain/model"

// TaskRepositoryPort define como a aplicação persiste dados
type TaskRepositoryPort interface {
	Save(task *model.Task) error
	Update(task *model.Task) error
	Delete(id string) error
	FindByID(id string) (*model.Task, error)
	FindAll(filters TaskFilters) ([]*model.Task, error)
}

// TaskFilters encapsula critérios de busca para o repositório
type TaskFilters struct {
	Status     *model.TaskStatus
	OrderByKey string
}

// NotificationPort define como a aplicação envia notificações
type NotificationPort interface {
	NotifyTaskDeadlineApproaching(task *model.Task) error
}
