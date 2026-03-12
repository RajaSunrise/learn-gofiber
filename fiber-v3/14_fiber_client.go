package fiberv3

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"
)

func RunFiberClient() {
	app := fiber.New()

	app.Get("/fetch-joke", func(c fiber.Ctx) error {
		// Use Fiber's built-in HTTP client
		cc := client.New()
		cc.SetTimeout(5 * time.Second)

		agent, err := cc.Get("https://official-joke-api.appspot.com/random_joke")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		if agent.StatusCode() != fiber.StatusOK {
			return c.Status(agent.StatusCode()).SendString("Failed to fetch joke")
		}

		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		return c.Send(agent.Body())
	})

	log.Println("Starting Fiber Client server on port 3000...")
	log.Fatal(app.Listen(":3000"))
}
