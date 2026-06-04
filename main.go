package main

import (
	"context"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/sanank-dev/blogging_api/handler"
	"github.com/sanank-dev/blogging_api/repository"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// 2. Safely grab the hidden string using the key we defined
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	dbpool, err := pgxpool.New(context.Background(), dbURL)

	if err != nil {
		log.Fatal("Unable to connect ", err)
	}

	defer dbpool.Close()

	repo := repository.NewPostRepo(dbpool)
	handler := handler.NewPostHandler(repo)

	r := gin.Default()

	r.POST("/posts", handler.CreatePost)
	r.GET("/posts", handler.GetALL)
	r.GET("/posts/:id", handler.GetById)
	r.DELETE("/posts/:id", handler.Delete)
	r.PUT("/posts/:id", handler.UpdatePost)

	log.Fatal(r.Run(":8081"))
}
