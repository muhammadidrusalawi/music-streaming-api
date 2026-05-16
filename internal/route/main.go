package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/muhammadidrusalawi/soundtify/internal/handler"
	"github.com/muhammadidrusalawi/soundtify/internal/middleware"
)

func ApiRoute(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "API OK",
		})
	})

	auth := api.Group("/auth")
	auth.Post("/register", handler.RegisterHandler)
	auth.Post("/login", handler.LoginHandler)
	auth.Get("/profile", middleware.AuthMiddleware, handler.GetProfileHandler)
	auth.Post("/logout", middleware.AuthMiddleware, handler.LogoutHandler)

	api.Get("/playlists", middleware.AuthMiddleware, handler.GetAllPlaylistsHandler)
	api.Get("/playlists/:id", middleware.AuthMiddleware, handler.GetPlaylistByIDHandler)
	api.Post("/playlists", middleware.AuthMiddleware, handler.CreatePlaylistHandler)
	api.Put("/playlists/:id", middleware.AuthMiddleware, handler.UpdatePlaylistHandler)
	api.Delete("/playlists/:id", middleware.AuthMiddleware, handler.DeletePlaylistHandler)

	api.Post("/playlists/:id/songs", middleware.AuthMiddleware, handler.AddSongToPlaylistHandler)

	song := api.Group("/song")
	song.Get("/search", handler.SearchSongHandler)

	api.Get("/podcasts", handler.GetPodcastsHandler)
}
