package user

import (
	"encoding/json"
	"net/http"
	"todo/internal/domain"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var dto domain.CreateUser

	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	user, token, err := h.service.Register(ctx, dto)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	registerDto := domain.ReturnRegisterDto{
		Id:    user.ID,
		Email: user.Email,
		Token: token,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(registerDto)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var dto domain.LoginUserDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	user, token, err := h.service.Login(ctx, dto)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	responseDto := domain.ReturnRegisterDto{
		Id:    user.ID,
		Email: user.Email,
		Token: token,
	}

	json.NewEncoder(w).Encode(responseDto)
}
