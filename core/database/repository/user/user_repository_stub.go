package user_repository

import (
	"context"
	"strings"
	"uuid"

	"github.com/pact/core/database/repository"
)

var _ Interface = &stub{}

type stub struct {
	users map[string]UserDTO
}

func NewStub() *stub {
	return &stub{
		users: map[string]UserDTO{
			"1": {
				Id:    "1",
				Name:  "Victor",
				Email: "victor@gaudiot.com",
			},
			"2": {
				Id:    "2",
				Name:  "Mylena",
				Email: "mylena@oliveira.com.br",
			},
			"3": {
				Id:    "3",
				Name:  "John Doe",
				Email: "john@doe.com",
			},
			"4": {
				Id:    "4",
				Name:  "Victor",
				Email: "victor@fake.com",
			},
		},
	}
}

func (s *stub) Connect(ctx context.Context) error {
	return nil
}

func (s *stub) Create(ctx context.Context, params *CreateStudentParams) (UserDTO, error) {
	newId := uuid.NewV4().String()
	user := UserDTO{
		Id:    newId,
		Name:  params.Name,
		Email: params.Email,
	}
	s.users[newId] = user
	return user, nil
}

func (s *stub) GetByID(ctx context.Context, id string) (UserDTO, error) {
	student, ok := s.users[id]
	if !ok {
		return UserDTO{}, ErrStudentNotFound
	}

	return student, nil
}

func (s *stub) GetUsers(ctx context.Context, params *GetUsersParams, pagination *repository.Pagination) (*repository.PaginationResponse[UserDTO], error) {
	filteredStudents := []UserDTO{}

	for _, user := range s.users {
		if params.Name != "" && !strings.HasPrefix(strings.ToLower(user.Name), strings.ToLower(params.Name)) {
			continue
		}

		filteredStudents = append(filteredStudents, user)
	}

	start := pagination.Page * pagination.Limit
	if start >= len(filteredStudents) {
		return nil, nil
	}
	end := min(start+pagination.Limit, len(filteredStudents))
	students := filteredStudents[start:end]

	totalPages := (len(s.users) + pagination.Limit - 1) / pagination.Limit
	hasNextPage := totalPages > (pagination.Page + 1)

	return &repository.PaginationResponse[UserDTO]{
		Data:        students,
		HasNextPage: hasNextPage,
		TotalPages:  totalPages,
	}, nil
}

func (s *stub) Close() {

}
