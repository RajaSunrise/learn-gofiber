package fiberv2

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type GormProduct struct {
	ID        uint           `gorm:"primaryKey"`
	Name      string
	Price     uint
	CreatedAt time.Time
	UpdatedAt time.Time
}

func RunGormDatabase() {
	app := fiber.New()

	// Initialize Database (SQLite in memory for example purposes)
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Migrate the schema
	db.AutoMigrate(&GormProduct{})

	// Example routes
	app.Post("/products", func(c *fiber.Ctx) error {
		p := new(GormProduct)
		if err := c.BodyParser(p); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}
		db.Create(p)
		return c.Status(fiber.StatusCreated).JSON(p)
	})

	app.Get("/products", func(c *fiber.Ctx) error {
		var products []GormProduct
		db.Find(&products)
		return c.JSON(products)
	})

	app.Get("/products/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var product GormProduct
		if err := db.First(&product, id).Error; err != nil {
			return c.Status(fiber.StatusNotFound).SendString("GormProduct not found")
		}
		return c.JSON(product)
	})

	app.Put("/products/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var product GormProduct
		if err := db.First(&product, id).Error; err != nil {
			return c.Status(fiber.StatusNotFound).SendString("GormProduct not found")
		}

		updatedGormProduct := new(GormProduct)
		if err := c.BodyParser(updatedGormProduct); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}

		db.Model(&product).Updates(updatedGormProduct)
		return c.JSON(product)
	})

	app.Delete("/products/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		if err := db.Delete(&GormProduct{}, id).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		return c.SendStatus(fiber.StatusNoContent)
	})

	log.Println("Starting GORM Server on port 3000...")
	log.Fatal(app.Listen(":3000"))
}
