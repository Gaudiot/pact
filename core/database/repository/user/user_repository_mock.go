package user_repository

import (
	"context"

	"github.com/pact/core/database/repository"
	"github.com/stretchr/testify/mock"
)

var _ Interface = &MockRepository{}

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Connect(ctx context.Context) error {
	args := m.Called(ctx)

	return args.Error(0)
}

func (m *MockRepository) Create(ctx context.Context, params *CreateStudentParams) (UserDTO, error) {
	args := m.Called(ctx, params)

	response, _ := args.Get(0).(UserDTO)

	return response, args.Error(1)
}

func (m *MockRepository) GetByID(ctx context.Context, id string) (UserDTO, error) {
	args := m.Called(ctx, id)

	response, _ := args.Get(0).(UserDTO)

	return response, args.Error(1)
}

func (m *MockRepository) GetUsers(ctx context.Context, params *GetUsersParams, pagination *repository.Pagination) (*repository.PaginationResponse[UserDTO], error) {
	args := m.Called(ctx, params, pagination)

	response, _ := args.Get(0).(*repository.PaginationResponse[UserDTO])

	return response, args.Error(1)
}

func (m *MockRepository) Close() {
}
