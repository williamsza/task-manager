package constants

// TaskStatus representa o status de uma tarefa
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
)

// IsValid verifica se o status é válido
func (s TaskStatus) IsValid() bool {
	switch s {
	case TaskStatusPending, TaskStatusInProgress, TaskStatusCompleted:
		return true
	default:
		return false
	}
}

// TaskPriority representa a prioridade de uma tarefa
type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
)

// IsValid verifica se a prioridade é válida
func (p TaskPriority) IsValid() bool {
	switch p {
	case TaskPriorityLow, TaskPriorityMedium, TaskPriorityHigh:
		return true
	default:
		return false
	}
}

// OrderBy representa as opções de ordenação
type OrderBy string

const (
	OrderByDeadline   OrderBy = "deadline"
	OrderByPriority   OrderBy = "priority"
	OrderByStatus     OrderBy = "status"
	OrderByCreatedAt  OrderBy = "created_at"
	OrderByUpdateddAt OrderBy = "updated_at"
)

// IsValid verifica se a ordenação é válida
func (o OrderBy) IsValid() bool {
	switch o {
	case OrderByDeadline, OrderByPriority, OrderByStatus, OrderByCreatedAt, OrderByUpdateddAt:
		return true
	default:
		return false
	}
}
