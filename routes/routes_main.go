package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/basicauth"
	"log"
	"github.com/go-playground/validator/v10"
	"go-fiber-api/controllers"
)

func SetupRoutes(app fiber.App) {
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

	v1.Get("/user/:name", func(c fiber.Ctx) error {
		str := "hello ==> " + c.Params("name")
		return c.JSON(str)
	})

	v1.Post("/inet", func(c fiber.Ctx) error {
        a := c.Query("search")
        str := "my search is  " + a
        return c.JSON(str)
    })

	v1.Post("/valid", func(c fiber.Ctx) error {
		//Connect to database
		type User struct {
			Name     string `json:"name" validate:"required,min=3,max=32"`
			IsActive *bool  `json:"is_active" validate:"required"`
			Email    string `json:"email,omitempty" validate:"required,email,min=3,max=32"`
		}
		user := new(User)
		if err := c.Bind().Body(&user); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
		validate := validator.New()
		errors := validate.Struct(user)
		if errors != nil {
			return c.Status(fiber.StatusBadRequest).JSON(errors.Error())
		}
		return c.JSON(user)
	}) 
}