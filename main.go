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

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/gin-gonic/gin"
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

	router := gin.Default()

	api := router.Group("/api/v1/go")

	api.GET("", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{"message": "Health route working fine"})

	})
	api.POST("/user/signup", userHandler.Signup)
	api.POST("/user/login", userHandler.Login)

	protectedRoutesGroup := router.Group("/api/v1/go")

	protectedRoutesGroup.Use(middlewares.AuthMiddleware())

	protectedRoutesGroup.GET("/items", itemHandler.ListOwnerItems)
	protectedRoutesGroup.GET("/item/:id", itemHandler.GetItemById)
	protectedRoutesGroup.POST("/item", itemHandler.CreateItem)
	protectedRoutesGroup.PUT("/item", itemHandler.UpdateItem)
	protectedRoutesGroup.DELETE("/item", itemHandler.DeleteItem)

	srv := &http.Server{

		Addr:    ":" + getPort(),
		Handler: router,
	}

	go func() {

		log.Printf("Server starting on %s\n", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {

			log.Fatalf("Server listening error %v", err)

		}

	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Println("shutting server down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {

		log.Fatalf("server forced to shutdown %v", err)

	}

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
