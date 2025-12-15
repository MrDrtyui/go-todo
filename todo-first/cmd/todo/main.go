package main

import (
	"log"
	"net/http"
	"todo/internal/config"
	"todo/internal/db"
	"todo/internal/logger"
	"todo/internal/middleware"
	"todo/internal/todo"
	"todo/internal/user"

	"github.com/go-chi/chi/v5"
)

func main() {
	// TODO: configs
	cfg, err := config.MustLoad()
	if err != nil {
		log.Fatal("Init configs", err.Error())
	}

	// TODO: logger
	logger := logger.NewLogger(cfg.Env)
	if logger == nil {
		log.Fatal("Logger is nil")
		return
	}

	// TODO: database
	db := db.NewClient(cfg.Url)
	logger.Info("Open connect to database")
	defer db.Close()

	// TODO: route
	repoTodo := todo.NewTodoRepository(db)
	serviceTodo := todo.NewService(repoTodo)
	handlerTodo := todo.NewHandler(serviceTodo)

	repoUser := user.NewRepository(db)
	serviceUser := user.NewService(repoUser, cfg.Jwt.Secret)
	handlerUser := user.NewHandler(serviceUser)

	r := chi.NewRouter()

	r.Route("/auth", func(r chi.Router) {
		r.Get("/login", handlerUser.Login)
		r.Post("/register", handlerUser.Register)
	})

	r.Route("/todos", func(r chi.Router) {
		r.Use(middleware.JWTAuth(cfg.Jwt.Secret))
		r.Get("/", handlerTodo.GetAll)
		r.Post("/", handlerTodo.Create)
	})

	// TODO: server
	http.ListenAndServe(cfg.Port, r)
}
