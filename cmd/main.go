package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/muhammadidrusalawi/soundtify/internal/middleware"
	"github.com/muhammadidrusalawi/soundtify/internal/route"
	"github.com/muhammadidrusalawi/soundtify/internal/service"
	"github.com/muhammadidrusalawi/soundtify/provider/cache"
	"github.com/muhammadidrusalawi/soundtify/provider/database"
	"github.com/muhammadidrusalawi/soundtify/provider/stream"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	database.ConnectDB()
	cache.ConnectRedis()
	yp, err := stream.NewYouTubeProvider()
	if err != nil {
		log.Fatal(err)
	}
	service.SetYouTubeProvider(yp)

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorMiddleware(),
	})

	app.Use(logger.New(logger.Config{
		Next: func(c *fiber.Ctx) bool {
			return c.Method() == fiber.MethodOptions
		},
	}))

	app.Use(cors.New())

	route.ApiRoute(app)

	log.Fatal(app.Listen(":3000"))
}
