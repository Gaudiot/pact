package user_repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pact/core/database/repository"
)

var _ Interface = &pgxImpl{}

type pgxImpl struct {
	databaseUrl string
	pool        *pgxpool.Pool
}

func NewPgxImpl(databaseURL string) Interface {
	return &pgxImpl{
		databaseUrl: databaseURL,
	}
}

func (sr *pgxImpl) Connect(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, sr.databaseUrl)
	if err != nil {
		return err
	}

	err = pool.Ping(ctx)
	if err != nil {
		return err
	}

	sr.pool = pool

	return nil
}

func (sr *pgxImpl) Create(ctx context.Context, params *CreateStudentParams) (UserDTO, error) {
	query := `
	 INSERT INTO users (name, email)
	 VALUES ($1, $2)
	 RETURNING *
	`
	row := sr.pool.QueryRow(ctx, query, params.Name, params.Email)
	var user UserDTO
	err := row.Scan(
		&user.Id,
		&user.Name,
		&user.Email,
	)
	if err != nil {
		return user, err
	}
	return user, nil
}

func (sr *pgxImpl) GetByID(ctx context.Context, id string) (UserDTO, error) {
	query := `
		SELECT * 
		FROM users 
		WHERE id = $1
	`
	row := sr.pool.QueryRow(ctx, query, id)
	var user UserDTO
	err := row.Scan(
		&user.Id,
		&user.Name,
		&user.Email,
	)
	if err == pgx.ErrNoRows {
		return user, ErrStudentNotFound
	}
	if err != nil {
		return user, err
	}

	return user, nil
}

func (sr *pgxImpl) GetUsers(ctx context.Context, params *GetUsersParams, pagination *repository.Pagination) (*repository.PaginationResponse[UserDTO], error) {
	query := `
		SELECT *
		FROM users
		WHERE 1=1
	`
	args := []any{}

	if params.Name != "" {
		args = append(args, "%"+params.Name+"%")
		query += fmt.Sprintf(" AND name ILIKE $%d", len(args))
	}

	args = append(args, pagination.Limit)
	query += fmt.Sprintf(" ORDER BY id LIMIT $%d", len(args))

	args = append(args, pagination.Page*pagination.Limit)
	query += fmt.Sprintf(" OFFSET $%d", len(args))

	rows, err := sr.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	countQuery := `
		SELECT COUNT(*)
		FROM users
		WHERE 1=1
	`
	countArgs := []any{}
	if params.Name != "" {
		countArgs = append(countArgs, "%"+params.Name+"%")
		countQuery += fmt.Sprintf(" AND name ILIKE $%d", len(countArgs))
	}
	var total int

	err = sr.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, err
	}

	users := []UserDTO{}
	for rows.Next() {
		var user UserDTO

		err := rows.Scan(
			&user.Id,
			&user.Name,
			&user.Email,
		)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	totalPages := (total + pagination.Limit - 1) / pagination.Limit
	hasNextPage := totalPages > (pagination.Page + 1)

	return &repository.PaginationResponse[UserDTO]{
		Data:        users,
		HasNextPage: hasNextPage,
		TotalPages:  totalPages,
	}, nil
}

func (sr *pgxImpl) Close() {
	if sr.pool != nil {
		sr.pool.Close()
	}
}
