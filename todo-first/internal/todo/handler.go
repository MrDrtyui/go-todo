package todo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"todo/ent"
	"todo/internal/domain"
	"todo/internal/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	todos, err := h.service.GetAll(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	resp := make([]domain.ResponseTodosDto, 0, len(todos))
	for _, t := range todos {
		resp = append(resp, mapTodo(t))
	}

	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userId := middleware.FromContext(r.Context())
	fmt.Println(userId)

	var dto domain.CreateTodo
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	todo, err := h.service.Create(ctx, dto, userId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

func mapTodo(todo *ent.Todo) domain.ResponseTodosDto {
	var user *domain.UserShort
	if todo.Edges.User != nil {
		user = &domain.UserShort{
			Id:    todo.Edges.User.ID,
			Email: todo.Edges.User.Email,
		}
	}

	return domain.ResponseTodosDto{
		Id:         todo.ID,
		Title:      todo.Title,
		Descrition: todo.Description,
		Completed:  todo.Completed,
		User:       user,
	}
}
