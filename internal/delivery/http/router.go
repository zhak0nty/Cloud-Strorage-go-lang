package http

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/zhak0nty/gocloud/internal/delivery/http/handler"
	"github.com/zhak0nty/gocloud/internal/delivery/http/middleware"
	"github.com/zhak0nty/gocloud/internal/infrastructure/redis"
	"github.com/zhak0nty/gocloud/pkg/apierr"
	pkgjwt "github.com/zhak0nty/gocloud/pkg/jwt"
)

type Deps struct {
	Auth   *handler.AuthHandler
	File   *handler.FileHandler
	Folder *handler.FolderHandler
	Admin  *handler.AdminHandler

	JWTMgr     *pkgjwt.Manager
	TokenStore *redis.TokenStore
}

func NewApp(deps Deps) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit:    500 * 1024 * 1024, // 500 MB
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			var fe *fiber.Error
			if errors.As(err, &fe) {
				return c.Status(fe.Code).JSON(fiber.Map{"message": fe.Message})
			}
			return apierr.Respond(c, err)
		},
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		AllowCredentials: false,
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")
	api.Use(middleware.RateLimit(deps.TokenStore, 200, time.Minute))

	auth := api.Group("/auth")
	auth.Post("/register", deps.Auth.Register)
	auth.Post("/login", deps.Auth.Login)
	auth.Post("/refresh", deps.Auth.Refresh)

	protected := api.Group("", middleware.JWTAuth(deps.JWTMgr, deps.TokenStore))
	protected.Post("/auth/logout", deps.Auth.Logout)
	protected.Get("/me", deps.Auth.Me)

	protected.Get("/folders/root", deps.Folder.ListContents)
	protected.Get("/folders/:id", deps.Folder.ListContents)
	protected.Post("/folders", deps.Folder.Create)
	protected.Patch("/folders/:id", deps.Folder.Update)
	protected.Delete("/folders/:id", deps.Folder.Delete)

	protected.Post("/files/upload", deps.File.Upload)
	protected.Get("/files/search", deps.File.Search)
	protected.Get("/files/:id/download", deps.File.Download)
	protected.Get("/files/:id/info", deps.File.Info)
	protected.Patch("/files/:id", deps.File.Update)
	protected.Delete("/files/:id", deps.File.Delete)

	admin := protected.Group("/admin", middleware.AdminOnly())
	admin.Get("/audit", deps.Admin.ListAudit)

	// Serve React SPA — must be last
	app.Static("/", "./frontend/dist")
	app.Use(func(c *fiber.Ctx) error {
		return c.SendFile("./frontend/dist/index.html")
	})

	return app
}
