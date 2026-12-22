package main

import (
	"github.com/gofiber/fiber/v3"
	// "github.com/gofiber/fiber/v3/middleware/basicauth"
	"log"
	// "github.com/go-playground/validator/v10"
	"go-fiber-test/routes"
)

func main() {
	app := fiber.New()
	routes.SetupRoutes(app)
	log.Fatal(app.Listen(":3000"))
}