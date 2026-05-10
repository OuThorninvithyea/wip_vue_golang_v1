package popularpage

import (
	"backend/handlers/popularPage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/popular", popularpage.GetPopularPage)
}
