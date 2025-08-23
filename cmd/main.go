package main

import (
	"fmt"
	"net/http"

	"go-backend/internal/handler"
	"go-backend/internal/repository"
	"go-backend/internal/service"
)

func main() {
	repo := repository.NewInMemoryUserRepository()
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	fmt.Println("Server started at :3000")
	http.ListenAndServe(":3000", h)
}
