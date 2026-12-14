package helpers

import (
	"kanban-board/backend-api/structs"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AppError struct {
	StatusCode int
	Message    string
	Err        error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewAppError(statusCode int, message string, err error) *AppError {
	return &AppError{
		StatusCode: statusCode,
		Message:    message,
		Err:        err,
	}
}

func SendSuccess(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, structs.SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func SendError(c *gin.Context, statusCode int, message string, err error) {
	errorsMap := make(map[string]string)
	if statusCode < http.StatusInternalServerError {
		errorsMap = TranslateErrorMessage(err)
	}

	c.JSON(statusCode, structs.ErrorResponse{
		Success: false,
		Message: message,
		Errors:  errorsMap,
	})
}

func ValidationError(c *gin.Context, err error) {
	c.JSON(http.StatusUnprocessableEntity, structs.ErrorResponse{
		Success: false,
		Message: "Validation Error",
		Errors:  TranslateErrorMessage(err),
	})
}
