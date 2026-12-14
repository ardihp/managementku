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
	client_id := ctx.GetString("client_id")
	workspace_id := ctx.Param("id")

	actor := models.WorkspaceMember{}
	if err := c.DB.Where("id = ? AND is_deleted = false", client_id).First(&actor.User).Error; err != nil {
		helpers.SendError(ctx, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	workspace := models.Workspace{}
	if err := c.DB.First(&workspace, "id = ?", workspace_id).Error; err != nil {
		helpers.SendError(ctx, http.StatusNotFound, "Workspace not found", nil)
		return
	}

	if err := c.DB.Where("workspace_id = ? AND user_id = ? AND role = 'admin'", workspace_id, client_id).First(&actor).Error; err != nil {
		helpers.SendError(ctx, http.StatusForbidden, "You don't have permission to assign member to this workspace", nil)
		return
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ValidationError(ctx, err)
		return
	}

	req.UserID = helpers.DeduplicateIDs(req.UserID)

	err := c.DB.Transaction(func(trx *gorm.DB) error {
		existing_members := []models.WorkspaceMember{}
		trx.Preload("User").Where("workspace_id = ?", workspace_id).Find(&existing_members)

		for _, member := range existing_members {
			if slices.Contains(req.UserID, member.UserID) {
				return helpers.NewAppError(
					http.StatusConflict,
					"Failed assign member to workspace",
					fmt.Errorf("%s is already a member of this workspace", member.User.Name),
				)
			}
		}

		assigned_user := []models.WorkspaceMember{}

		for key := range req.UserID {
			user := models.User{}

			if err := trx.First(&user, "id = ? AND is_deleted = false", req.UserID[key]).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return helpers.NewAppError(http.StatusNotFound, "Unknown user found", err)
				}
				return err
			}

			role := req.Role

			assigned_user = append(assigned_user, models.WorkspaceMember{
				WorkspaceID: workspace_id,
				UserID:      user.Id,
				Role:        role,
			})

			if _, err := c.History.CreateGeneralHistory(
				trx,
				client_id,
				"member",
				"assign-member",
				fmt.Sprintf("%s has added you to workspace %s", actor.User.Name, workspace.Name),
				user.Id,
			); err != nil {
				return err
			}

			if _, err := c.History.CreateGeneralHistory(
				trx,
				client_id,
				"admin",
				"assign-member",
				fmt.Sprintf("%s added %s to workspace %s", actor.User.Name, user.Name, workspace.Name),
				client_id,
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
		var appErr *helpers.AppError
		if errors.As(err, &appErr) {
			helpers.SendError(ctx, appErr.StatusCode, appErr.Message, appErr)
			return
		}

		helpers.SendError(ctx, http.StatusInternalServerError, "Failed to assign member to workspace", err)
		return
	}

	helpers.SendSuccess(ctx, http.StatusCreated, "Member assigned successfully", nil)
}

func (c *WorkspaceController) RemoveMember(ctx *gin.Context) {
	client_id := ctx.GetString("client_id")
	workspace_id := ctx.Param("id")

	actor := models.WorkspaceMember{}
	if err := c.DB.Where("id = ? AND is_deleted = false", client_id).First(&actor.User).Error; err != nil {
		helpers.SendError(ctx, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	workspace := models.Workspace{}
	if err := c.DB.First(&workspace, "id = ?", workspace_id).Error; err != nil {
		helpers.SendError(ctx, http.StatusNotFound, "Workspace not found", nil)
		return
	}

	if err := c.DB.Where("workspace_id = ? AND user_id = ? AND role = 'admin'", workspace_id, client_id).First(&actor).Error; err != nil {
		helpers.SendError(ctx, http.StatusForbidden, "You don't have permission to remove member to this workspace", nil)
		return
	}

	req := structs.WorkspaceRemoveMember{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ValidationError(ctx, err)
		return
	}

	req.UserID = helpers.DeduplicateIDs(req.UserID)

	err := c.DB.Transaction(func(trx *gorm.DB) error {
		list_delete_users := []models.WorkspaceMember{}
		var deleted_admin int64

		for _, user_id := range req.UserID {
			user := models.WorkspaceMember{}

			if err := trx.Model(&models.User{}).Where("id = ?", user_id).First(&user.User).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return helpers.NewAppError(http.StatusNotFound, "Unknown user found", err)
				}
				return err
			}

			if err := trx.Model(&models.WorkspaceMember{}).Where("workspace_id = ? AND user_id = ?", workspace_id, user_id).First(&user).Error; err != nil {
				return helpers.NewAppError(http.StatusBadRequest, "Failed to remove member from workspace", fmt.Errorf("%s is not a member of this workspace", user.User.Name))
			}

			if user.Role == "admin" {
				deleted_admin += 1
			}

			if _, err := c.History.CreateGeneralHistory(
				trx,
				client_id,
				"member",
				"remove-member",
				fmt.Sprintf("%s has removed you from workspace %s", actor.User.Name, workspace.Name),
				user.UserID,
			); err != nil {
				return err
			}

			if _, err := c.History.CreateGeneralHistory(
				trx,
				client_id,
				"admin",
				"remove-member",
				fmt.Sprintf("%s removed %s to workspace %s", actor.User.Name, user.User.Name, workspace.Name),
				client_id,
			); err != nil {
				return err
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
			return helpers.NewAppError(http.StatusBadRequest, "Failed to remove member from workspace", fmt.Errorf("You cannot remove all admins from the workspace"))
		}

		if err := trx.Delete(list_delete_users).Error; err != nil {
			return err
		}

		for _, user := range list_delete_users {
			workspace_card_member := []models.WorkspaceCardMember{}
			if err := trx.Where("user_id = ?", user.UserID).Find(&workspace_card_member).Error; err != nil {
				return err
			}

			if len(workspace_card_member) == 0 {
				return nil
			}

			if err := trx.Delete(workspace_card_member).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		var appErr *helpers.AppError
		if errors.As(err, &appErr) {
			helpers.SendError(ctx, appErr.StatusCode, appErr.Message, appErr)
			return
		}

		helpers.SendError(ctx, http.StatusInternalServerError, "Failed to remove member from workspace", err)
		return
	}

	helpers.SendSuccess(ctx, http.StatusOK, "Member removed successfully", nil)
}
