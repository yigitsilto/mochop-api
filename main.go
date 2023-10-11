package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"githup.com/mochop/database"
	"githup.com/mochop/entities"
	"githup.com/mochop/routers"
	"log"
)

func main() {
	app := fiber.New()
	loadEnv()
	loadDatabase()

	routers.SetupAuthRoutes(app)

	log.Fatal(app.Listen(":9003"))
}

func loadDatabase() {
	database.Connect()
	err := database.Database.AutoMigrate(&entities.User{}, &entities.UserAddress{})

	if err != nil {
		return
	}

}

func loadEnv() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}
