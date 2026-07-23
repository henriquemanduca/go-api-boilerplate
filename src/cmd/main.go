package main

import (
	"go-clean-api-boilerplate/api"
	"go-clean-api-boilerplate/config"
	"go-clean-api-boilerplate/infra/cache"
	database "go-clean-api-boilerplate/infra/persistence/database"
	"go-clean-api-boilerplate/infra/persistence/migration"
	"go-clean-api-boilerplate/pkg/logging"
)

// @securityDefinitions.apikey AuthBearer
// @in header
// @name Authorization
func main() {

	cfg := config.GetConfig()
	logger := logging.NewLogger(cfg)

	err := cache.InitRedis(cfg)
	defer cache.CloseRedis()
	if err != nil {
		logger.Fatal(logging.Redis, logging.Startup, err.Error(), nil)
	}

	err = database.InitDb(cfg)
	defer database.CloseDb()
	if err != nil {
		logger.Fatal(logging.Postgres, logging.Startup, err.Error(), nil)
	}
	migration.Up1()

	api.InitServer(cfg)
}
