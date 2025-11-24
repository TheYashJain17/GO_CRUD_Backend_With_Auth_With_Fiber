package services

import (
	"errors"
	"log"
	"sample_go_crud/models"
	"sample_go_crud/repositories"
)

type ItemService interface {
	CreateItem(OwnerId string, Title string, Description string) (*models.Item, error)
	GetItemById(id string) (*models.Item, error)
	ListItemByOwner(ownerId string) ([]*models.Item, error)
	UpdateItem(i *models.Item) error
	DeleteItem(id string) error
}

type itemService struct {
	repo repositories.ItemRepository
}

func NewItemService(r repositories.ItemRepository) ItemService {

	return &itemService{repo: r}

}

func (s *itemService) CreateItem(OwnerId string, Title string, Description string) (*models.Item, error) {

	it := &models.Item{

		OwnerId:     OwnerId,
		Title:       Title,
		Description: Description,
	}

	log.Println("The item data we are getting is", it)

	if err := s.repo.Create(it); err != nil {

		log.Println("Thre error we are getting is", err)
		return nil, err

	}

	return it, nil

}

func (s *itemService) GetItemById(id string) (*models.Item, error) {

	if id == "" {

		return nil, errors.New("please provide item id")

	}

	i, err := s.repo.GetById(id)

	if err != nil {

		log.Println("the error we are getting is", err)
		return nil, err

	}

	return i, nil

}

func (s *itemService) ListItemByOwner(ownerId string) ([]*models.Item, error) {

	if ownerId == "" {

		return nil, errors.New("please provide ownerid")

	}

	items, err := s.repo.ListByOwner(ownerId)

	if err != nil {

		log.Println("The error we are getting is", err)
		return nil, err

	}

	return items, nil

}

func (s *itemService) UpdateItem(i *models.Item) error {

	if err := s.repo.Update(i); err != nil {

		log.Println("The error we are getting is", err)
		return err

	}

	return nil

}

func (s *itemService) DeleteItem(id string) error {

	if id == "" {

		return errors.New("please provide item id")

	}

	if err := s.repo.Delete(id); err != nil {

		log.Println("The error we are getting is", err)
		return err

	}

	return nil

}
