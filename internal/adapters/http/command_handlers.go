package http

import (
	"encoding/json"
	"net/http"

	"task-manager/internal/application/apperrors"
	"task-manager/internal/domain/model"
	"task-manager/internal/ports/input"
)

// CreateTaskHandler cria uma nova tarefa
func CreateTaskHandler(useCase input.TaskCommandUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var task model.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, "erro ao decodificar requisição", http.StatusBadRequest)
			return
		}

		if err := model.ValidateTask(&task); err != nil {
			// transformar erro de validação em erro de aplicação tipado
			http.Error(w, err.Error(), apperrors.HTTPStatusFromError(apperrors.NewValidationError(err.Error())))
			return
		}
		

		createdTask, err := useCase.CreateTask(&task)
		if err != nil {
			status := apperrors.HTTPStatusFromError(err)
			http.Error(w, err.Error(), status)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(createdTask)
	}
}

// UpdateTaskHandler atualiza uma tarefa existente
func UpdateTaskHandler(useCase input.TaskCommandUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := extractID(r.URL.Path)
		if id == "" {
			http.Error(w, "id não fornecido", http.StatusBadRequest)
			return
		}

		var task model.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, "erro ao decodificar requisição", http.StatusBadRequest)
			return
		}

		task.ID = id
		if err := model.ValidateTask(&task); err != nil {
			http.Error(w, err.Error(), apperrors.HTTPStatusFromError(apperrors.NewValidationError(err.Error())))
			return
		}

		if err := useCase.UpdateTask(&task); err != nil {
			status := apperrors.HTTPStatusFromError(err)
			http.Error(w, err.Error(), status)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

// DeleteTaskHandler remove uma tarefa
func DeleteTaskHandler(useCase input.TaskCommandUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := extractID(r.URL.Path)
		if id == "" {
			http.Error(w, "id não fornecido", http.StatusBadRequest)
			return
		}

		if err := useCase.DeleteTask(id); err != nil {
			status := apperrors.HTTPStatusFromError(err)
			http.Error(w, err.Error(), status)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
