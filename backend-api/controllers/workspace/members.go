package workspace

import (
	"errors"
	"fmt"
	"kanban-board/backend-api/helpers"
	"kanban-board/backend-api/models"
	"kanban-board/backend-api/structs"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (c *WorkspaceController) AssignMember(ctx *gin.Context) {
	req := structs.WorkspaceAssignMember{}
	user_id := ctx.GetString("user_id")
	workspace_id := ctx.Param("id")

	actor := models.User{}
	c.DB.First(&actor, "id = ?", user_id)

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ValidationError(ctx, err)
		return
	}

	workspace := models.Workspace{}

	err := c.DB.Transaction(func(trx *gorm.DB) error {
		if err := trx.First(&workspace, "id = ?", workspace_id).Error; err != nil {
			return fmt.Errorf("Workspace not found")
		}

		existing_members := []models.WorkspaceMember{}
		existing_member_ids := []string{}

		trx.Model(&models.WorkspaceMember{}).Where("workspace_id = ?", workspace_id).Pluck("user_id", &existing_member_ids)
		trx.Preload("User").Where("workspace_id = ?", workspace_id).Find(&existing_members)

		for _, member := range existing_members {
			if slices.Contains(req.UserID, member.UserID) {
				return fmt.Errorf("User %s is already a member of this workspace", member.User.Name)
			}
		}

		assigned_user := []models.WorkspaceMember{}

		for key := range req.UserID {
			user := models.User{}
			exist_member := models.WorkspaceMember{}

			if err := trx.First(&user, "id = ?", req.UserID[key]).Error; err != nil {
				return errors.New("Unknown user found")
			}

			trx.Where("workspace_id = ? AND user_id = ?", workspace_id, user.Id).First(&exist_member)

			role := req.Role

			assigned_user = append(assigned_user, models.WorkspaceMember{
				WorkspaceID: workspace_id,
				UserID:      user.Id,
				Role:        role,
			})

			if _, err := c.History.CreateGeneralHistory(
				trx,
				user_id,
				"member",
				"assign-member",
				fmt.Sprintf("User %s has added you to workspace %s", actor.Username, workspace.Name),
				user.Id,
			); err != nil {
				return err
			}

			if _, err := c.History.CreateGeneralHistory(
				trx,
				user_id,
				"admin",
				"assign-member",
				fmt.Sprintf("User %s added %s to workspace %s", actor.Username, user.Username, workspace.Name),
				user_id,
			); err != nil {
				return err
			}
		}

		if err := trx.Create(&assigned_user).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Failed assign member to workspace", err)
		return
	}

	helpers.SendSuccess(ctx, http.StatusCreated, "User assigned successfully", nil)
}

func (c *WorkspaceController) RemoveMember(ctx *gin.Context) {
	workspace_id := ctx.Param("id")

	req := structs.WorkspaceRemoveMember{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ValidationError(ctx, err)
		return
	}

	err := c.DB.Transaction(func(trx *gorm.DB) error {
		list_delete_users := []models.WorkspaceMember{}
		var deleted_admin int64

		for _, user_id := range req.UserID {
			user := models.WorkspaceMember{}

			if err := trx.Model(&models.User{}).Where("id = ?", user_id).First(&user.User).Error; err != nil {
				return errors.New("Unknown user found")
			}

			if err := trx.Model(&models.WorkspaceMember{}).Where("workspace_id = ? AND user_id = ?", workspace_id, user_id).First(&user).Error; err != nil {
				return fmt.Errorf("User %s is not a member of this workspace", user.User.Name)
			}

			if user.Role == "admin" {
				deleted_admin += 1
			}

			list_delete_users = append(list_delete_users, models.WorkspaceMember{
				WorkspaceID: workspace_id,
				UserID:      user_id,
				Role:        user.Role,
			})
		}

		var admin_workspace int64

		if err := trx.Model(&models.WorkspaceMember{}).Where("workspace_id = ? AND role = ?", workspace_id, "admin").Count(&admin_workspace).Error; err != nil {
			return err
		}

		if deleted_admin >= admin_workspace {
			return errors.New("You cannot delete all admins from the workspace")
		}

		if err := trx.Delete(list_delete_users).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Failed remove users from workspace", err)
		return
	}

	helpers.SendSuccess(ctx, http.StatusOK, "Users removed successfully", nil)
}
