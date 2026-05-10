package sidebar


import (
	"github.com/gofiber/fiber/v3"
	"backend/store"
)

func GetStreakRigthSidebar(c fiber.Ctx) error {
	return c.JSON(store.StreakSidebarData);
}