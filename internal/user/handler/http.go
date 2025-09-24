package handler

import (
	"encoding/json"
	"net/http"


	"github.com/example/apis/internal/user"
	"github.com/example/apis/internal/user/usecase"
)

type Handler struct {
	uc *usecase.UseCase
}

func NewHandler(uc *usecase.UseCase) *Handler {
	return &Handler{uc: uc}
}

// GetAll godoc
// @Summary      List users
// @Description  Get all registered users
// @Tags         users
// @Produce      json
// @Success      200  {array}  user.User
// @Router       /users [get]
func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	users := h.uc.GetAllUser()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// Create godoc
// @Summary      Create user
// @Description  Add a new user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      user.User  true  "User data"
// @Success      200   {object}  user.User
// @Router       /users [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
    var u user.User
    if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    created := h.uc.CreateUser(u)
    w.Header().Set("Content-Type", "application/json")   // 👈 FIX
    _ = json.NewEncoder(w).Encode(created)
}