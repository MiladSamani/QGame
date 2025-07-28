package userservice

import (
	"QuestionGame/entity"
	"QuestionGame/pkg/phonenumber"
	"fmt"
)

type Repository interface {
	IsPhoneNumberUnique(phone string) (bool, error)
	Register(user entity.User) (entity.User, error)
}

type Service struct {
	repo Repository
}

type RegisterRequest struct {
	Name        string
	PhoneNumber string
}

type RegisterResponse struct {
	User entity.User
}

func (s Service) Register(req RegisterRequest) (RegisterResponse, error) {
	// Todo - We should verify phone number by verification code

	// Validate phone number
	if !phonenumber.IsValid(req.PhoneNumber) {
		return RegisterResponse{}, fmt.Errorf("phone number is not valid")
	}

	// Check uniqueness
	isUnique, err := s.repo.IsPhoneNumberUnique(req.PhoneNumber)
	if err != nil {
		return RegisterResponse{}, fmt.Errorf("unexpected error: %w", err)
	}
	if !isUnique {
		return RegisterResponse{}, fmt.Errorf("phone number is not unique")
	}

	// Validate name
	if len(req.Name) < 3 {
		return RegisterResponse{}, fmt.Errorf("name length should be greater than 3")
	}

	// Create user
	user := entity.User{
		ID:          0, // assuming the DB auto-generates ID
		Name:        req.Name,
		PhoneNumber: req.PhoneNumber,
	}
	createdUser, err := s.repo.Register(user)
	if err != nil {
		return RegisterResponse{}, fmt.Errorf("unexpected error: %w", err)
	}

	// Return User
	return RegisterResponse{User: createdUser}, nil
}
