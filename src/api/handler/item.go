package handler

import (
	"github.com/gin-gonic/gin"

	"go-clean-api-boilerplate/api/dto"
	_ "go-clean-api-boilerplate/api/helper"
	"go-clean-api-boilerplate/config"
	"go-clean-api-boilerplate/dependency"
	_ "go-clean-api-boilerplate/domain/filter"
	"go-clean-api-boilerplate/usecase"
)

// ItemHandler is the sample handler paired with model.Item, demonstrating the
// full generic CRUD stack. Copy this file when adding a new plain CRUD resource.
type ItemHandler struct {
	usecase *usecase.ItemUsecase
}

func NewItemHandler(cfg *config.Config) *ItemHandler {
	return &ItemHandler{
		usecase: usecase.NewItemUsecase(cfg, dependency.GetItemRepository(cfg)),
	}
}

// CreateItem godoc
// @Summary Create an Item
// @Description Create an Item
// @Tags Items
// @Accept json
// @produces json
// @Param Request body dto.CreateItemRequest true "Create an Item"
// @Success 201 {object} helper.BaseHttpResponse{result=dto.ItemResponse} "Item response"
// @Failure 400 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/items/ [post]
// @Security AuthBearer
func (h *ItemHandler) Create(c *gin.Context) {
	Create(c, dto.ToCreateItem, dto.ToItemResponse, h.usecase.Create)
}

// UpdateItem godoc
// @Summary Update an Item
// @Description Update an Item
// @Tags Items
// @Accept json
// @produces json
// @Param id path int true "Id"
// @Param Request body dto.UpdateItemRequest true "Update an Item"
// @Success 200 {object} helper.BaseHttpResponse{result=dto.ItemResponse} "Item response"
// @Failure 400 {object} helper.BaseHttpResponse "Bad request"
// @Failure 404 {object} helper.BaseHttpResponse "Not found"
// @Router /v1/items/{id} [put]
// @Security AuthBearer
func (h *ItemHandler) Update(c *gin.Context) {
	Update(c, dto.ToUpdateItem, dto.ToItemResponse, h.usecase.Update)
}

// DeleteItem godoc
// @Summary Delete an Item
// @Description Delete an Item
// @Tags Items
// @Accept json
// @produces json
// @Param id path int true "Id"
// @Success 200 {object} helper.BaseHttpResponse "response"
// @Failure 400 {object} helper.BaseHttpResponse "Bad request"
// @Failure 404 {object} helper.BaseHttpResponse "Not found"
// @Router /v1/items/{id} [delete]
// @Security AuthBearer
func (h *ItemHandler) Delete(c *gin.Context) {
	Delete(c, h.usecase.Delete)
}

// GetItem godoc
// @Summary Get an Item
// @Description Get an Item
// @Tags Items
// @Accept json
// @produces json
// @Param id path int true "Id"
// @Success 200 {object} helper.BaseHttpResponse{result=dto.ItemResponse} "Item response"
// @Failure 400 {object} helper.BaseHttpResponse "Bad request"
// @Failure 404 {object} helper.BaseHttpResponse "Not found"
// @Router /v1/items/{id} [get]
// @Security AuthBearer
func (h *ItemHandler) GetById(c *gin.Context) {
	GetById(c, dto.ToItemResponse, h.usecase.GetById)
}

// GetItems godoc
// @Summary Get Items
// @Description Get Items
// @Tags Items
// @Accept json
// @produces json
// @Param Request body filter.PaginationInputWithFilter true "Request"
// @Success 200 {object} helper.BaseHttpResponse{result=filter.PagedList[dto.ItemResponse]} "Item response"
// @Failure 400 {object} helper.BaseHttpResponse "Bad request"
// @Router /v1/items/get-by-filter [post]
// @Security AuthBearer
func (h *ItemHandler) GetByFilter(c *gin.Context) {
	GetByFilter(c, dto.ToItemResponse, h.usecase.GetByFilter)
}
