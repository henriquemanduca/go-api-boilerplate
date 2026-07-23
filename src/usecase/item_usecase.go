package usecase

import (
	"context"

	"go-clean-api-boilerplate/config"
	"go-clean-api-boilerplate/domain/filter"
	model "go-clean-api-boilerplate/domain/model"
	"go-clean-api-boilerplate/domain/repository"
	"go-clean-api-boilerplate/usecase/dto"
)

// ItemUsecase is the sample usecase paired with model.Item. Copy this file
// when adding a new resource that is a plain CRUD entity.
type ItemUsecase struct {
	base *BaseUsecase[model.Item, dto.CreateItem, dto.UpdateItem, dto.Item]
}

func NewItemUsecase(cfg *config.Config, repository repository.ItemRepository) *ItemUsecase {
	return &ItemUsecase{
		base: NewBaseUsecase[model.Item, dto.CreateItem, dto.UpdateItem, dto.Item](cfg, repository),
	}
}

// Create
func (u *ItemUsecase) Create(ctx context.Context, req dto.CreateItem) (dto.Item, error) {
	return u.base.Create(ctx, req)
}

// Update
func (u *ItemUsecase) Update(ctx context.Context, id int, req dto.UpdateItem) (dto.Item, error) {
	return u.base.Update(ctx, id, req)
}

// Delete
func (u *ItemUsecase) Delete(ctx context.Context, id int) error {
	return u.base.Delete(ctx, id)
}

// Get By Id
func (u *ItemUsecase) GetById(ctx context.Context, id int) (dto.Item, error) {
	return u.base.GetById(ctx, id)
}

// Get By Filter
func (u *ItemUsecase) GetByFilter(ctx context.Context, req filter.PaginationInputWithFilter) (*filter.PagedList[dto.Item], error) {
	return u.base.GetByFilter(ctx, req)
}
