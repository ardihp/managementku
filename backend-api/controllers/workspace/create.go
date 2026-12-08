package workspace

import (
	"kanban-board/backend-api/helpers"
	"kanban-board/backend-api/models"
	"kanban-board/backend-api/structs"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (c *WorkspaceController) CreateWorkspace(ctx *gin.Context) {
	req := structs.WorkspaceCreateRequest{}
	user_id := ctx.GetString("client_id")
	user := models.User{Id: user_id}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.ValidationError(ctx, err)
		return
	}

	generatedId, err := helpers.GenerateUUIDv7()

	if err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Failed to generate UUID", err)
		return
	}

	workspace := models.Workspace{
		Id:            generatedId,
		Name:          req.Name,
		Description:   req.Description,
		UserCreatedID: user.Id,
	}

	err = c.DB.Transaction(func(trx *gorm.DB) error {
		if err := trx.Create(&workspace).Error; err != nil {
			return err
		}

		statuses := []structs.WorkspaceCardStatus{
			{Name: "Backlog", Color: "gray", Order: 0},
			{Name: "In Progress", Color: "yellow", Order: 1},
			{Name: "Completed", Color: "green", Order: 2}}

		for _, status := range statuses {
			generatedId, err := helpers.GenerateUUIDv7()

			if err != nil {
				return err
			}

			workspace_card_status := models.WorkspaceCardStatus{
				Id:          generatedId,
				WorkspaceID: workspace.Id,
				Name:        status.Name,
				Color:       status.Color,
				Order:       status.Order,
			}

			if err := trx.Create(&workspace_card_status).Error; err != nil {
				return err
			}
		}

		workspace_member := models.WorkspaceMember{WorkspaceID: workspace.Id, UserID: user_id, Role: "admin"}

		if err := trx.Create(&workspace_member).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Failed to create workspace", err)
		return
	}

	helpers.SendSuccess(ctx, http.StatusCreated, "Workspace created successfully", structs.CreateWorkspaceResponse{
		Id:          workspace.Id,
		Name:        workspace.Name,
		Description: workspace.Description,
		CreatedAt:   workspace.CreatedAt,
		UpdatedAt:   workspace.UpdatedAt,
	})
}
