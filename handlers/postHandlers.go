package handlers

import (
	services "fiber-hm3/Services" //у меня на этом моменте почему то vscode перестал видеть services и вот он сам предложил так записать и все заработала не знаю почему
	"fiber-hm3/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetPosts(c *fiber.Ctx) error {
	posts, err := services.GetPosts()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "error fetching posts"})
	}
	return c.JSON(posts)
}

func GetPostID(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	post, err := services.GetPostID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "post not found"})
	}
	return c.JSON(post)
}

func GetPostsByUser(c *fiber.Ctx) error {
	userID, _ := strconv.Atoi(c.Params("userID"))
	posts, err := services.GetPostsByUser(userID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no posts found for this user"})
	}
	return c.JSON(posts)
}

func CreatePost(c *fiber.Ctx) error {
	var post models.Posts
	if err := c.BodyParser(&post); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid json"})
	}
	created, err := services.CreatePost(post)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(created)
}

func UpdatePost(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var data map[string]interface{}
	c.BodyParser(&data)

	post, err := services.UpdatePost(id, data)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "update failed"})
	}
	return c.JSON(post)
}

func DeletePost(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	if err := services.DeletePost(id); err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(204)
}
