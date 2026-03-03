package routes

import (
	"fiber-hm3/handlers"

	"github.com/gofiber/fiber/v2"
)

func UserRoutes(app *fiber.App) {

	app.Get("/users", handlers.GetUsersPaginated)
	app.Get("/users/search", handlers.GetUsersByName)
	app.Get("/users/:id", handlers.GetUserID)
	app.Post("/users", handlers.CreateUser)
	app.Patch("/users/:id", handlers.UpdateUser)
	app.Delete("/users/:id", handlers.DeleteUser)
}

func PostRoutes(app *fiber.App) {
	posts := app.Group("/posts")

	posts.Get("/", handlers.GetPosts)
	posts.Get("/:id", handlers.GetPostID)
	posts.Get("/user/:userID", handlers.GetPostsByUser)
	posts.Post("/", handlers.CreatePost)
	posts.Patch("/:id", handlers.UpdatePost)
	posts.Delete("/:id", handlers.DeletePost)
}

func CommentRoutes(app *fiber.App) {
	comms := app.Group("/comments")

	comms.Get("/", handlers.GetComments)
	comms.Get("/post/:postID", handlers.GetCommentsByPost)
	comms.Post("/", handlers.CreateComment)
	comms.Patch("/:id", handlers.UpdateComment)
	comms.Delete("/:id", handlers.DeleteComment)
}
