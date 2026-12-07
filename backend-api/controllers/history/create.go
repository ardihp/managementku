package history

import (
	"kanban-board/backend-api/helpers"
	"kanban-board/backend-api/models"
	"kanban-board/backend-api/structs"

	"gorm.io/gorm"
)

// CreateHistoryLog creates a HistoryLog entry along with optional WorkspaceHistoryLog
// and UserHistoryLog records. Pass trx when inside a transaction, or nil to use c.DB.
func (c *HistoryController) CreateHistoryLog(trx *gorm.DB, input structs.CreateHistoryLogInput) (*models.HistoryLog, error) {
	db := c.resolveDB(trx)

	generatedID, err := helpers.GenerateUUIDv7()
	if err != nil {
		return nil, err
	}

	historyType := input.Type
	if historyType == "" {
		if input.WorkspaceID != "" {
			historyType = "workspace"
		} else {
			historyType = "general"
		}
	}

	userRole := input.UserRole
	if userRole == "" {
		userRole = "member"
	}

	historyLog := models.HistoryLog{
		ID:            generatedID,
		UserCreatedID: input.UserCreatedID,
		Type:          historyType,
		UserRole:      userRole,
		Action:        input.Action,
		Description:   input.Description,
	}

	if err := db.Create(&historyLog).Error; err != nil {
		return nil, err
	}

	if input.WorkspaceID != "" {
		workspaceHistory := models.WorkspaceHistoryLog{
			HistoryID:   historyLog.ID,
			WorkspaceID: input.WorkspaceID,
		}
		if err := db.Create(&workspaceHistory).Error; err != nil {
			return nil, err
		}
	}

	if len(input.UserIDs) > 0 {
		seen := make(map[string]struct{}, len(input.UserIDs))
		userHistories := make([]models.UserHistoryLog, 0, len(input.UserIDs))
		for _, userID := range input.UserIDs {
			if userID == "" {
				continue
			}
			if _, exists := seen[userID]; exists {
				continue
			}
			seen[userID] = struct{}{}
			userHistories = append(userHistories, models.UserHistoryLog{
				HistoryID: historyLog.ID,
				UserID:    userID,
			})
		}

		if len(userHistories) > 0 {
			if err := db.Create(&userHistories).Error; err != nil {
				return nil, err
			}
		}
	}

	return &historyLog, nil
}

// CreateGeneralHistory records a general history log and links it to one or more users.
func (c *HistoryController) CreateGeneralHistory(trx *gorm.DB, userCreatedID, userRole, action, description string, targetUserIDs ...string) (*models.HistoryLog, error) {
	return c.CreateHistoryLog(trx, structs.CreateHistoryLogInput{
		UserCreatedID: userCreatedID,
		Type:          "general",
		UserRole:      userRole,
		Action:        action,
		Description:   description,
		UserIDs:       targetUserIDs,
	})
}

// CreateWorkspaceHistory records a workspace-scoped history log.
func (c *HistoryController) CreateWorkspaceHistory(trx *gorm.DB, userCreatedID, workspaceID, userRole, action, description string) (*models.HistoryLog, error) {
	return c.CreateHistoryLog(trx, structs.CreateHistoryLogInput{
		UserCreatedID: userCreatedID,
		Type:          "workspace",
		UserRole:      userRole,
		Action:        action,
		Description:   description,
		WorkspaceID:   workspaceID,
	})
}
