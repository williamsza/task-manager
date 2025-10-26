package http

import (
	"encoding/json"
	"net/http"

	"task-manager/internal/application/apperrors"
	"task-manager/internal/domain/model"
	"task-manager/internal/ports/input"
)

func ListTasksHandler(useCase input.TaskQueryUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extrai filtros da query string
		status := r.URL.Query().Get("status")
		orderBy := r.URL.Query().Get("order_by")

		var statusPtr *model.TaskStatus
		if status != "" {
			s := model.TaskStatus(status)
			if err := s.Validate(); err != nil {
				http.Error(w, "status inválido", http.StatusBadRequest)
				return
			}
			statusPtr = &s
		}

		filters := input.TaskFilters{
			Status:     statusPtr,
			OrderByKey: orderBy,
		}

		tasks, err := useCase.ListTasks(filters)
		if err != nil {
			status := apperrors.HTTPStatusFromError(err)
			http.Error(w, err.Error(), status)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(tasks); err != nil {
			http.Error(w, "erro ao codificar resposta", http.StatusInternalServerError)
			return
		}
	}
}

// GetTaskHandler retorna uma tarefa específica
func GetTaskHandler(useCase input.TaskQueryUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := extractID(r.URL.Path)
		if id == "" {
			http.Error(w, "id não fornecido", http.StatusBadRequest)
			return
		}

		task, err := useCase.GetTaskByID(id)
		if err != nil {
			status := apperrors.HTTPStatusFromError(err)
			http.Error(w, err.Error(), status)
			return
		}

		if task == nil {
			http.Error(w, "tarefa não encontrada", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(task)
	}
}
