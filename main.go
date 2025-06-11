package main

import (
	"log"

	adaptor "github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	graphServer "github.com/visakm/api-gateway/graph/server"
)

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
		ContentSecurityPolicy:     "img-src 'self' data: apollo-server-landing-page.cdn.apollographql.com; script-src 'self' https: 'unsafe-inline'; manifest-src 'self' apollo-server-landing-page.cdn.apollographql.com; frame-src 'self' sandbox.embed.apollographql.com;",
	}))
	fiberApp.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	srv, sndBox := graphServer.Serve()
	// GraphQL endpoint
	fiberApp.All("/graphql", adaptor.HTTPHandler(srv))
	// Playground endpoint
	fiberApp.All("/playground", adaptor.HTTPHandler(sndBox))

	log.Fatal(fiberApp.Listen(":3000"))

}
