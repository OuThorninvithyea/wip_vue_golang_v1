package sidebar

import (
	"backend/store"
	"github.com/gofiber/fiber/v3"
)

func GetHelpfulMemberRightSidebar(c fiber.Ctx) error {
	return c.JSON(store.HelpfulMemberSidebarData)
}
