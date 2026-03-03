package services

import (
	"database/sql"
	"errors"
	"fiber-hm3/database"
	"fiber-hm3/models"
	"fmt"
	"strings"
)

func GetUserID(id uint) (models.User, error) {
	var user models.User
	err := database.DB.QueryRow(
		"SELECT id, name, email, created_at FROM users WHERE id = $1",
		id,
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return models.User{}, errors.New("user not found")
	}
	return user, err
}

func GetUsersByName(name string) ([]models.User, error) {
	rows, err := database.DB.Query(
		"SELECT id, name, email, created_at FROM users WHERE name ILIKE $1",
		"%"+name+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func GetUsersPaginated(limit, offset int) ([]models.User, int, error) {
	var total int
	database.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&total)

	rows, err := database.DB.Query(
		"SELECT id, name, email, created_at FROM users ORDER BY id LIMIT $1 OFFSET $2",
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
		users = append(users, u)
	}
	return users, total, nil
}

func CreateUser(user models.User) (models.User, error) {
	err := database.DB.QueryRow(
		"INSERT INTO users (name, email, password, created_at) VALUES ($1, $2, $3, NOW()) RETURNING id, created_at",
		user.Name, user.Email, user.Password,
	).Scan(&user.ID, &user.CreatedAt)

	return user, err
}

func DeleteUser(id uint) error {
	res, err := database.DB.Exec("DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return errors.New("user not found")
	}
	return nil
}

func UpdateUser(id uint, data map[string]interface{}) (models.User, error) {
	if len(data) == 0 {
		return models.User{}, errors.New("no data to update")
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
	query := fmt.Sprintf("UPDATE users SET %s WHERE id = $%d RETURNING id, name, email, created_at",
		strings.Join(columns, ", "), i)

	var updated models.User
	err := database.DB.QueryRow(query, values...).Scan(&updated.ID, &updated.Name, &updated.Email, &updated.CreatedAt)
	return updated, err
}
