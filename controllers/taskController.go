package controllers

import (
	"errors"
	"net/http"
	"time"

	"learning/backend-api/models"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// type validation task input
type ValidateTaskInput struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	DueDate string `json:"dueDate" binding:"required"`
}

// get all tasks
func FindTasks(c *gin.Context) {
	var tasks []models.Task
	models.DB.Find(&tasks)

	c.JSON(200, gin.H{
		"success": true,
		"message": "Lists Data Tasks",
		"data":    tasks,
	})
}

// store a task
func StoreTask(c *gin.Context) {
	var input ValidateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			out := make([]ErrorMsg, len(ve))
			for i, fe := range ve {
				out[i] = ErrorMsg{fe.Field(), GetErrorMsg(fe)}
			}
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"errors": out})
		}
		return
	}

	dueDate, err := time.Parse("2006-01-02", input.DueDate)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"errors": []ErrorMsg{{
				Field:   "dueDate",
				Message: "Due date must use format YYYY-MM-DD",
			}},
		})
		return
	}

	task := models.Task{
		Title:   input.Title,
		Content: input.Content,
		DueDate: &dueDate,
	}
	models.DB.Create(&task)

	c.JSON(201, gin.H{
		"success": true,
		"message": "Task Created Successfully",
		"data":    task,
	})
}

func FindTaskById(c *gin.Context) {
	var tasks []models.Task
	if err := models.DB.Where("id = ?", c.Param("id")).First(&tasks).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found!"})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Detail Data Task By ID : " + c.Param("id"),
		"data":    tasks,
	})
}

func UpdateTask(c *gin.Context) {
	var tasks models.Task
	if err := models.DB.Where("id = ?", c.Param("id")).First(&tasks).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found!"})
		return
	}

	//validate input
	var input ValidateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			out := make([]ErrorMsg, len(ve))
			for i, fe := range ve {
				out[i] = ErrorMsg{fe.Field(), GetErrorMsg(fe)}
			}
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"errors": out})
		}
		return
	}

	//update tasks
	models.DB.Model(&tasks).Updates(input)

	c.JSON(200, gin.H{
		"success": true,
		"message": "Task Updated Successfully",
		"data":    tasks,
	})
}

func DeleteTask(c *gin.Context) {
	var tasks models.Task
	if err := models.DB.Where("id = ?", c.Param("id")).First(&tasks).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found!"})
		return
	}

	//delete tasks
	models.DB.Delete(&tasks)

	c.JSON(200, gin.H{
		"success": true,
		"message": "Task Deleted Successfully",
	})
}