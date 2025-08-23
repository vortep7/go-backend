package repository

import (
	"errors"
	"go-backend/internal/model"
)

type UserRepository interface {
	GetByID(id int) (*model.User, error)
}

type InMemoryUserRepository struct {
	users map[int]*model.User
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: map[int]*model.User{
			1: {ID: 1, Name: "Алиса Пупсик", Email: "alisa@example.com"},
		},
	}
}

func (r *InMemoryUserRepository) GetByID(id int) (*model.User, error) {
	user, ok := r.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return user, nil
}
