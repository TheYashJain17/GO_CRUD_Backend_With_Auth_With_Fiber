package repositories

import (
	"fmt"
	"sample_go_crud/models"

	"github.com/jmoiron/sqlx"
)

type ItemRepository interface {
	Create(i *models.Item) error
	GetById(id string) (*models.Item, error)
	ListByOwner(ownerId string) ([]*models.Item, error)
	Update(i *models.Item) error
	Delete(id string) error
}

type PostgresItemRepository struct {
	db *sqlx.DB
}

func NewPostgresItemRepo(db *sqlx.DB) *PostgresItemRepository {

	return &PostgresItemRepository{db: db}

}

func (p *PostgresItemRepository) Create(i *models.Item) error {

	query := "INSERT INTO items(owner_id,title,description) VALUES($1,$2,$3) RETURNING id, created_at"

	err := p.db.QueryRow(query, i.OwnerId, i.Title, i.Description).Scan(&i.ID, &i.CreatedAt)

	if err != nil {

		fmt.Println("The error we are getting is", err)
		return err

	}

	return nil

}

func (p *PostgresItemRepository) GetById(id string) (*models.Item, error) {

	var i models.Item

	query := "SELECT id,owner_id,title,description FROM items WHERE id = $1"

	if err := p.db.Get(&i, query, id); err != nil {

		fmt.Println("The err we are getting is", err)

		return nil, err
	}

	return &i, nil

}

func (p *PostgresItemRepository) ListByOwner(ownerId string) ([]*models.Item, error) {

	is := []*models.Item{}

	query := "SELECT id,owner_id,title,description FROM items WHERE owner_id=$1"

	if err := p.db.Select(&is, query, ownerId); err != nil {

		fmt.Println("The error we are getting is", err)

		return nil, err

	}

	return is, nil

}

func (p *PostgresItemRepository) Update(i *models.Item) error {

	query := "UPDATE items SET owner_id = $1, title = $2, description = $3 WHERE id = $4"

	_, err := p.db.Exec(query, i.OwnerId, i.Title, i.Description, i.ID)

	if err != nil {

		fmt.Println("The err we are getting is", err)
		return err

	}

	return nil

}

func (p *PostgresItemRepository) Delete(id string) error {

	query := "DELETE FROM items WHERE id = $1"

	_, err := p.db.Exec(query, id)

	if err != nil {

		fmt.Println("The error we are getting is", err)

		return err

	}

	return nil

}
