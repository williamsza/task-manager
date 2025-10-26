package http

import (
	"net/http"
	"task-manager/internal/ports/input"
)

// RegisterRoutes registra todas as rotas HTTP
func RegisterRoutes(
	mux *http.ServeMux,
	queryUC input.TaskQueryUseCase,
	commandUC input.TaskCommandUseCase,
) {
	// Rota de health check
	mux.HandleFunc("/health", HealthHandler)

	// Rotas de consulta e comando
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ListTasksHandler(queryUC)(w, r)
		case http.MethodPost:
			CreateTaskHandler(commandUC)(w, r)
		default:
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			GetTaskHandler(queryUC)(w, r)
		case http.MethodPut:
			UpdateTaskHandler(commandUC)(w, r)
		case http.MethodDelete:
			DeleteTaskHandler(commandUC)(w, r)
		default:
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		}
	})
}
