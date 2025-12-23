package controllers

import (
	"projectgolang/database"
	"projectgolang/models"
	"github.com/gofiber/fiber/v2"
)

func GetItems(c *fiber.Ctx) error {
	var items []models.Item
	database.DB.Find(&items)
	return c.JSON(items)
}

func CreateItem(c *fiber.Ctx) error {
	var item models.Item
	if err := c.BodyParser(&item); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Input tidak valid"})
	}

	database.DB.Create(&item)
	return c.JSON(fiber.Map{"message": "Barang berhasil ditambah", "data": item})
}