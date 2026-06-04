package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sanank-dev/blogging_api/model"
)

type PostRepo struct {
	DB *pgxpool.Pool
}

func NewPostRepo(db *pgxpool.Pool) *PostRepo {
	return &PostRepo{DB: db}
}

func (r *PostRepo) Create(c context.Context, post *model.Post) error {
	query := `
		INSERT INTO posts (title, content, category, tags) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id, created_at, updated_at`

	err := r.DB.QueryRow(
		context.Background(),
		query,
		post.Title,
		post.Content,
		post.Category,
		post.Tags,
	).Scan(&post.ID, &post.CreatedAt, &post.UpdatedAt)
	return err
}

func (r *PostRepo) GetAll(c context.Context) ([]model.Post, error) {

	query := `SELECT id, title, content, category, tags, created_at, updated_at FROM posts`

	// 2. Execute the query using .Query() instead of .QueryRow()
	rows, err := r.DB.Query(c, query)

	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}

	var post []model.Post

	for rows.Next() {
		var p model.Post

		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Content,
			&p.Category,
			&p.Tags,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		post = append(post, p)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteration: %w", err)
	}

	return post, nil
}

func (r *PostRepo) GetById(c context.Context, id int) (*model.Post, error) {
	query := `SELECT id, title, content, category, tags, created_at, updated_at FROM posts WHERE id =$1`

	var p model.Post

	err := r.DB.QueryRow(c, query, id).Scan(
		&p.ID, &p.Title, &p.Content, &p.Category, &p.Tags, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepo) Delete(c context.Context, id int) error {
	query := `DELETE FROM posts WHERE id = $1`

	commandTag, err := r.DB.Exec(c, query, id)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("post with id %d not found", id)
	}
	return nil
}

func (r *PostRepo) UpdatePost(c context.Context, post *model.Post) error {
	query := `UPDATE posts SET title = $1, content = $2, category = $3, tags = $4, updated_at = now() 
               WHERE id = $5`

	commandTag, err := r.DB.Exec(c, query, post.Title, post.Content, post.Category, post.Tags, post.ID)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("post with id %d not found")
	}

	return nil

}
