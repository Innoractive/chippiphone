package handler

import (
	"github.com/Innoractive/chippiphone/google/places"
	"github.com/gofiber/fiber/v2"
)

type TypeHandler struct{}

// Configure place types
func (h *TypeHandler) Index(c *fiber.Ctx) error {
	// TODO
	return c.Render("type", fiber.Map{
		"Types": places.Types,
	}, "_layout")
}
