package service

import (
	"context"
	db "gotask/db/sqlc"
	"gotask/internal/models"
	"time"
)

type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error)
	GetUser(ctx context.Context, id int32) (*models.UserResponse, error)
	ListUsers(ctx context.Context) ([]models.UserResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userService struct {
	q *db.Queries
}

func NewUserService(q *db.Queries) UserService {
	return &userService{q: q}
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return nil, err
	}

	arg := db.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	}

	user, err := s.q.CreateUser(ctx, arg)
	if err != nil {
		return nil, err
	}

	return mapUserToResponse(user), nil
}

func (s *userService) GetUser(ctx context.Context, id int32) (*models.UserResponse, error) {
	user, err := s.q.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}

	return mapUserToResponse(user), nil
}

func (s *userService) ListUsers(ctx context.Context) ([]models.UserResponse, error) {
	users, err := s.q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	var response []models.UserResponse
	for _, user := range users {
		response = append(response, *mapUserToResponse(user))
	}

	return response, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return nil, err
	}

	arg := db.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	}

	user, err := s.q.UpdateUser(ctx, arg)
	if err != nil {
		return nil, err
	}

	return mapUserToResponse(user), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	return s.q.DeleteUser(ctx, id)
}

func mapUserToResponse(user db.User) *models.UserResponse {
	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
		Age:  calculateAge(user.Dob),
	}
}

func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		age--
	}
	return age
}
