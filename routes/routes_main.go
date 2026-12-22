package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/basicauth"
	// "log"
	// "github.com/go-playground/validator/v10"
	"go-fiber-test/controllers"
)

func SetupRoutes(app *fiber.App) {
	app.Use(basicauth.New(basicauth.Config{
		// Provide a minimal config
	

    Users: map[string]string{
               // "doe" hashed using SHA-256
			   "john":  "{SHA256}eZ75KhGvkY4/t0HfQpNPO1aO0tk6wd908bjUGieTKm8=",
			   // "123456" hashed using bcrypt
			   "admin": "$2a$10$gTYwCN66/tBRoCr3.TXa1.v1iyvwIF7GRBqxzv7G.AHLMt/owXrp.",
	   
    },
	}))

	// api/v1
	api := app.Group("/api")
	v1 := api.Group("/v1")
	v1.Get("/", controllers.HelloTest)
	v1.Post("/", controllers.BindBodyTest)
	v1.Get("/user/:name", controllers.ParamsTest)
	v1.Post("/inet", controllers.QueryTest)
	v1.Post("/valid", controllers.ValidatorTest) 

	v2 := api.Group("/v2")
	v2.Get("/", controllers.HelloTestV2)

}

