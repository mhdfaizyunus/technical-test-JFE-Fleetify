package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func AuthRequired(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(401).JSON(fiber.Map{"message": "Harus menyertakan token"})
	}

	tokenString := authHeader[7:] 
	
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte("rahasia_negara_123"), nil 
	})

	if err != nil || !token.Valid {
		return c.Status(401).JSON(fiber.Map{"message": "Token tidak valid"})
	}

	c.Locals("user", token)
	return c.Next() 
}