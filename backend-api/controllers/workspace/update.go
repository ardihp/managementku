package workspace

import (
	"fmt"
	"kanban-board/backend-api/helpers"
	"kanban-board/backend-api/models"
	"kanban-board/backend-api/structs"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (c *WorkspaceController) UpdateWorkspace(ctx *gin.Context) {
	req := structs.WorkspaceUpdateRequest{}
	workspace_id := ctx.Param("id")
	user_id := ctx.GetString("client_id")

	user := models.User{}
	c.DB.First(&user, user_id)

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ValidationError(ctx, err)
		return
	}

	workspace := models.Workspace{}

	if err := c.DB.First(&workspace, workspace_id).Error; err != nil {
		helpers.SendError(ctx, http.StatusUnprocessableEntity, "Workspace not found", err)
		return
	}

	workspace.Name = req.Name
	workspace.Description = req.Description

	err := c.DB.Transaction(func(trx *gorm.DB) error {
		if err := trx.Save(&workspace).Error; err != nil {
			return err
		}

		if _, err := c.History.CreateGeneralHistory(
			trx,
			user.Id,
			"admin",
			"update-workspace",
			fmt.Sprintf("User %s has updated workspace %s", user.Username, workspace.Name),
			user.Id,
		); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Failed to create workspace", err)
		return
	}

	helpers.SendSuccess(ctx, http.StatusOK, "Workspace updated successfully", structs.WorkspaceResponse{
		Id:          workspace.Id,
		Name:        workspace.Name,
		Description: workspace.Description,
		Members:     []structs.MemberDetail{},
		CreatedAt:   workspace.CreatedAt,
		UpdatedAt:   workspace.UpdatedAt,
	})
}
