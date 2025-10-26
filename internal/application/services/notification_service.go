package services

import (
	"fmt"
	"sync"
	"task-manager/internal/domain/model"
	"task-manager/internal/ports/output"
	"time"
)

// NotificationService implementa o caso de uso de notificações
type NotificationService struct {
	repository output.TaskRepositoryPort
	notifier   output.NotificationPort
	ticker     *time.Ticker
	stopChan   chan struct{}
	wg         sync.WaitGroup
}

func NewNotificationService(
	repo output.TaskRepositoryPort,
	notifier output.NotificationPort,
) *NotificationService {
	return &NotificationService{
		repository: repo,
		notifier:   notifier,
		stopChan:   make(chan struct{}),
	}
}

// StartBackgroundWorker inicia o worker de notificações
func (s *NotificationService) StartBackgroundWorker() {
	s.ticker = time.NewTicker(1 * time.Minute)
	s.wg.Add(1)

	go func() {
		defer s.wg.Done()
		for {
			select {
			case <-s.ticker.C:
				if err := s.ProcessDeadlineNotifications(); err != nil {
					fmt.Printf("erro ao processar notificações: %v\n", err)
				}
			case <-s.stopChan:
				return
			}
		}
	}()
}

// StopBackgroundWorker para o worker de notificações
func (s *NotificationService) StopBackgroundWorker() {
	if s.ticker != nil {
		s.ticker.Stop()
		close(s.stopChan)
		s.wg.Wait()
	}
}

// ProcessDeadlineNotifications implementa a lógica de verificação e notificação
func (s *NotificationService) ProcessDeadlineNotifications() error {
	// Busca todas as tarefas não completadas
	filters := output.TaskFilters{
		// não filtramos por status aqui; filtraremos após obter as tarefas
		OrderByKey: "deadline",
	}

	tasks, err := s.repository.FindAll(filters)
	if err != nil {
		return fmt.Errorf("erro ao buscar tarefas: %w", err)
	}

	for _, task := range tasks {
		// ignora tarefas já concluídas
		if task.Status == model.TaskStatusCompleted {
			continue
		}

		if task.ShouldNotify() {
			if err := s.notifier.NotifyTaskDeadlineApproaching(task); err != nil {
				fmt.Printf("erro ao notificar tarefa %s: %v\n", task.ID, err)
				continue
			}

			task.MarkNotified()
			if err := s.repository.Update(task); err != nil {
				fmt.Printf("erro ao atualizar status de notificação da tarefa %s: %v\n", task.ID, err)
			}
		}
	}

	return nil
}
