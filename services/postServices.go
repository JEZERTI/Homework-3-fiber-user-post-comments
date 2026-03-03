package services

import (
	"database/sql"
	"errors"
	"fiber-hm3/database"
	"fiber-hm3/models"
	"fmt"
	"strings"
)

func GetPosts() ([]models.Posts, error) {
	rows, err := database.DB.Query("SELECT id, user_id, content, created_at FROM posts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Posts
	for rows.Next() {
		var p models.Posts
		if err := rows.Scan(&p.ID, &p.User_id, &p.Content, &p.CreatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func GetPostID(id int) (models.Posts, error) {
	var p models.Posts
	err := database.DB.QueryRow(
		"SELECT id, user_id, content, created_at FROM posts WHERE id = $1",
		id,
	).Scan(&p.ID, &p.User_id, &p.Content, &p.CreatedAt)

	if err == sql.ErrNoRows {
		return models.Posts{}, errors.New("post not found")
	}
	return p, err
}

func GetPostsByUser(userID int) ([]models.Posts, error) {
	rows, err := database.DB.Query(
		"SELECT id, user_id, content, created_at FROM posts WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Posts
	for rows.Next() {
		var p models.Posts
		rows.Scan(&p.ID, &p.User_id, &p.Content, &p.CreatedAt)
		posts = append(posts, p)
	}
	return posts, nil
}

func CreatePost(post models.Posts) (models.Posts, error) {
	err := database.DB.QueryRow(
		"INSERT INTO posts (user_id, content, created_at) VALUES ($1, $2, NOW()) RETURNING id, created_at",
		post.User_id, post.Content,
	).Scan(&post.ID, &post.CreatedAt)

	return post, err
}

func DeletePost(id int) error {
	res, err := database.DB.Exec("DELETE FROM posts WHERE id = $1", id)
	if err != nil {
		return err
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return errors.New("post not found")
	}
	return nil
}

func UpdatePost(id int, data map[string]interface{}) (models.Posts, error) {
	if len(data) == 0 {
		return models.Posts{}, errors.New("no data to update")
	}

	var columns []string
	var values []interface{}
	i := 1

	for key, value := range data {
		columns = append(columns, fmt.Sprintf("%s = $%d", key, i))
		values = append(values, value)
		i++
	}

	values = append(values, id)
	query := fmt.Sprintf("UPDATE posts SET %s WHERE id = $%d RETURNING id, user_id, content, created_at",
		strings.Join(columns, ", "), i)

	var updated models.Posts
	err := database.DB.QueryRow(query, values...).Scan(&updated.ID, &updated.User_id, &updated.Content, &updated.CreatedAt)
	return updated, err
}
