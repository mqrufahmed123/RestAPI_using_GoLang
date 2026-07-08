package service

import (
	"context"
	"errors"
	"learning_go/internal/models"
	"learning_go/internal/repository"
)

var (
	ErrUnauthorizedAccess = errors.New("you do not have permission to access this resource")
)

type TaskService interface {
	Create(ctx context.Context, userID int64, title, description string) (*models.Task, error)
	GetByID(ctx context.Context, userID, id int64) (*models.Task, error)
	List(ctx context.Context, userID int64, status *models.TaskStatus, limit, offset int) ([]*models.Task, int, error)
	Update(ctx context.Context, userID, id int64, req models.UpdateTaskRequest) (*models.Task, error)
	Delete(ctx context.Context, userID, id int64) error
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) Create(ctx context.Context, userID int64, title, description string) (*models.Task, error) {
	return s.repo.Create(ctx, userID, title, description)
}

func (s *taskService) GetByID(ctx context.Context, userID, id int64) (*models.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Verify ownership
	if task.UserID != userID {
		return nil, ErrUnauthorizedAccess
	}

	return task, nil
}

func (s *taskService) List(ctx context.Context, userID int64, status *models.TaskStatus, limit, offset int) ([]*models.Task, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, userID, status, limit, offset)
}

func (s *taskService) Update(ctx context.Context, userID, id int64, req models.UpdateTaskRequest) (*models.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Verify ownership
	if task.UserID != userID {
		return nil, ErrUnauthorizedAccess
	}

	// Update fields if provided
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Status != nil {
		task.Status = *req.Status
	}

	err = s.repo.Update(ctx, task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *taskService) Delete(ctx context.Context, userID, id int64) error {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Verify ownership
	if task.UserID != userID {
		return ErrUnauthorizedAccess
	}

	return s.repo.Delete(ctx, id)
}
