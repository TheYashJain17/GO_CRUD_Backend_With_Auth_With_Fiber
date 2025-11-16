package repositories

import (
	"errors"
	"sample_go_crud/models"
)

var ErrUserNotFound = errors.New("User not found")
var ErrEmailExists = errors.New("Email Already Exist")

type UserRepository interface {
	Create(u *models.User) error
	GetByEmail(email string) (*models.User, error)
	GetById(id string) (*models.User, error)
}
