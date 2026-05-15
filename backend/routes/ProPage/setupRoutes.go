package propage

import (
	"backend/handlers/proPage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/pro", propage.GetProPage)
}
