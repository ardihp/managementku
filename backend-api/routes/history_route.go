package routes

import (
	"kanban-board/backend-api/controllers/history"

	"github.com/gin-gonic/gin"
)

func historyRoute(router *gin.RouterGroup, ctrl *history.HistoryController) {
	history := router.Group("/history")
	{
		history.GET("/", ctrl.ListHistoryLog)
		history.GET("/workspace/:id", ctrl.ListWorkspaceHistoryLog)
	}

}
