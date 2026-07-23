package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"go-clean-api-boilerplate/config"
	database "go-clean-api-boilerplate/infra/persistence/database"
	migrationfiles "go-clean-api-boilerplate/infra/persistence/migration"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}

	cfg := config.GetConfig()
	if err := database.InitDb(cfg); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	sqlDB, err := database.GetDb().DB()
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}

	sourceDriver, err := iofs.New(migrationfiles.Files, ".")
	if err != nil {
		return fmt.Errorf("open embedded migrations: %w", err)
	}

	databaseDriver, err := migratepostgres.WithInstance(sqlDB, &migratepostgres.Config{})
	if err != nil {
		return fmt.Errorf("initialize postgres migration driver: %w", err)
	}

	runner, err := migrate.NewWithInstance("iofs", sourceDriver, "postgres", databaseDriver)
	if err != nil {
		return fmt.Errorf("initialize migration runner: %w", err)
	}
	defer runner.Close()

	switch args[0] {
	case "up":
		err = migrateUp(runner, args[1:])
	case "down":
		err = migrateDown(runner, args[1:])
	case "version":
		return printVersion(runner)
	default:
		return usageError()
	}

	if errors.Is(err, migrate.ErrNoChange) {
		log.Println("No pending migrations")
		return nil
	}
	if err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	log.Println("Migrations completed")
	return nil
}

func migrateUp(runner *migrate.Migrate, args []string) error {
	if len(args) == 0 {
		return runner.Up()
	}

	steps, err := parseSteps(args)
	if err != nil {
		return err
	}
	return runner.Steps(steps)
}

func migrateDown(runner *migrate.Migrate, args []string) error {
	steps := 1
	if len(args) > 0 {
		var err error
		steps, err = parseSteps(args)
		if err != nil {
			return err
		}
	}
	return runner.Steps(-steps)
}

func parseSteps(args []string) (int, error) {
	if len(args) != 1 {
		return 0, usageError()
	}

	steps, err := strconv.Atoi(args[0])
	if err != nil || steps < 1 {
		return 0, fmt.Errorf("steps must be a positive integer")
	}
	return steps, nil
}

func printVersion(runner *migrate.Migrate) error {
	version, dirty, err := runner.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		fmt.Println("version: none, dirty: false")
		return nil
	}
	if err != nil {
		return fmt.Errorf("read migration version: %w", err)
	}

	fmt.Printf("version: %d, dirty: %t\n", version, dirty)
	return nil
}

func usageError() error {
	return errors.New("usage: migrate up [steps] | down [steps] | version")
}
