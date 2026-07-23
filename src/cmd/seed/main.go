package main

import (
	"log"

	"go-clean-api-boilerplate/config"
	database "go-clean-api-boilerplate/infra/persistence/database"
	"go-clean-api-boilerplate/infra/persistence/seed"
)

func main() {
	cfg := config.GetConfig()
	if err := database.InitDb(cfg); err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer database.CloseDb()

	if err := seed.Run(database.GetDb()); err != nil {
		log.Fatalf("seed database: %v", err)
	}

	log.Println("Database seed completed")
}
