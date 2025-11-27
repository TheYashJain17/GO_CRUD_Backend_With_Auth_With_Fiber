package repositories

import (
	"errors"
	"sample_go_crud/models"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

var ErrEmailExists = errors.New("email already exists")
var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	Create(u *models.User) error
	GetByEmail(email string) (*models.User, error)
	GetById(id string) (*models.User, error)
}

type PostgresUserRepository struct {
	db *sqlx.DB
}

func NewPostgresUserRepo(db *sqlx.DB) *PostgresUserRepository {

	return &PostgresUserRepository{db: db}

}

func (p *PostgresUserRepository) Create(u *models.User) error {

	query := "INSERT INTO users(name,email,password) VALUES($1,$2,$3) RETURNING id, created_at"

	err := p.db.QueryRow(query, u.Name, u.Email, u.PasswordHash).Scan(&u.ID, &u.CreatedAt)

	if err != nil {

		if pgErr, ok := err.(*pq.Error); ok && pgErr.Code == "23505" {
			return ErrEmailExists
		}
		return err

	}

	return nil

}

func (p *PostgresUserRepository) GetByEmail(email string) (*models.User, error) {

	var u models.User

	query := "SELECT id,name,email,password FROM users WHERE email = $1"

	if err := p.db.Get(&u, query, email); err != nil {

		return nil, ErrUserNotFound

	}

	return &u, nil

}

func (p *PostgresUserRepository) GetById(id string) (*models.User, error) {

	var u models.User

	query := "SELECT id,name,email,password FROM users WHERE id = $1"

	if err := p.db.Get(&u, query, id); err != nil {

		return nil, ErrUserNotFound

	}

	return &u, nil

}
