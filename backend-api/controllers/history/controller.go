package history

import (
	"gorm.io/gorm"
)

type HistoryController struct {
	DB *gorm.DB
}

func NewHistoryController(db *gorm.DB) *HistoryController {
	return &HistoryController{DB: db}
}

func (c *HistoryController) resolveDB(trx *gorm.DB) *gorm.DB {
	if trx != nil {
		return trx
	}
	return c.DB
}
