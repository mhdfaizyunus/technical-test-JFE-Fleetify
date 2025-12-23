package controllers

import (
	"projectgolang/database"
	"projectgolang/models"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type PurchaseRequest struct {
	SupplierID uint `json:"supplier_id"`
	Items      []struct {
		ItemID uint `json:"item_id"`
		Qty    int  `json:"qty"`
	} `json:"items"`
}

func CreatePurchase(c *fiber.Ctx) error {
	var req PurchaseRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Format data salah"})
	}

	userToken := c.Locals("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)
	userID := uint(claims["user_id"].(float64))

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var grandTotal float64 = 0

		purchase := models.Purchasing{
			Date:       time.Now(),
			SupplierID: req.SupplierID,
			UserID:     userID,
		}
		if err := tx.Create(&purchase).Error; err != nil {
			return err
		}

		for _, itemReq := range req.Items {
			var item models.Item
			if err := tx.First(&item, itemReq.ItemID).Error; err != nil {
				return err
			}

			subTotal := float64(itemReq.Qty) * item.Price
			grandTotal += subTotal

			detail := models.PurchasingDetail{
				PurchasingID: purchase.ID,
				ItemID:       item.ID,
				Qty:          itemReq.Qty,
				SubTotal:     subTotal,
			}
			if err := tx.Create(&detail).Error; err != nil {
				return err
			}

			if err := tx.Model(&item).Update("stock", item.Stock-itemReq.Qty).Error; err != nil {
				return err
			}
		}

		return tx.Model(&purchase).Update("grand_total", grandTotal).Error
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Transaksi Gagal: " + err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Transaksi Pembelian Berhasil Disimpan!"})
}