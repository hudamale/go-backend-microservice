package service

import (
	"go-backend-microservice/internal/domain"
	"go-backend-microservice/internal/repository"
)

type UserService struct {
	Repo *repository.UserRepository
}

func (s *UserService) ListUsers() ([]domain.User, error) {

	return s.Repo.GetAll()
}

func (s *UserService) GetUser(id int64) (*domain.User, error) {
	return s.Repo.GetByID(id)
}

func (s *UserService) CreateUser(u *domain.User) error {
	return s.Repo.Create(u)
}

func (s *UserService) UpdateUser(id int64, u *domain.User) error {
	return s.Repo.Update(id, u)
}

func (s *UserService) DeleteUser(id int64) error {
	return s.Repo.Delete(id)
}
