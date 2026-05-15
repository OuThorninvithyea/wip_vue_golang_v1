package posttwopage

import (
	"backend/handlers/posttwoPage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/posttwo", posttwopage.GetPosttwoPage)
}
