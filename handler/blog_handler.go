package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/sanank-dev/blogging_api/model"
	"github.com/sanank-dev/blogging_api/repository"
)

type PostHandler struct {
	Repo *repository.PostRepo
}

func NewPostHandler(r *repository.PostRepo) PostHandler {
	return PostHandler{Repo: r}
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	var newpost *model.Post

	if err := c.ShouldBindJSON(&newpost); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.Repo.Create(c, newpost)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Post Created",
	})
}

func (h *PostHandler) GetALL(c *gin.Context) {
	posts, err := h.Repo.GetAll(c)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if posts == nil {
		posts = []model.Post{}
	}

	// Return 200 OK with the full list of posts
	c.JSON(http.StatusOK, posts)
}

func (h *PostHandler) GetById(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	post, err := h.Repo.GetById(c.Request.Context(), id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}

	c.JSON(http.StatusOK, post)
}


func (h *PostHandler) Delete(c *gin.Context)  {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	err = h.Repo.Delete(c,id)

	if err != nil {

		if strings.Contains(err.Error(),"not found"){
			c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
        return
		}
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}

	c.JSON(http.StatusOK,gin.H{"message":"Post Deleted Sucessfully"})
}

func (h *PostHandler) UpdatePost(c *gin.Context)  {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var updatepost *model.Post

	if err := c.ShouldBindJSON(&updatepost); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatepost.ID = id

	err = h.Repo.UpdatePost(c,updatepost)
	if err != nil {
		if strings.Contains(err.Error(),"not found"){
				c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
        return
		}
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}
	c.JSON(http.StatusOK,updatepost)

}