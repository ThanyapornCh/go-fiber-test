package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/basicauth"
	"log"
	"github.com/go-playground/validator/v10"
	"go-fiber-api/controllers"
)

func HelloTest(c fiber.Ctx) error {
	return c.SendString("Hello, World!")
}

type Person struct {
	Name string `json:"name"`
	Pass string `json:"pass"`
}

func BindBodyTest(c fiber.Ctx) error {
	p := new(Person)

	if err := c.Bind().Body(&p); err != nil {
		return err
	}

	log.Println(p.Name) // john
	log.Println(p.Pass) // doe
	str := p.Name + p.Pass
	return c.JSON(str)
}