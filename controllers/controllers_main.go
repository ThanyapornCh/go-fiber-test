package controllers

import (
	"github.com/gofiber/fiber/v3"
	// "github.com/gofiber/fiber/v3/middleware/basicauth"
	"log"
	"github.com/go-playground/validator/v10"
	
	m "go-fiber-test/models"
)

func HelloTest(c fiber.Ctx) error {
	return c.SendString("Hello, World!")
}

func HelloTestV2(c fiber.Ctx) error {
	return c.SendString("Hello, World! V2")
}

func BindBodyTest(c fiber.Ctx) error {
	p := new(m.Person)

	if err := c.Bind().Body(&p); err != nil {
		return err
	}

	log.Println(p.Name) // john
	log.Println(p.Pass) // doe
	str := p.Name + p.Pass
	return c.JSON(str)
}

func ParamsTest(c fiber.Ctx) error {
	str := "hello ==> " + c.Params("name")
	return c.JSON(str)
}

func QueryTest(c fiber.Ctx) error {
	a := c.Query("search")
	str := "my search is  " + a
	return c.JSON(str)
}

func ValidatorTest(c fiber.Ctx) error {
	//Connect to database
	
	user := new(m.User)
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
}