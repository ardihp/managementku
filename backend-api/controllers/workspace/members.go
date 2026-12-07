package workspace

import (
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
	members := []structs.MemberDetail{}

	err := c.DB.Transaction(func(trx *gorm.DB) error {
		if err := trx.First(&workspace, "id = ?", workspace_id).Error; err != nil {
			return err
		}

		existing_members := []string{}
		trx.Model(&models.WorkspaceMember{}).Where("workspace_id = ?", workspace_id).Pluck("user_id", &existing_members)

		for _, member_id := range existing_members {
			user := models.User{}
			trx.First(&user, "id = ?", member_id)

			if !slices.Contains(req.UserID, member_id) && member_id != user_id {
				if _, err := c.History.CreateGeneralHistory(
					trx,
					user_id,
					"member",
					"assign-member",
					fmt.Sprintf("User %s has remove you from workspace %s", actor.Username, workspace.Name),
					user.Id,
				); err != nil {
					return err
				}

				if _, err := c.History.CreateGeneralHistory(
					trx,
					user_id,
					"admin",
					"assign-member",
					fmt.Sprintf("User %s remove %s from workspace %s", actor.Username, user.Username, workspace.Name),
					user_id,
				); err != nil {
					return err
				}
			}
		}

		assigned_user := []models.WorkspaceMember{}

		for key := range req.UserID {
			user := models.User{}
			exist_member := models.WorkspaceMember{}

			if err := trx.First(&user, "id = ?", req.UserID[key]).Error; err != nil {
				return err
			}

			trx.Where("workspace_id = ? AND user_id = ?", workspace_id, user.Id).First(&exist_member)

			role := ""

			if exist_member.Role != "" {
				role = exist_member.Role
			} else {
				role = "user"
			}

			assigned_user = append(assigned_user, models.WorkspaceMember{
				WorkspaceID: workspace_id,
				UserID:      user.Id,
				Role:        role,
			})

			members = append(members, structs.MemberDetail{
				Id:       user.Id,
				Name:     user.Name,
				Username: user.Username,
				Email:    user.Email,
				Role:     role,
			})

			if user.Id != user_id && !slices.Contains(existing_members, user.Id) {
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
		}

		if err := trx.Delete(&models.WorkspaceMember{WorkspaceID: workspace_id}).Error; err != nil {
			return err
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

	helpers.SendSuccess(ctx, http.StatusCreated, "User assigned successfully", structs.WorkspaceResponse{
		Id:          workspace.Id,
		Name:        workspace.Name,
		Description: workspace.Description,
		Members:     members,
		CreatedAt:   workspace.CreatedAt,
		UpdatedAt:   workspace.UpdatedAt,
	})
}

func (c *WorkspaceController) RemoveMember(ctx *gin.Context) {

}
