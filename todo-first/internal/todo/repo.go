package todo

import (
	"context"
	"todo/ent"
	"todo/internal/db"
	"todo/internal/domain"
)

type Repository interface {
	GetAllTodo(ctx context.Context) ([]*ent.Todo, error)
	CreateTodo(ctx context.Context, createTodoDto domain.CreateTodo, userId int) (*ent.Todo, error)
}

type PostgresRepository struct {
	db *db.Client
}

func (p *PostgresRepository) GetAllTodo(ctx context.Context) ([]*ent.Todo, error) {
	return p.db.Ent.Todo.Query().WithUser().All(ctx)
}

func (p *PostgresRepository) CreateTodo(ctx context.Context, createTodoDto domain.CreateTodo, userId int) (*ent.Todo, error) {

	user, err := p.db.Ent.User.Get(ctx, userId)
	if err != nil {
		return nil, err
	}

	return p.db.Ent.Todo.Create().SetTitle(createTodoDto.Title).SetUser(user).SetDescription(createTodoDto.Description).Save(ctx)
}

func NewTodoRepository(db *db.Client) Repository {
	return &PostgresRepository{db: db}
}
