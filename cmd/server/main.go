package main

import (
	"go-user-service/config"
	"go-user-service/db/sqlc"
	"go-user-service/internal/handler"
	"go-user-service/internal/logger"
	"go-user-service/internal/middleware"
	"go-user-service/internal/routes"
	"database/sql"
	"log"
	

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func main() {
	// 1. Initialize Zap Logger
	logger.Init()
	defer logger.Log.Sync()

	// 2. Determine Database Host
	dbHost := config.GetDBHost()

	
	connStr := "postgresql://postgres:sql@006@" + dbHost + ":5432/postgres?sslmode=disable"
	conn, err := sql.Open("postgres", connStr)
	if err != nil {
		logger.Log.Fatal("cannot connect to db", zap.Error(err))
	}
	defer conn.Close()

	if err := conn.Ping(); err != nil {
		logger.Log.Fatal("database is unreachable", zap.Error(err))
	}

	
	queries := db.New(conn)

	userHandler := handler.NewUserHandler(queries)

	
	app := fiber.New(fiber.Config{
		AppName: "Age Calculator API",
	})

	//  Apply Middleware
	app.Use(requestid.New())
	app.Use(middleware.RequestLogger())

	
	routes.Setup(app, userHandler)

	//  Start Server
	logger.Log.Info("Starting server on port 3000")
	log.Fatal(app.Listen(":3000"))
}