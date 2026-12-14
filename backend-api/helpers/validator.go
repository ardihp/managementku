package helpers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func toSnakeCase(str string) string {
	var result strings.Builder
	runes := []rune(str)

	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 && (unicode.IsLower(runes[i-1]) || (i+1 < len(runes) && unicode.IsLower(runes[i+1]))) {
				result.WriteByte('_')
			}
			result.WriteRune(unicode.ToLower(r))
		} else {
			result.WriteRune(r)
		}
	}

	return result.String()
}

func TranslateErrorMessage(err error) map[string]string {
	errorsMap := make(map[string]string)
	if err == nil {
		return errorsMap
	}

	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		for _, fieldError := range validationErrors {
			field := toSnakeCase(fieldError.Field())
			switch fieldError.Tag() {
			case "required":
				errorsMap[field] = fmt.Sprintf("%s is required", field)
			case "email":
				errorsMap[field] = "Invalid email format"
			case "unique":
				errorsMap[field] = fmt.Sprintf("%s already exists", field)
			case "min":
				errorsMap[field] = fmt.Sprintf("%s must be at least %s characters", field, fieldError.Param())
			case "max":
				errorsMap[field] = fmt.Sprintf("%s must be at most %s characters", field, fieldError.Param())
			case "numeric":
				errorsMap[field] = fmt.Sprintf("%s must be a number", field)
			case "oneof":
				errorsMap[field] = fmt.Sprintf("%s must be one of: %s", field, strings.ReplaceAll(fieldError.Param(), " ", ", "))
			default:
				errorsMap[field] = "Invalid value"
			}
		}
		return errorsMap
	}

	var syntaxErr *json.SyntaxError
	var unmarshalTypeErr *json.UnmarshalTypeError
	switch {
	case errors.Is(err, io.EOF):
		errorsMap["body"] = "Request body is required"
	case errors.As(err, &syntaxErr):
		errorsMap["body"] = "Invalid JSON format"
	case errors.As(err, &unmarshalTypeErr):
		field := toSnakeCase(unmarshalTypeErr.Field)
		if field == "" {
			field = "body"
		}
		errorsMap[field] = fmt.Sprintf("Invalid value type for %s", field)
	case IsDuplicateEntryError(err):
		if strings.Contains(err.Error(), "username") {
			errorsMap["username"] = "Username already exists"
		}
		if strings.Contains(err.Error(), "email") {
			errorsMap["email"] = "Email already exists"
		}
		if len(errorsMap) == 0 {
			errorsMap["error"] = "Duplicate entry already exists"
		}
	case errors.Is(err, gorm.ErrRecordNotFound):
		errorsMap["error"] = "Record not found"
	case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
		errorsMap["password"] = "Invalid password"
	default:
		errorsMap["description"] = err.Error()
	}

	return errorsMap
}

func IsDuplicateEntryError(err error) bool {
	// Mengecek apakah error merupakan duplikasi entri
	return err != nil && strings.Contains(err.Error(), "Duplicate entry")
}

func DeduplicateIDs(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	result := make([]string, 0, len(ids))

	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}

	return result
}
