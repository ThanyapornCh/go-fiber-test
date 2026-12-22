package main

import (
	"github.com/gofiber/fiber/v3"
	// "github.com/gofiber/fiber/v3/middleware/basicauth"
	"log"
	// "github.com/go-playground/validator/v10"
	"go-fiber-test/routes"
	"go-fiber-test/database"
	"fmt"
	"gorm.io/gorm"
	"gorm.io/driver/mysql"
	m "go-fiber-test/models"

)

func initDatabase() {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		"root",
		"",
		"127.0.0.1",
		"3306",
		"golang_test",
	)
	var err error
	database.DBConn, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	fmt.Println("Database connected!")
	database.DBConn.AutoMigrate(&m.Dogs{})
 } 

func main() {
	app := fiber.New()
	initDatabase()
	routes.SetupRoutes(app)
	log.Fatal(app.Listen(":3000"))
}