package services

import (
	"errors"
	"fiber-hm3/database"
	"fiber-hm3/models"
	"fmt"
	"strings"
)

func GetComments() ([]models.Comments, error) {
	rows, err := database.DB.Query("SELECT id, user_id, post_id, content, created_at FROM comments")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comms []models.Comments
	for rows.Next() {
		var c models.Comments
		if err := rows.Scan(&c.ID, &c.User_id, &c.Post_id, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		comms = append(comms, c)
	}
	return comms, nil
}

func GetCommentsByPost(postID int) ([]models.Comments, error) {
	rows, err := database.DB.Query(
		"SELECT id, user_id, post_id, content, created_at FROM comments WHERE post_id = $1",
		postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comms []models.Comments
	for rows.Next() {
		var c models.Comments
		rows.Scan(&c.ID, &c.User_id, &c.Post_id, &c.Content, &c.CreatedAt)
		comms = append(comms, c)
	}
	return comms, nil
}

func CreateComment(comm models.Comments) (models.Comments, error) {
	err := database.DB.QueryRow(
		"INSERT INTO comments (user_id, post_id, content, created_at) VALUES ($1, $2, $3, NOW()) RETURNING id, created_at",
		comm.User_id, comm.Post_id, comm.Content,
	).Scan(&comm.ID, &comm.CreatedAt)

	return comm, err
}

func DeleteComment(id int) error {
	res, err := database.DB.Exec("DELETE FROM comments WHERE id = $1", id)
	if err != nil {
		return err
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return errors.New("comment not found")
	}
	return nil
}

func UpdateComment(id int, data map[string]interface{}) (models.Comments, error) {
	if len(data) == 0 {
		return models.Comments{}, errors.New("no data to update")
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
	query := fmt.Sprintf("UPDATE comments SET %s WHERE id = $%d RETURNING id, user_id, post_id, content, created_at",
		strings.Join(columns, ", "), i)

	var updated models.Comments
	err := database.DB.QueryRow(query, values...).Scan(&updated.ID, &updated.User_id, &updated.Post_id, &updated.Content, &updated.CreatedAt)
	return updated, err
}
