package morepage

import (
	"backend/handlers/morePage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/more", morepage.GetMorePage)
}
