package handlers

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"go-gin-boilerplate/internal/http/dto"
)

func handleValidationError(ctx *gin.Context, err error) {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		ctx.JSON(400, dto.ErrorResponse{Message: "invalid request"})
		return
	}

	errorsByField := make(map[string][]string, len(validationErrors))
	for _, validationErr := range validationErrors {
		field := camelToSnake(validationErr.Field())
		errorsByField[field] = append(errorsByField[field], validationMessage(field, validationErr))
	}

	ctx.JSON(422, dto.ValidationErrorResponse{
		Message: "The given data was invalid.",
		Errors:  errorsByField,
	})
}

func validationMessage(field string, err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("The %s field is required.", field)
	case "email":
		return fmt.Sprintf("The %s must be a valid email address.", field)
	case "min":
		return fmt.Sprintf("The %s must be at least %s characters.", field, err.Param())
	default:
		return fmt.Sprintf("The %s field is invalid.", field)
	}
}

func camelToSnake(input string) string {
	var builder strings.Builder
	for i, r := range input {
		if unicode.IsUpper(r) && i > 0 {
			builder.WriteByte('_')
		}
		builder.WriteRune(unicode.ToLower(r))
	}
	return builder.String()
}
