package todo

import (
	"context"
	"errors"
	"todo/ent"
	"todo/internal/domain"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAll(ctx context.Context) ([]*ent.Todo, error) {
	return s.repo.GetAllTodo(ctx)
}

func (s *Service) Create(ctx context.Context, createDto domain.CreateTodo, userId int) (*ent.Todo, error) {
	if createDto.Title == "" {
		return nil, errors.New("Empty title")
	}
	return s.repo.CreateTodo(ctx, createDto, userId)
}
