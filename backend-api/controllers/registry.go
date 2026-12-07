package controllers

import (
	"kanban-board/backend-api/controllers/history"
	"kanban-board/backend-api/controllers/user"
	"kanban-board/backend-api/controllers/workspace"

	"gorm.io/gorm"
)

type AppControllers struct {
	History   *history.HistoryController
	Workspace *workspace.WorkspaceController
	User      *user.UserController
}

func InitControllers(db *gorm.DB) *AppControllers {
	historyCtrl := history.NewHistoryController(db)

	return &AppControllers{
		History:   historyCtrl,
		Workspace: workspace.NewWorkspaceController(db, historyCtrl),
		User:      user.NewUserController(db, historyCtrl),
	}
}
