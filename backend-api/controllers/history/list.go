package history

import (
	"kanban-board/backend-api/helpers"
	"kanban-board/backend-api/models"
	"kanban-board/backend-api/structs"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

func (c *HistoryController) ListHistoryLog(ctx *gin.Context) {
	req := structs.ListHistoryLogRequest{}
	user_id := ctx.GetString("client_id")
	user := models.User{}
	c.DB.First(&user, "id = ?", user_id)

	if err := ctx.ShouldBindQuery(&req); err != nil {
		helpers.ValidationError(ctx, err)
		return
	}

	list_history_logs := []structs.HistoryLogResponse{}
	user_history_logs := []models.UserHistoryLog{}

	if err := c.DB.Where("user_id = ?", user_id).Order("created_at DESC").Find(&user_history_logs).Error; err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Failed to retreive history logs", err)
		return
	}

	for _, log := range user_history_logs {
		history_log := models.HistoryLog{}

		c.DB.Preload(clause.Associations).First(&history_log, "id = ?", log.HistoryID)

		list_history_logs = append(list_history_logs, structs.HistoryLogResponse{
			ID:          history_log.ID,
			User:        history_log.UserCreated.Username,
			Type:        history_log.Type,
			Action:      history_log.Action,
			Description: history_log.Description,
			CreatedAt:   history_log.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   history_log.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	helpers.SendSuccess(ctx, http.StatusOK, "Success to retreive history logs", list_history_logs)
}

func (c *HistoryController) ListWorkspaceHistoryLog(ctx *gin.Context) {
	workspace_id := ctx.Param("id")

	user_id := ctx.GetString("client_id")
	user := models.User{}
	c.DB.First(&user, "id = ?", user_id)

	list_history_logs := []structs.HistoryLogResponse{}

	workspace_history_logs := []models.WorkspaceHistoryLog{}

	if err := c.DB.Where("workspace_id = ?", workspace_id).Order("created_at DESC").Find(&workspace_history_logs).Error; err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, "Failed to retreive history logs", err)
		return
	}

	for _, log := range workspace_history_logs {
		history_log := models.HistoryLog{}

		c.DB.Preload(clause.Associations).First(&history_log, "id = ?", log.HistoryID)

		list_history_logs = append(list_history_logs, structs.HistoryLogResponse{
			ID:          history_log.ID,
			User:        history_log.UserCreated.Username,
			Type:        history_log.Type,
			Action:      history_log.Action,
			Description: history_log.Description,
			CreatedAt:   history_log.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   history_log.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	helpers.SendSuccess(ctx, http.StatusOK, "Success to retreive workspace history logs", list_history_logs)
}
