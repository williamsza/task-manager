package services

import (
	"time"

	"task-manager/internal/application/apperrors"
	"task-manager/internal/domain/model"
	"task-manager/internal/ports/input"
	"task-manager/internal/ports/output"
)

// TaskService implementa os casos de uso de tarefas
type TaskService struct {
	repo output.TaskRepositoryPort
}

// NewTaskService cria um TaskService a partir de uma porta de repositório
func NewTaskService(r output.TaskRepositoryPort) *TaskService {
	return &TaskService{repo: r}
}

// Create aplica validações de negócio, defaults e persiste a tarefa.
func (s *TaskService) Create(t *model.Task) (*model.Task, error) {
	// validações de modelo (invariantes da entidade)
	if err := model.ValidateTask(t); err != nil {
		return nil, apperrors.NewValidationError(err.Error())
	}

	// regras adicionais de negócio: deadline deve ser futuro
	if time.Until(t.Deadline) < 0 {
		return nil, apperrors.NewValidationError("deadline não pode ser no passado")
	}

	now := time.Now()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now

	if err := s.repo.Save(t); err != nil {
		return nil, err
	}
	return t, nil
}

// Update e Delete podem delegar ao repositório; use-cases adicionais podem ser adicionados aqui
func (s *TaskService) Update(t *model.Task) error {
	if err := model.ValidateTask(t); err != nil {
		return apperrors.NewValidationError(err.Error())
	}

	// regras adicionais de negócio: deadline deve ser futuro
	if time.Until(t.Deadline) < 0 {
		return apperrors.NewValidationError("deadline não pode ser no passado")
	}

	t.UpdatedAt = time.Now()
	return s.repo.Update(t)
}

func (s *TaskService) Delete(id string) error {
	// possível validação adicional aqui
	return s.repo.Delete(id)
}

// --- Métodos que implementam as interfaces de input (use-cases) ---
// CreateTask implementa input.TaskCommandUseCase
func (s *TaskService) CreateTask(task *model.Task) (*model.Task, error) {
	return s.Create(task)
}

// UpdateTask implementa input.TaskCommandUseCase
func (s *TaskService) UpdateTask(task *model.Task) error {
	return s.Update(task)
}

// DeleteTask implementa input.TaskCommandUseCase
func (s *TaskService) DeleteTask(id string) error {
	return s.Delete(id)
}

// ListTasks implementa input.TaskQueryUseCase
func (s *TaskService) ListTasks(filters input.TaskFilters) ([]*model.Task, error) {
	of := output.TaskFilters{OrderByKey: filters.OrderByKey, Status: filters.Status}
	return s.repo.FindAll(of)
}

// GetTaskByID implementa input.TaskQueryUseCase
func (s *TaskService) GetTaskByID(id string) (*model.Task, error) {
	return s.repo.FindByID(id)
}
