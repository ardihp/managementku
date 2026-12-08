package workspace

import (
	"fmt"
	"kanban-board/backend-api/helpers"
	"kanban-board/backend-api/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (c *WorkspaceController) DeleteWorkspace(ctx *gin.Context) {
	workspace_id := ctx.Param("id")
	parsed_workspace_id, _ := strconv.Atoi(workspace_id)

	client_id := ctx.GetString("client_id")
	user := models.User{}
	c.DB.Where("id = ? AND is_active = true", client_id).First(&user)

	if err := c.DB.First(&models.Workspace{}, parsed_workspace_id).Error; err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Workspace not found", err)
		return
	}

	err := c.DB.Transaction(func(trx *gorm.DB) error {
		workspace := models.Workspace{}
		trx.First(&workspace, parsed_workspace_id)

		workspace_members := []models.WorkspaceMember{}
		trx.Where("workspace_id = ?", workspace.Id).Find(&workspace_members)

		memberIDs := make([]string, 0, len(workspace_members))
		for _, member := range workspace_members {
			memberIDs = append(memberIDs, member.UserID)
		}

		if _, err := c.History.CreateGeneralHistory(
			trx,
			user.Id,
			"admin",
			"delete-workspace",
			fmt.Sprintf("User %s has deleted workspace %s", user.Username, workspace.Name),
			memberIDs...,
		); err != nil {
			return err
		}

		if err := trx.Where("workspace_id = ?", parsed_workspace_id).Delete(&models.WorkspaceMember{}).Error; err != nil {
			return err
		}

		if err := trx.Where("workspace_id = ?", parsed_workspace_id).Delete(&models.WorkspaceCard{}).Error; err != nil {
			return err
		}

		if err := trx.Where("workspace_id = ?", parsed_workspace_id).Delete(&models.WorkspaceCardStatus{}).Error; err != nil {
			return err
		}

		if err := trx.Delete(&models.Workspace{}, parsed_workspace_id).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Failed to delete workspace", err)
		return
	}

	helpers.SendSuccess(ctx, http.StatusOK, "Workspace deleted successfully", "")
}
