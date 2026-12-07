package workspace

import (
	"kanban-board/backend-api/controllers/history"

	"gorm.io/gorm"
)

type WorkspaceController struct {
	DB      *gorm.DB
	History *history.HistoryController
}

func NewWorkspaceController(db *gorm.DB, historyCtrl *history.HistoryController) *WorkspaceController {
	return &WorkspaceController{
		DB:      db,
		History: historyCtrl,
	}
}
