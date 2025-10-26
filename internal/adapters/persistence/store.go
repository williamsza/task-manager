package persistence

import (
	"fmt"
	"sync"
	"task-manager/internal/domain/model"
	"task-manager/internal/ports/output"
	"time"
)

type Store struct {
	mu sync.Mutex
	m  map[string]*model.Task
}

func NewStore() *Store { return &Store{m: make(map[string]*model.Task)} }

func (s *Store) Save(t *model.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t.ID == "" {
		// simple ID generation
		t.ID = generateID()
	}
	now := time.Now()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	s.m[t.ID] = t
	return nil
}

func (s *Store) FindByID(id string) (*model.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.m[id]; ok {
		return t, nil
	}
	return nil, nil
}

// Update atualiza uma tarefa existente
func (s *Store) Update(t *model.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t == nil || t.ID == "" {
		return fmt.Errorf("invalid task")
	}
	if _, ok := s.m[t.ID]; !ok {
		return fmt.Errorf("task not found")
	}
	t.UpdatedAt = time.Now()
	s.m[t.ID] = t
	return nil
}

// Delete remove uma tarefa pelo id
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.m[id]; !ok {
		return fmt.Errorf("task not found")
	}
	delete(s.m, id)
	return nil
}

// FindAll retorna tarefas aplicando filtros simples e ordenação por deadline
func (s *Store) FindAll(filters output.TaskFilters) ([]*model.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var res []*model.Task
	for _, t := range s.m {
		// filtrar por status se informado
		if filters.Status != nil {
			if t.Status != *filters.Status {
				continue
			}
		}
		res = append(res, t)
	}

	// ordenar por deadline se pedido
	if filters.OrderByKey == "deadline" {
		// simples bubble sort pois dataset pequeno (in-memory)
		for i := 0; i < len(res); i++ {
			for j := i + 1; j < len(res); j++ {
				if res[i].Deadline.After(res[j].Deadline) {
					res[i], res[j] = res[j], res[i]
				}
			}
		}
	}

	return res, nil
}

// generateID returns a simple unique-ish string using timestamp.
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
