package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"sample_go_crud/handlers"
	"sample_go_crud/middlewares"
	"sample_go_crud/repositories"
	"sample_go_crud/services"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
)

func main() {

	if err := godotenv.Load(); err != nil {

		fmt.Println(".env not found")
		return

	}

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {

		log.Println("Please provide db url")
		return

	}

	runMigrations(dbUrl)

	db, err := sqlx.Connect("postgres", dbUrl)

	if err != nil {

		log.Fatalf("Failed to connect to db %v", err)
		return
	}

	db.SetMaxOpenConns(2 * runtime.NumCPU())
	db.SetMaxIdleConns(runtime.NumCPU())
	db.SetConnMaxLifetime(time.Minute * 5)

	defer db.Close()

	userRepo := repositories.NewPostgresUserRepo(db)
	itemRepo := repositories.NewPostgresItemRepo(db)

	userSvc := services.NewUserService(userRepo)
	itemSvc := services.NewItemService(itemRepo)

	userHandler := handlers.NewAuthHandler(userSvc)
	itemHandler := handlers.NewServiceHandler(itemSvc)

	// router := gin.Default()

	router := fiber.New()

	api := router.Group("/api/v1/go")

	api.Get("", func(c *fiber.Ctx) error {

		return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Health route working fine"})

	})
	api.Post("/user/signup", userHandler.Signup)
	api.Post("/user/login", userHandler.Login)

	protectedRoutesGroup := router.Group("/api/v1/go")

	protectedRoutesGroup.Use(middlewares.AuthMiddleware())

	protectedRoutesGroup.Get("/items", itemHandler.ListOwnerItems)
	protectedRoutesGroup.Get("/item/:id", itemHandler.GetItemById)
	protectedRoutesGroup.Post("/item", itemHandler.CreateItem)
	protectedRoutesGroup.Put("/item", itemHandler.UpdateItem)
	protectedRoutesGroup.Delete("/item", itemHandler.DeleteItem)

	go func() {
		addr := ":" + getPort()
		log.Printf("Server starting on %s\n", addr)

		if err := router.Listen(addr); err != nil {
			log.Fatalf("Server startup error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	<-quit
	log.Println("Shutting down server...")

	// Create context with timeout (same as your Gin code)
	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := router.Shutdown(); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")

}

func getPort() string {

	port := os.Getenv("PORT")

	if port == "" {

		port = "8000"

	}

	return port
}

func runMigrations(dbUrl string) {

	m, err := migrate.New("file://db/migrations", dbUrl)

	if err != nil {

		log.Fatalf("Error occurred while running migrations %v", err)
		return

	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {

		log.Fatalf("Migration failed: %v", err)

	}

	log.Println("Migrations Applied Succesfully")

}
