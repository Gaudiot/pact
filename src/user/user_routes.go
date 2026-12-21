package user

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	user_repository "github.com/pact/core/database/repository/user"
	"github.com/pact/core/utils"
)

type userRouter struct {
	userService UserService
}

func NewUserRouter(userService *UserService) *userRouter {
	return &userRouter{userService: *userService}
}

func (router *userRouter) Router(r chi.Router) {
	r.Get("/id/{ID}", router.handleGetUser)
	r.Get("/", router.handleListUsers)
	r.Post("/", router.handleCreateUser)
}

type handleGetUserResponse struct {
	User userResponse `json:"user"`
}

func (router *userRouter) handleGetUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "ID")

	user, err := router.userService.GetUser(r.Context(), userID)
	if err != nil {
		if errors.Is(err, user_repository.ErrStudentNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := handleGetUserResponse{
		User: userResponse{
			Id:    user.Id,
			Name:  user.Name,
			Email: user.Email,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

type handleListUsersResponse struct {
	Users []userResponse `json:"users"`
}

func (router *userRouter) handleListUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	params := &user_repository.GetUsersParams{}

	if name := query.Get("name"); name != "" {
		params.Name = name
	}

	page, limit, err := utils.ParsePagination(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	users, err := router.userService.ListUsers(
		r.Context(),
		ListUserParams{
			Name:  params.Name,
			Page:  page,
			Limit: limit,
		},
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	resp := []userResponse{}
	for _, user := range users {
		resp = append(resp, userResponse{
			Id:    user.Id,
			Name:  user.Name,
			Email: user.Email,
		})
	}

	response := handleListUsersResponse{
		Users: resp,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

type handleCreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type handleCreateUserResponse struct {
	User userResponse `json:"user"`
}

func (router *userRouter) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req handleCreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Email == "" {
		http.Error(w, errors.New("").Error(), http.StatusBadRequest)
		return
	}

	user, err := router.userService.CreateUser(r.Context(), req.Name, req.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := handleCreateUserResponse{
		User: userResponse{
			Id:    user.Id,
			Name:  user.Name,
			Email: user.Email,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// Improve later

type userResponse struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
