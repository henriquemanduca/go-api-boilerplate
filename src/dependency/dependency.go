package dependency

import (
	"go-clean-api-boilerplate/config"
	"go-clean-api-boilerplate/domain/model"
	contractRepository "go-clean-api-boilerplate/domain/repository"
	database "go-clean-api-boilerplate/infra/persistence/database"
	infraRepository "go-clean-api-boilerplate/infra/persistence/repository"
)

func GetUserRepository(cfg *config.Config) contractRepository.UserRepository {
	return infraRepository.NewUserRepository(cfg)
}

func GetFileRepository(cfg *config.Config) contractRepository.FileRepository {
	var preloads []database.PreloadEntity = []database.PreloadEntity{}
	return infraRepository.NewBaseRepository[model.File](cfg, preloads)
}

func GetItemRepository(cfg *config.Config) contractRepository.ItemRepository {
	var preloads []database.PreloadEntity = []database.PreloadEntity{}
	return infraRepository.NewBaseRepository[model.Item](cfg, preloads)
}
