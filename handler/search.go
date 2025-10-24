package handler

import (
	"fmt"
	"net/url"

	"github.com/Innoractive/chippiphone/entity"
	"github.com/Innoractive/chippiphone/handler/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

// Perform Search and output partial HTML (display result in table form).
// This output is used by HTMX to embed in parent page.
func SearchHandler(c *fiber.Ctx) error {
	businesses, err := service.SearchBusinesses(c)
	if err != nil {
		log.Errorf("Unable to perform search: %v", err)
		return c.Render("result", fiber.Map{
			"Businesses": []entity.Business{},
		})
	}

	return c.Render("result", fiber.Map{
		"Businesses":  businesses,
		"downloadURL": fmt.Sprintf("/download/%s", url.PathEscape(c.Query("area"))),
	})
}
