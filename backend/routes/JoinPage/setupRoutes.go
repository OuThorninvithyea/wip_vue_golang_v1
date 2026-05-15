package joinpage

import (
	"backend/handlers/joinPage"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/join/left", joinpage.GetJoinLeft)
	app.Get("/join/right", joinpage.GetJoinRight)
}
