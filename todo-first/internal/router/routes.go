package router

import (
	"todo/internal/todo"

	"github.com/go-chi/chi/v5"
)

func RegisterTodoRoutes(r chi.Router, h *todo.Handler) {
	r.Route("/todos", func(r chi.Router) {
		r.Get("/", h.GetAll)
		r.Post("/", h.Create)
	})
}
