package server

import (
	"github.com/example/apis/internal/user/handler"
	"github.com/example/apis/internal/user/repository"
	"github.com/example/apis/internal/user/usecase"
	"github.com/gorilla/mux"
)

func Init(r *mux.Router) {
	userRepo := repository.NewInMemory()
	userUC := usecase.New(userRepo)
	userHangler := handler.NewHandler(userUC)

	r.HandleFunc("/Users", userHangler.GetAll).Methods("GET")
	r.HandleFunc("/users", userHangler.Create).Methods("POST")
}