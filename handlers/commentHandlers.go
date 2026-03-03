package handlers

import (
	services "fiber-hm3/Services" //у меня на этом моменте почему то vscode перестал видеть services и вот он сам предложил так записать и все заработала не знаю почему
	"fiber-hm3/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetComments(c *fiber.Ctx) error {
	comms, err := services.GetComments()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(comms)
}

func GetCommentsByPost(c *fiber.Ctx) error {
	postID, _ := strconv.Atoi(c.Params("postID"))
	comms, err := services.GetCommentsByPost(postID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no comments for this post"})
	}
	return c.JSON(comms)
}

func CreateComment(c *fiber.Ctx) error {
	var comm models.Comments
	if err := c.BodyParser(&comm); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid json"})
	}
	created, err := services.CreateComment(comm)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "could not create comment"})
	}
	return c.Status(201).JSON(created)
}

func DeleteComment(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	if err := services.DeleteComment(id); err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(204)
}

func UpdateComment(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var data map[string]interface{}
	c.BodyParser(&data)

	updated, err := services.UpdateComment(id, data)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "update failed"})
	}
	return c.JSON(updated)
}
