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

	query := "INSERT INTO items(id,ownerid,title,description) VALUES($1,$2,$3,$4)"

	_, err := p.db.Exec(query, i.ID, i.OwnerId, i.Title, i.Description)

	if err != nil {

		fmt.Println("The error we are getting is", err)
		return err

	}
	return nil

}

func (p *PostgresItemRepository) GetById(id string) (*models.Item, error) {

	var i models.Item

	query := "SELECT id,ownerid,title,description FROM items WHERE id = $1"

	if err := p.db.Get(&i, query, id); err != nil {

		fmt.Println("The err we are getting is", err)

		return nil, err
	}

	return &i, nil

}

func (p *PostgresItemRepository) ListByOwner(ownerId string) ([]*models.Item, error) {

	is := []*models.Item{}

	query := "SELECT id,ownerid,title,description FROM items WHERE ownerid=$1"

	if err := p.db.Select(&is, query, ownerId); err != nil {

		fmt.Println("The error we are getting is", err)

		return nil, err

	}

	return is, nil

}

func (p *PostgresItemRepository) Update(i *models.Item) error {

	query := "UPDATE items SET ownerid = $1, title = $2, description = $3 WHERE id = $4"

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
