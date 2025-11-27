package main

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/vishwakarma-setu-payment/config"
	"github.com/vishwakarma-setu-payment/routes"
)

func main() {
	_ = godotenv.Load()

	e := echo.New()

	// Connect DB
	config.ConnectDatabase()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Routes
	routes.RegisterRoutes(e)

	// Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "1327"
	}
	e.Logger.Fatal(e.Start(":" + port))
}