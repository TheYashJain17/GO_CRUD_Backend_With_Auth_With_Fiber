package services

import (
	"errors"
	"fmt"
	"log"
	"sample_go_crud/models"
	"sample_go_crud/repositories"
	"sample_go_crud/utils"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Signup(name string, email string, password string) (*models.User, error)
	Login(email string, password string) (*LoginResponse, error)
	GetById(id string) (*models.User, error)
}

type LoginResponse struct {
	LoginToken string `json:"loginToken"`
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(r repositories.UserRepository) UserService {

	return &userService{repo: r}

}

var ErrInvalidCredentials = errors.New("invalid credentials")

func (s *userService) Signup(name string, email string, password string) (*models.User, error) {

	if name == "" || email == "" || password == "" {

		return nil, errors.New("Please Provide name,email and password")

	}

	// pwHash, err := utils.HashPassword(password)

	pwHash, err := utils.HashPasswordAsync(password)

	// fmt.Println("the password we are getting is", password)
	// pwHash, err := bcrypt.GenerateFromPassword([]byte(password), 6)
	// fmt.Println("the password hash we are getting is", pwHash)

	if err != nil {

		fmt.Println("The error we are getting is", err)
		return nil, err

	}

	user := &models.User{

		ID:           uuid.New().String(),
		Name:         name,
		Email:        email,
		PasswordHash: string(pwHash),
	}

	if err := s.repo.Create(user); err != nil {

		return nil, err

	}

	user.PasswordHash = ""
	return user, nil

}

func (s *userService) Login(email string, password string) (*LoginResponse, error) {

	if email == "" || password == "" {

		return nil, errors.New("please provide email and password")

	}

	u, err := s.repo.GetByEmail(email)

	if err != nil {

		return nil, ErrInvalidCredentials

	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {

		return nil, ErrInvalidCredentials

	}

	loginToken, err := utils.GenerateToken(u.ID, email)

	if err != nil {

		return nil, err

	}

	log.Println("The token value we are getting is", loginToken)

	return &LoginResponse{LoginToken: loginToken}, nil

}

func (s *userService) GetById(id string) (*models.User, error) {

	if id == "" {

		return nil, errors.New("please provide user id")

	}

	u, err := s.repo.GetById(id)

	if err != nil {

		return nil, err

	}

	u.PasswordHash = ""
	return u, nil

}
