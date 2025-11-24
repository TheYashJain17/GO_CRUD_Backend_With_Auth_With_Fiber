package handlers

import (
	"log"
	"net/http"
	"sample_go_crud/models"
	"sample_go_crud/services"

	"github.com/gin-gonic/gin"
)

type ItemHandler struct {
	svc services.ItemService
}

type CreateItemRequest struct {
	// OwnerId     string `json:"owner_id" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type UpdateItemRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

func NewServiceHandler(s services.ItemService) *ItemHandler {

	return &ItemHandler{svc: s}

}

func (h *ItemHandler) CreateItem(c *gin.Context) {

	var req CreateItemRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		log.Println("The error we are getting on line 39 in create item is", err)

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	}

	userId := c.GetString("userId")

	// i, err := h.svc.CreateItem(req.OwnerId, req.Title, req.Description)
	i, err := h.svc.CreateItem(userId, req.Title, req.Description)

	log.Println("The item we are getting is", i)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return

	}

	c.JSON(http.StatusCreated, gin.H{"item": i})

}

func (h *ItemHandler) GetItemById(c *gin.Context) {

	id := c.Param("id")

	if id == "" {

		c.JSON(http.StatusBadRequest, gin.H{"error": "please provide item id"})
		return

	}

	i, err := h.svc.GetItemById(id)

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{"error": "item doesnt exist with this id"})
		return

	}

	c.JSON(http.StatusOK, gin.H{"item": i})

}

func (h *ItemHandler) ListOwnerItems(c *gin.Context) {

	userId := c.GetString("userId")

	if userId == "" {

		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return

	}

	items, err := h.svc.ListItemByOwner(userId)

	if err != nil {

		c.JSON(http.StatusOK, gin.H{"items": []*models.Item{}})
		return

	}

	c.JSON(http.StatusOK, gin.H{"items": items})

}

func (h *ItemHandler) UpdateItem(c *gin.Context) {

	itemId := c.Query("itemId")
	userId := c.GetString("userId")

	if userId == "" {

		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return

	}

	if itemId == "" {

		c.JSON(http.StatusBadRequest, gin.H{"error": "please provide item id"})
		return

	}

	item, err := h.svc.GetItemById(itemId)

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{"error": "there is no item with this id"})
		return

	}

	if item.OwnerId != userId {

		c.JSON(http.StatusForbidden, gin.H{"error": "you are not the owner of this item"})
		return

	}

	var request UpdateItemRequest

	if err := c.ShouldBindJSON(&request); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	}

	if request.Title != nil {

		item.Title = *request.Title

	}

	if request.Description != nil {

		item.Description = *request.Description

	}

	if err := h.svc.UpdateItem(item); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return

	}

	c.JSON(http.StatusOK, gin.H{"item": item})

}

func (h *ItemHandler) DeleteItem(c *gin.Context) {

	userId := c.GetString("userId")

	if userId == "" {

		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return

	}

	itemId := c.Query("itemId")

	if itemId == "" {

		c.JSON(http.StatusBadRequest, gin.H{"error": "please provide item id"})
		return

	}

	item, err := h.svc.GetItemById(itemId)

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return

	}

	if userId != item.OwnerId {

		c.JSON(http.StatusForbidden, gin.H{"error": "you are not the owner of this item"})
		return

	}

	if err := h.svc.DeleteItem(itemId); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		return

	}

	c.Status(http.StatusNoContent)

}
