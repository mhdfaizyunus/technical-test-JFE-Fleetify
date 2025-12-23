package main

import (
	"projectgolang/controllers"
	"projectgolang/database"
	"projectgolang/middleware" 
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	database.ConnectDB()
	app := fiber.New()
	app.Use(cors.New())

	app.Get("/", func(c *fiber.Ctx) error {
        return c.Redirect("/login.html")
    })

	app.Post("/register", controllers.Register)
	app.Post("/login", controllers.Login)

	api := app.Group("/api", middleware.AuthRequired)
	api.Get("/suppliers", controllers.GetSuppliers)       
	api.Post("/suppliers", controllers.CreateSupplier)
	
	api.Get("/items", controllers.GetItems)       
	api.Post("/items", controllers.CreateItem) 
	api.Post("/purchase", controllers.CreatePurchase)    

	app.Static("/", "./public")
	app.Listen(":3000")
}