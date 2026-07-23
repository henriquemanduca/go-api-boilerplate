package dto

import "go-clean-api-boilerplate/usecase/dto"

// Item request/response DTOs. Copy this file (plus usecase/dto/base.go's Item
// entries, domain/model/item.go, and the Item usecase/handler/router) to add
// a new plain CRUD resource.
type CreateItemRequest struct {
	Name        string `json:"name" binding:"required,min=2"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type UpdateItemRequest struct {
	Name        string `json:"name" binding:"required,min=2"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type ItemResponse struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

func ToItemResponse(from dto.Item) ItemResponse {
	return ItemResponse{
		Id:          from.Id,
		Name:        from.Name,
		Description: from.Description,
		Enabled:     from.Enabled,
	}
}

func ToCreateItem(from CreateItemRequest) dto.CreateItem {
	return dto.CreateItem{
		Name:        from.Name,
		Description: from.Description,
		Enabled:     from.Enabled,
	}
}

func ToUpdateItem(from UpdateItemRequest) dto.UpdateItem {
	return dto.UpdateItem{
		Name:        from.Name,
		Description: from.Description,
		Enabled:     from.Enabled,
	}
}
