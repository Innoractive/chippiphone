package handler

import (
	"github.com/Innoractive/chippiphone/google/places"
	"github.com/gofiber/fiber/v2"
)

// Configure business types, selected types are passed in cookie.
func TypeHandler(c *fiber.Ctx) error {
	return c.Render("type", fiber.Map{
		"Types": places.Types,
	}, "_layout")
}
