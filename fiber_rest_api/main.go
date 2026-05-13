package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/sahilsagar11/fiber-rest-api/models"
	"github.com/sahilsagar11/fiber-rest-api/storage"
	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

func (r *Repository) setupRoutes(app *fiber.App) {
	api := app.Group("/api")
	api.Post("/create", r.createBook)
	api.Put("/:id", r.updateBook)
	api.Get("/", r.listBook)
	api.Delete("/:id", r.deleteBook)

}

func (r *Repository) createBook(context *fiber.Ctx) error {
	req := Book{}

	err := context.BodyParser(&req)

	if err != nil {
		context.Status(http.StatusUnprocessableEntity).JSON(
			&fiber.Map{"message": "Request Failed"},
		)
		return err
	}

	book := &models.Book{
		Author:    &req.Author,
		Title:     &req.Title,
		Publisher: &req.Publisher,
	}

	err = r.DB.Create(&book).Error

	if err != nil {
		context.Status(http.StatusBadRequest).JSON(
			&fiber.Map{"message": "Bad Request"},
		)
		return err
	}

	context.Status(http.StatusOK).JSON(
		&fiber.Map{"message": "OK"},
	)
	return nil

}

func (r *Repository) updateBook(context *fiber.Ctx) error {
	req := Book{}
	id := context.Params("id")

	err := context.BodyParser(&req)
	if err != nil {
		context.Status(http.StatusUnprocessableEntity).JSON(
			&fiber.Map{"message": "Request Failed"},
		)
		return err
	}

	book := models.Book{
		Author:    &req.Author,
		Title:     &req.Title,
		Publisher: &req.Publisher,
	}

	err = r.DB.Model(&models.Book{}).Where("id = ?", id).Updates(&book).Error
	if err != nil {
		context.Status(http.StatusBadRequest).JSON(
			&fiber.Map{"message": "Bad Request"},
		)
		return err
	}

	context.Status(http.StatusOK).JSON(
		&fiber.Map{"message": "Success"},
	)
	return nil
}

func (r *Repository) listBook(context *fiber.Ctx) error {
	bookModels := &[]models.Book{}

	err := r.DB.Find(bookModels).Error

	if err != nil {
		context.Status(http.StatusBadRequest).JSON(
			&fiber.Map{"message": "Not Found"},
		)
		return err
	}

	context.Status(http.StatusOK).JSON(
		&fiber.Map{
			"message": "Success",
			"data":    bookModels,
		},
	)

	return nil

}

func (r *Repository) deleteBook(context *fiber.Ctx) error {
	bookModel := models.Book{}
	id := context.Params("id")

	if id == "" {
		context.Status(http.StatusBadRequest).JSON(
			&fiber.Map{
				"message": "Bad Request",
			},
		)
		return nil
	}

	r.DB.Delete(bookModel, id)

	context.Status(http.StatusOK).JSON(
		&fiber.Map{
			"message": "Success",
		},
	)
	return nil

}

type Book struct {
	Author    string `json:"author"`
	Title     string `json:"title"`
	Publisher string `json:"publisher"`
}

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal(err)
	}

	config := &storage.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		DBName:   os.Getenv("DB_NAME"),
	}
	db, err := storage.NewConnection(config)

	if err != nil {
		log.Fatal("could not connect to db !!")
	}

	err = models.MigrateBooks(db)
	if err != nil {
		log.Fatal("could not migrate db!!")
	}

	r := Repository{
		DB: db,
	}

	app := fiber.New()
	r.setupRoutes(app)

	app.Listen(":8080")

}
