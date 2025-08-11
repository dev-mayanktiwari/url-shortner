package service

import (
	"golang.org/x/crypto/bcrypt"

	"github.com/dev-mayanktiwari/url-shortner/internal/auth-service/model"
	"github.com/dev-mayanktiwari/url-shortner/internal/auth-service/repository"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) RegisterUser(email, password, username string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &model.User{
		Email:    email,
		Username: username,
		Password: string(hash),
	}

	return s.userRepo.CreateUser(user)
}

func (s *AuthService) Authenticate(email, password string) (*model.User, error) {
	user, err := s.userRepo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, err
	}
	return user, nil
}
