package main

import (
	"log"
	"net/http"

	httpadapter "task-manager/internal/adapters/http"
	"task-manager/internal/adapters/persistence"

	"task-manager/internal/domain/model"
	"task-manager/internal/ports/input"
	"task-manager/internal/ports/output"
)

// commandAdapter adapta o Store para as portas de input (comando/consulta)
type commandAdapter struct{ s *persistence.Store }

func (a *commandAdapter) CreateTask(t *model.Task) (*model.Task, error) {
	if err := a.s.Save(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (a *commandAdapter) UpdateTask(t *model.Task) error { return a.s.Update(t) }
func (a *commandAdapter) DeleteTask(id string) error     { return a.s.Delete(id) }
func (a *commandAdapter) GetTaskByID(id string) (*model.Task, error) {
	return a.s.FindByID(id)
}

func (a *commandAdapter) ListTasks(filters input.TaskFilters) ([]*model.Task, error) {
	of := output.TaskFilters{OrderByKey: filters.OrderByKey, Status: filters.Status}
	return a.s.FindAll(of)
}

func main() {
	store := persistence.NewStore()

	cmd := &commandAdapter{s: store}

	mux := http.NewServeMux()
	httpadapter.RegisterRoutes(mux, cmd, cmd)

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
