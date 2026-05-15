package shared

import (

	"backend/handlers/shared/sidebar"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/getAdRightSidebar", sidebar.GetPostRightSidebar)
	app.Get("/getProjectRightSidebar", sidebar.GetProjectRightSidebar)
	app.Get("/getStreakRightSidebar", sidebar.GetStreakRigthSidebar)
	app.Get("/getHelpfulMemberRightSidebar", sidebar.GetHelpfulMemberRightSidebar)
	app.Get("/getSearchOperatorRightSidebar", sidebar.GetSearchOperatorRightSidebar)
}