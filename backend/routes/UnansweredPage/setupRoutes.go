package unansweredpage

import (
 "backend/handlers/unansweredPage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/unanswered", unansweredpage. GetUnansweredPage)
}
