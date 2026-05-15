package propage

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetProPage(c fiber.Ctx) error {
	return c.JSON(store.UpgradeToProPostData)
}
