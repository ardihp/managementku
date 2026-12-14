package routes

import (
	"kanban-board/backend-api/controllers/workspace"
	workspaceCardControllers "kanban-board/backend-api/controllers/workspace/card"
	"kanban-board/backend-api/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func workspaceRoute(router *gin.RouterGroup, ctrl *workspace.WorkspaceController, db *gorm.DB) {
	route := router.Group("/workspace")
	{
		route.GET("/", ctrl.ListWorkspace)
		route.POST("/create", ctrl.CreateWorkspace)

		detail := route.Group("/:id")
		detail.Use(middlewares.WorkspaceMemberMiddleware(db))
		{
			detail.GET("/", ctrl.DetailWorkspace)
			detail.POST("/members", ctrl.AssignMember)
			detail.DELETE("/members", ctrl.RemoveMember)
			detail.PUT("/", ctrl.UpdateWorkspace)
			detail.DELETE("/", ctrl.DeleteWorkspace)

			card := detail.Group("/card")
			{
				card.GET("/", workspaceCardControllers.ListWorkspaceCard)
				card.POST("/create", workspaceCardControllers.CreateWorkspaceCard)
			}
		}

	}
}
