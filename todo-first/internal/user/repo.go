package user

import (
	"context"
	"todo/ent"
	"todo/ent/user"
	"todo/internal/db"
	"todo/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, dto domain.CreateUser) (*ent.User, error)
	GetByEmail(ctx context.Context, email string) (*ent.User, error)
}

type PostgresRepository struct {
	db *db.Client
}

func NewRepository(db *db.Client) Repository {
	return &PostgresRepository{db: db}
}

func (p *PostgresRepository) Create(ctx context.Context, dto domain.CreateUser) (*ent.User, error) {
	return p.db.Ent.User.Create().SetEmail(dto.Email).SetPassword(dto.Password).Save(ctx)
}

func (p *PostgresRepository) GetByEmail(ctx context.Context, email string) (*ent.User, error) {
	return p.db.Ent.User.Query().Where(user.EmailEQ(email)).Only(ctx)
}
