package user

import (
	"context"

	"github.com/pact/core/database/repository"
	user_repository "github.com/pact/core/database/repository/user"
)

type User struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserService struct {
	userRepository user_repository.Interface
}

func NewUserService(userRepository user_repository.Interface) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (us *UserService) GetUser(ctx context.Context, id string) (*User, error) {
	user, err := us.userRepository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &User{
		Id:    user.Id,
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

type ListUserParams struct {
	Name  string
	Page  int
	Limit int
}

func (us *UserService) ListUsers(ctx context.Context, params ListUserParams) ([]User, error) {
	repoUsers, err := us.userRepository.GetUsers(
		ctx,
		&user_repository.GetUsersParams{Name: params.Name},
		&repository.Pagination{Page: params.Page, Limit: params.Limit},
	)
	if err != nil {
		return nil, err
	}

	users := []User{}
	for _, user := range repoUsers.Data {
		users = append(users, User{Id: user.Id, Name: user.Name, Email: user.Email})
	}

	return users, nil
}

func (us *UserService) CreateUser(ctx context.Context, name string, email string) (*User, error) {
	user, err := us.userRepository.Create(ctx, &user_repository.CreateStudentParams{
		Name:  name,
		Email: email,
	})
	if err != nil {
		return nil, err
	}

	return &User{
		Id:    user.Id,
		Name:  user.Name,
		Email: user.Email,
	}, nil
}
