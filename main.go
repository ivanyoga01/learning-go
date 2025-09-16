package main

import (
	"learning/backend-api/controllers"
	"learning/backend-api/models"

	"github.com/gin-gonic/gin"
)

func main() {
	//inisialiasai Gin
	router := gin.Default()

	//panggil koneksi database
	models.ConnectDatabase()

	//membuat route dengan method GET
	router.GET("/", func(c *gin.Context) {

		//return response JSON
		c.JSON(200, gin.H{
			"message": "Hello World!",
		})
	})

	//membuat route get all posts
	router.GET("/api/posts", controllers.FindPosts)

	router.GET("/api/posts/:id", controllers.FindPostById)

	router.POST("/api/posts", controllers.StorePost)

	router.PUT("/api/posts/:id", controllers.UpdatePost)

	router.DELETE("/api/posts/:id", controllers.DeletePost)

	router.GET("/api/tasks", controllers.FindTasks)

	router.GET("/api/tasks/:id", controllers.FindPostById)

	router.POST("/api/tasks", controllers.StoreTask)

	router.PUT("/api/tasks/:id", controllers.UpdatePost)

	router.DELETE("/api/tasks/:id", controllers.DeletePost)

	//mulai server dengan port 3000
	router.Run(":3000")
}