package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sanank-dev/blogging_api/handler"
	"github.com/sanank-dev/blogging_api/repository"
)

func main() {

	dburl := "postgres://postgres:pass@localhost:5432/blogging_api"

	dbpool, err := pgxpool.New(context.Background(), dburl)

	if err != nil {
		log.Fatal("Unable to connect ", err)
	}

	defer dbpool.Close()

	repo := repository.NewPostRepo(dbpool)
	handler := handler.NewPostHandler(repo)

	r := gin.Default()

	r.POST("/posts", handler.CreatePost)
	r.GET("/posts",handler.GetALL)
	r.GET("/posts/:id",handler.GetById)
	r.DELETE("/posts/:id",handler.Delete)
	r.PUT("/posts/:id",handler.UpdatePost)

	r.Run(":8081")
}
