package user

import (
	"context"
	"errors"
	"testing"

	"github.com/pact/core/database/repository"
	user_repository "github.com/pact/core/database/repository/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupTest(t *testing.T) (
	*UserService,
	*user_repository.MockRepository,
) {
	t.Helper()

	mockUserRepository := new(user_repository.MockRepository)

	sut := NewUserService(mockUserRepository)

	return sut, mockUserRepository
}

func TestCreateUser(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		sut, mockUserRepository := setupTest(t)
		expected := &user_repository.UserDTO{
			Id:    "id",
			Name:  "john doe",
			Email: "john@doe.com",
		}

		ctx := t.Context()
		mockUserRepository.On("Create", ctx, &user_repository.CreateStudentParams{
			Name: expected.Name, Email: expected.Email,
		}).Return(expected, nil).Once()

		result, err := sut.CreateUser(ctx, expected.Name, expected.Email)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, &User{Id: expected.Id, Name: expected.Name, Email: expected.Email}, result)
		mockUserRepository.AssertExpectations(t)
	})
	t.Run("User Repository Error", func(t *testing.T) {
		tests := []struct {
			testName      string
			expectedError error
		}{
			{
				"Email Already Registered",
				user_repository.ErrEmailAlreadyRegistered,
			},
			{
				"Repository Internal Error",
				errors.New("internal_error"),
			},
		}

		for _, tt := range tests {
			t.Run(tt.testName, func(t *testing.T) {
				sut, mockUserRepository := setupTest(t)
				expected := &user_repository.CreateStudentParams{
					Name:  "john doe",
					Email: "john@doe.com",
				}
				mockUserRepository.On("Create", mock.Anything, expected).Return(nil, tt.expectedError).Once()

				user, err := sut.CreateUser(t.Context(), expected.Name, expected.Email)

				require.ErrorIs(t, err, tt.expectedError)
				require.Nil(t, user)

				mockUserRepository.AssertExpectations(t)
			})
		}
	})
}

func TestGetUser(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		sut, mockUserRepository := setupTest(t)
		expected := &user_repository.UserDTO{
			Id:    "id",
			Name:  "john doe",
			Email: "john@doe.com",
		}

		ctx := t.Context()
		mockUserRepository.On("GetByID", ctx, expected.Id).Return(expected, nil).Once()

		user, err := sut.GetUser(ctx, expected.Id)

		mockUserRepository.AssertExpectations(t)

		require.NoError(t, err)
		require.NotNil(t, user)
		assert.Equal(t, &User{Id: expected.Id, Name: expected.Name, Email: expected.Email}, user)
	})
	t.Run("User Repository Error", func(t *testing.T) {
		tests := []struct {
			testName      string
			expectedError error
		}{
			{
				"User Not Found",
				user_repository.ErrStudentNotFound,
			},
			{
				"Repository Internal Error",
				errors.New("internal_error"),
			},
		}

		for _, tt := range tests {
			t.Run(tt.testName, func(t *testing.T) {
				sut, mockUserRepository := setupTest(t)
				mockUserRepository.On("GetByID", mock.Anything, mock.Anything).Return(nil, tt.expectedError).Once()

				user, err := sut.GetUser(t.Context(), "id")

				mockUserRepository.AssertExpectations(t)

				assert.ErrorIs(t, err, tt.expectedError)
				require.Nil(t, user)
			})
		}
	})
}

func TestListUsers(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		sut, mockUserRepository := setupTest(t)
		expected := []*user_repository.UserDTO{
			{
				Id:    "id",
				Name:  "john doe",
				Email: "john@doe.com",
			},
			{
				Id:    "id2",
				Name:  "jane doe",
				Email: "jane@doe.com",
			},
			{
				Id:    "id3",
				Name:  "lorem ipsum",
				Email: "lorem@ipsum.com",
			},
		}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		params := ListUserParams{Name: "doe", Page: 2, Limit: 10}
		mockUserRepository.On("GetUsers", ctx,
			&user_repository.GetUsersParams{Name: params.Name},
			&repository.Pagination{Page: params.Page, Limit: params.Limit},
		).Return(expected, nil).Once()

		users, err := sut.ListUsers(ctx, params)

		mockUserRepository.AssertExpectations(t)

		require.NoError(t, err)
		require.Len(t, users, len(expected))
		for i, student := range expected {
			assert.Equal(t, User{Id: student.Id, Name: student.Name, Email: student.Email}, users[i])
		}
	})
	t.Run("No Users Found", func(t *testing.T) {
		sut, mockUserRepository := setupTest(t)
		ctx := t.Context()
		params := ListUserParams{Limit: 10}
		mockUserRepository.On("GetUsers", ctx,
			&user_repository.GetUsersParams{},
			&repository.Pagination{Limit: params.Limit},
		).Return([]*user_repository.UserDTO{}, nil).Once()

		users, err := sut.ListUsers(ctx, params)

		require.NoError(t, err)
		assert.NotNil(t, users)
		assert.Empty(t, users)
		mockUserRepository.AssertExpectations(t)
	})
	t.Run("User Repository Error", func(t *testing.T) {
		tests := []struct {
			testName      string
			expectedError error
		}{
			{
				"Repository Internal Error",
				errors.New("internal_error"),
			},
		}

		for _, tt := range tests {
			t.Run(tt.testName, func(t *testing.T) {
				sut, mockUserRepository := setupTest(t)
				mockUserRepository.On("GetUsers", mock.Anything, mock.Anything, mock.Anything).Return([]*user_repository.UserDTO{}, tt.expectedError).Once()

				user, err := sut.ListUsers(t.Context(), ListUserParams{Limit: 10})

				mockUserRepository.AssertExpectations(t)

				assert.ErrorIs(t, err, tt.expectedError)
				require.Nil(t, user)
			})
		}
	})
}
