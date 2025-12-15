package main

import (
	"database/sql"
	"fmt"
	db "gotask/db/sqlc"
	"gotask/internal/handler"
	"gotask/internal/logger"
	"gotask/internal/routes"
	"gotask/internal/service"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

const (
	dbDriver      = "postgres"
	dbSource      = "postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable"
	serverAddress = "0.0.0.0:8080"
)

func main() {
	logger.Init()
	defer logger.Log.Sync()

	conn, err := sql.Open(dbDriver, dbSource)
	if err != nil {
		logger.Log.Fatal(fmt.Sprintf("cannot connect to db: %v", err))
	}

	// Simple auto-migration
	migration, err := os.ReadFile("db/migrations/001_create_users_table.up.sql")
	if err != nil {
		logger.Log.Fatal(fmt.Sprintf("cannot read migration file: %v", err))
	}
	if _, err := conn.Exec(string(migration)); err != nil {
		logger.Log.Warn(fmt.Sprintf("migration failed (might already exist): %v", err))
	}

	store := db.New(conn)
	userService := service.NewUserService(store)
	userHandler := handler.NewUserHandler(userService)

	app := fiber.New()

	routes.SetupRoutes(app, userHandler)

	log.Fatal(app.Listen(serverAddress))
}
