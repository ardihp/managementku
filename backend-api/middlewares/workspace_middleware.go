package middlewares

import (
	"errors"
	"kanban-board/backend-api/helpers"
	"kanban-board/backend-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func WorkspaceMemberMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		client_id := c.GetString("client_id")

		workspace_id := c.Param("id")
		if workspace_id == "" {
			helpers.SendError(c, http.StatusBadGateway, "Workspace ID is required", nil)
			c.Abort()
			return
		}

		workspace := models.Workspace{}
		if err := db.First(&workspace, "id = ?", workspace_id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				helpers.SendError(c, http.StatusNotFound, "Workspace not found", nil)
			} else {
				helpers.SendError(c, http.StatusInternalServerError, "Failed to verify workspace", err)
			}
			c.Abort()
			return
		}

		member := models.WorkspaceMember{}
		if err := db.First(&member, "user_id = ? AND workspace_id = ?", client_id, workspace_id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				helpers.SendError(c, http.StatusNotFound, "You are not a member for this workspace", nil)
			} else {
				helpers.SendError(c, http.StatusInternalServerError, "Failed to verify workspace membership", err)
			}
			c.Abort()
			return
		}

		c.Set("workspace", workspace)
		c.Set("workspace_role", member.Role)

		c.Next()
	}
}
