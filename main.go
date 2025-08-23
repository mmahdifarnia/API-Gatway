package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	adaptor "github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/config"
	graphServer "gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/server"
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/middleware"
)

func init() {
	config.InitializeEnviroment()
}

func main() {

	// Create Fiber app
	fiberApp := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		},
	})

	// Middleware
	fiberApp.Use(recover.New())
	fiberApp.Use(logger.New())
	fiberApp.Use(helmet.New(helmet.Config{
		CrossOriginEmbedderPolicy: "false",
		ContentSecurityPolicy: func() string {
			if config.APP_CONFIG.APP_ENV == "development" {
				return "img-src 'self' data: apollo-server-landing-page.cdn.apollographql.com; script-src 'self' https: 'unsafe-inline'; manifest-src 'self' apollo-server-landing-page.cdn.apollographql.com; frame-src 'self' sandbox.embed.apollographql.com;"
			}
			return ""
		}(),
	}))
	fiberApp.Use(cors.New(cors.Config{
		AllowOrigins: func() string {
			if config.APP_CONFIG.APP_ENV == "development" {
				return "http://localhost"
			}
			return "https://mirrorandthemap.com"
		}(),
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
	}))

	fiberApp.Use(middleware.AuthMiddleware())

	srv, sndBox := graphServer.Serve()
	// GraphQL endpoint with Fiber context injection
	fiberApp.All(config.APP_CONFIG.GQL_SERVER_ROUTE, func(c *fiber.Ctx) error {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), "fiber", c)
			// Add user from Fiber locals if available
			if user := c.Locals("user"); user != nil {
				ctx = context.WithValue(ctx, "user", user)
			}
			r = r.WithContext(ctx)
			srv.ServeHTTP(w, r)
		})

		return adaptor.HTTPHandler(handler)(c)
	})

	// Playground endpoint
	fiberApp.All(config.APP_CONFIG.GQL_PLAYGROUND_ROUTE, adaptor.HTTPHandler(sndBox))

	// Upload Route
	fiberApp.Post("/upload", func(c *fiber.Ctx) error {
		file, err := c.FormFile("file")
		if err != nil {
			return err
		}
		// Save file to root directory:
		return c.SaveFile(file, fmt.Sprintf("./tmp/%s", file.Filename))
	})

	log.Fatal(fiberApp.Listen(fmt.Sprintf(":%s", config.APP_CONFIG.APP_PORT)))

}
