package main

import (
	"os"

	"github.com/Innoractive/chippiphone/handler"

	"github.com/gofiber/fiber/v2/log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Load configratinos
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Templating engine
	engine := html.New("./view", ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	// Static files
	dir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Unable to determine working directory: %v", err)
	}
	app.Static("/", dir+"/public")

	// Landing page
	app.Get("/", handler.MainHandler)

	// Execute search
	app.Get("/search", handler.SearchHandler)

	// Download search result
	app.Get("/download/:area<minLen(8)>", handler.DownloadHandler)

	// Configure place types
	app.Get("/type", handler.TypeHandler)

	app.Listen(os.Getenv("SERVER_HOST") + ":" + os.Getenv("SERVER_PORT"))
}
