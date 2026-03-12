package fiberv2

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

func RunFiberClient() {
	app := fiber.New()

	app.Get("/fetch-joke", func(c *fiber.Ctx) error {
		// Use Fiber's built-in HTTP client (using fasthttp under the hood)
		agent := fiber.Get("https://official-joke-api.appspot.com/random_joke")

		agent.Timeout(5 * time.Second)

		statusCode, body, errs := agent.Bytes()
		if len(errs) > 0 {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"errs": errs,
			})
		}

		if statusCode != fiber.StatusOK {
			return c.Status(statusCode).SendString("Failed to fetch joke")
		}

		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		return c.Send(body)
	})

	log.Println("Starting Fiber Client server on port 3000...")
	log.Fatal(app.Listen(":3000"))
}
