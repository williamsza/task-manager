package repository

import "task-manager/internal/domain/model"

type TaskRepository interface {
	Save(t *model.Task) error
	FindByID(id string) (*model.Task, error)
	Update(t *model.Task) error
	Delete(id string) error
}
