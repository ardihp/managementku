package workspace

import (
	"kanban-board/backend-api/helpers"
	"kanban-board/backend-api/models"
	"kanban-board/backend-api/structs"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (c *WorkspaceController) ListWorkspace(ctx *gin.Context) {
	client_id := ctx.GetString("client_id")
	user := models.User{Id: (client_id)}

	if err := c.DB.First(&user).Error; err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Failed get user info", err)
		return
	}

	response := []structs.WorkspaceResponse{}
	workspace_by_member := []string{}

	c.DB.Model(&models.WorkspaceMember{}).Where("user_id = ?", user.Id).Pluck("workspace_id", &workspace_by_member)

	for _, workspace_id := range workspace_by_member {
		workspace := models.Workspace{}
		workspace_member := []models.WorkspaceMember{}

		c.DB.First(&workspace, "id = ?", workspace_id)
		c.DB.Preload("User").Find(&workspace_member, "workspace_id = ?", workspace_id)

		members := []structs.MemberDetail{}

		for _, member := range workspace_member {
			members = append(members, structs.MemberDetail{
				Id:       member.UserID,
				Name:     member.User.Name,
				Username: member.User.Username,
				Email:    member.User.Email,
				Role:     member.Role,
			})
		}

		response = append(response, structs.WorkspaceResponse{
			Id:          workspace_id,
			Name:        workspace.Name,
			Description: workspace.Description,
			Members:     members,
			CreatedAt:   workspace.CreatedAt,
			UpdatedAt:   workspace.UpdatedAt,
		})
	}

	helpers.SendSuccess(ctx, http.StatusOK, "Workspace retrieved successfully", response)
}
