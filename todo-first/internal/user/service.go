package user

import (
	"context"
	"errors"
	"time"
	"todo/ent"
	"todo/internal/domain"
	"todo/pkg/jwt"
)

type Service struct {
	repo      Repository
	JwtSecret string
}

func NewService(repo Repository, jwtSecret string) *Service {
	return &Service{repo: repo, JwtSecret: jwtSecret}
}

func (s *Service) Register(ctx context.Context, dto domain.CreateUser) (*ent.User, string, error) {
	exist, _ := s.repo.GetByEmail(ctx, dto.Email)
	if exist != nil {
		return nil, "", errors.New("user exist")
	}

	user, err := s.repo.Create(ctx, dto)
	if err != nil {
		return nil, "", err
	}

	token, err := jwt.GenerateToken(user.ID, s.JwtSecret, 24*time.Hour)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *Service) Login(ctx context.Context, dto domain.LoginUserDto) (*ent.User, string, error) {
	user, err := s.repo.GetByEmail(ctx, dto.Email)
	if err != nil || user.Password != dto.Password {
		return nil, "", errors.New("Invalid creditionals")
	}

	token, err := jwt.GenerateToken(user.ID, s.JwtSecret, 24*time.Hour)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil

}
