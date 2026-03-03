package handlers

import (
	services "fiber-hm3/Services" //у меня на этом моменте почему то vscode перестал видеть services и вот он сам предложил так записать и все заработала не знаю почему
	"fiber-hm3/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetUserID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}

	user, err := services.GetUserID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}
	return c.JSON(user)
}

func GetUsersByName(c *fiber.Ctx) error {
	name := c.Query("name")
	if name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "query name is required"})
	}

	users, err := services.GetUsersByName(name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(users)
}

func GetUsersPaginated(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	page, _ := strconv.Atoi(c.Query("page", "1"))

	if page < 1 {
		page = 1
	}

	offset := (page - 1) * limit

	users, total, err := services.GetUsersPaginated(limit, offset)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Ошибка БД"})
	}

	return c.JSON(fiber.Map{
		"data": users,
		"meta": fiber.Map{
			"total":     total,
			"page":      page,
			"last_page": (total + limit - 1) / limit,
		},
	})
}

func CreateUser(c *fiber.Ctx) error {
	var user models.User
	if err := c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "cannot parse JSON"})
	}

	created, err := services.CreateUser(user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "could not create user"})
	}
	return c.Status(201).JSON(created)
}

func UpdateUser(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var data map[string]interface{}
	c.BodyParser(&data)

	user, err := services.UpdateUser(uint(id), data)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "update failed"})
	}
	return c.JSON(user)
}

func DeleteUser(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	if err := services.DeleteUser(uint(id)); err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(204)
}
