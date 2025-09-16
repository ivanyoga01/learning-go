package models

import "time"

type Task struct {
	Id      int        `json:"id" gorm:"primary_key"`
	Title   string     `json:"title"`
	Content string     `json:"content"`
	DueDate *time.Time `json:"dueDate" gorm:"type:date"`
}
