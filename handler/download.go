package handler

import (
	"bytes"
	"encoding/csv"
	"fmt"

	"github.com/Innoractive/chippiphone/handler/service"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

// Download search result
func DownloadHandler(c *fiber.Ctx) error {
	businesses, err := service.SearchBusinesses(c)
	if err != nil {
		errorMessage := fmt.Sprintf("Unable to perform search: %v", err)
		log.Errorf(errorMessage)
		c.SendString(errorMessage)
		return c.SendStatus(500)
	}

	// Generate CSV file in buffer memory
	buffer := bytes.Buffer{}
	csv := csv.NewWriter(&buffer)
	for _, business := range businesses {
		csv.Write([]string{business.Name, business.Phone, business.Address})
	}
	csv.Flush()

	// HTTP file download
	c.Response().Header.Set("Content-Type", "text/csv")
	c.Response().Header.Set("Content-Disposition", "attachment; filename=\"businesses.csv\"")
	return c.Send(buffer.Bytes())
}
