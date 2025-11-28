package handlers

import (
	"log"
	"net/http"
	"sample_go_crud/models"
	"sample_go_crud/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type ItemHandler struct {
	svc services.ItemService
}

type CreateItemRequest struct {
	// OwnerId     string `json:"owner_id" binding:"required"`
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
}

type UpdateItemRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

var validateRequest = validator.New()

func NewServiceHandler(s services.ItemService) *ItemHandler {

	return &ItemHandler{svc: s}

}

func (h *ItemHandler) CreateItem(c *fiber.Ctx) error {

	var req CreateItemRequest

	if err := c.BodyParser(&req); err != nil {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})

	}
	if err := validateRequest.Struct(&req); err != nil {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})

	}

	userId := c.Locals("userId").(string)

	// i, err := h.svc.CreateItem(req.OwnerId, req.Title, req.Description)
	i, err := h.svc.CreateItem(userId, req.Title, req.Description)

	log.Println("The item we are getting is", i)

	if err != nil {

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})

	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"item": i})

}

func (h *ItemHandler) GetItemById(c *fiber.Ctx) error {

	id := c.Params("id")

	if id == "" {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "please provide item id"})

	}

	i, err := h.svc.GetItemById(id)

	if err != nil {

		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "item doesnt exist with this id"})

	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"item": i})

}

func (h *ItemHandler) ListOwnerItems(c *fiber.Ctx) error {

	userId := c.Locals("userId").(string)

	if userId == "" {

		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "please login first"})

	}

	items, err := h.svc.ListItemByOwner(userId)

	if err != nil {

		return c.Status(http.StatusOK).JSON(fiber.Map{"items": []*models.Item{}})

	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"items": items})

}

func (h *ItemHandler) UpdateItem(c *fiber.Ctx) error {

	itemId := c.Query("itemId")
	userId := c.Locals("userId").(string)

	if userId == "" {

		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "please login first"})

	}

	if itemId == "" {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "please provide item id"})

	}

	item, err := h.svc.GetItemById(itemId)

	if err != nil {

		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "there is no item with this id"})

	}

	if item.OwnerId != userId {

		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "you are not the owner of this item"})

	}

	var request UpdateItemRequest

	if err := c.BodyParser(&request); err != nil {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})

	}
	if err := validateRequest.Struct(&request); err != nil {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})

	}

	if request.Title != nil {

		item.Title = *request.Title

	}

	if request.Description != nil {

		item.Description = *request.Description

	}

	if err := h.svc.UpdateItem(item); err != nil {

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})

	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"item": item})

}

func (h *ItemHandler) DeleteItem(c *fiber.Ctx) error {

	userId := c.Locals("userId").(string)

	if userId == "" {

		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "please login first"})

	}

	itemId := c.Query("itemId")

	if itemId == "" {

		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "please provide item id"})

	}

	item, err := h.svc.GetItemById(itemId)

	if err != nil {

		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "item not found"})

	}

	if userId != item.OwnerId {

		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "you are not the owner of this item"})

	}

	if err := h.svc.DeleteItem(itemId); err != nil {

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})

	}

	return c.SendStatus(http.StatusNoContent)

}
