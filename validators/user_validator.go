package validators

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

// Validator holds the validator instance
var Validator = validator.New()

// ValidationError represents a formatted validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidateStruct validates a struct and returns formatted errors
func ValidateStruct(payload interface{}) []ValidationError {
	var errors []ValidationError

	err := Validator.Struct(payload)
	if err == nil {
		return nil
	}

	for _, err := range err.(validator.ValidationErrors) {
		errors = append(errors, ValidationError{
			Field:   toSnakeCase(err.Field()),
			Message: formatMessage(err),
		})
	}

	return errors
}

// formatMessage returns a human-readable validation error message
func formatMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", toSnakeCase(err.Field()))
	case "email":
		return "invalid email format"
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", toSnakeCase(err.Field()), err.Param())
	case "max":
		return fmt.Sprintf("%s must not exceed %s characters", toSnakeCase(err.Field()), err.Param())
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters", toSnakeCase(err.Field()), err.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", toSnakeCase(err.Field()), err.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", toSnakeCase(err.Field()), err.Param())
	default:
		return fmt.Sprintf("%s is invalid", toSnakeCase(err.Field()))
	}
}

// toSnakeCase converts a PascalCase field name to snake_case
func toSnakeCase(s string) string {
	var result []byte
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, byte(c+32))
		} else {
			result = append(result, byte(c))
		}
	}
	return string(result)
}
