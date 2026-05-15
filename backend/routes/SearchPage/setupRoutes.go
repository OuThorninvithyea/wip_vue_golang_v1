package searchpage

import (
	"backend/handlers/searchPage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/search", searchpage.GetSearchPage)
}
