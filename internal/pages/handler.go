package pages

import (
	"github.com/gofiber/fiber/v2"
)

type homeHandler struct {
	router fiber.Router
}

func NewHandler(r fiber.Router) {
	h := &homeHandler{
		router: r,
	}
	h.router.Get("/", h.home)
}

func (h *homeHandler) home(c *fiber.Ctx) error {
	return c.SendString("Home")
}
