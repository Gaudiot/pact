package user_repository

import (
	"context"
	"errors"

	"github.com/pact/core/database/repository"
)

type UserDTO struct {
	Id    string
	Name  string
	Email string
}

type CreateStudentParams struct {
	Name  string
	Email string
}

type GetUsersParams struct {
	Name string
}

var (
	ErrStudentNotFound        = errors.New("Student not found")
	ErrEmailAlreadyRegistered = errors.New("Email already registered")
)

type Interface interface {
	Connect(ctx context.Context) error
	Close()
	Create(ctx context.Context, params *CreateStudentParams) (UserDTO, error)
	GetByID(ctx context.Context, id string) (UserDTO, error)
	GetUsers(ctx context.Context, params *GetUsersParams, pagination *repository.Pagination) (*repository.PaginationResponse[UserDTO], error)
}
