package service

import (
	"go-backend/internal/model"
	"go-backend/internal/repository"
)

type UserService struct {
	Repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{Repo: repo}
}

func (s *UserService) GetUser(id int) (*model.User, error) {
	return s.Repo.GetByID(id)
}
