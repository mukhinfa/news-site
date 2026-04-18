package pages

import (
	"html/template"

	"github.com/gofiber/fiber/v2"
)

type homeHandler struct {
	router fiber.Router
	tpl    *template.Template
}

func NewHandler(r fiber.Router) {
	h := &homeHandler{
		router: r,
		tpl: template.Must(
			template.ParseFiles("html/categories.html"),
		),
	}
	h.router.Get("/", h.home)
}

func (h *homeHandler) home(c *fiber.Ctx) error {
	c.Type("html", "utf-8")

	return h.tpl.Execute(c.Response().BodyWriter(), fiber.Map{
		"Categories": categories,
	})
}
