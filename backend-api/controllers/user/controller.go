package user

import (
	"kanban-board/backend-api/controllers/history"

	"gorm.io/gorm"
)

type UserController struct {
	DB      *gorm.DB
	History *history.HistoryController
}

func NewUserController(db *gorm.DB, historyCtrl *history.HistoryController) *UserController {
	return &UserController{
		DB:      db,
		History: historyCtrl,
	}
}
