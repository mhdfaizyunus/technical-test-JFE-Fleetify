package controllers

import (
	"projectgolang/database"
	"projectgolang/models"
	"github.com/gofiber/fiber/v2"
)

func CreateSupplier(c *fiber.Ctx) error {
	var supplier models.Supplier
	if err := c.BodyParser(&supplier); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Input tidak valid"})
	}

	if err := database.DB.Create(&supplier).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Gagal menambah supplier ke database"})
	}

	return c.JSON(fiber.Map{
		"message": "Supplier berhasil ditambah",
		"data":    supplier,
	})
}

func GetSuppliers(c *fiber.Ctx) error {
	var suppliers []models.Supplier
	database.DB.Find(&suppliers)
	return c.JSON(suppliers)
}