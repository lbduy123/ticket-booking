package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string                 `json:"error"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// ValidationErrorResponse represents validation error details
type ValidationErrorResponse struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ErrorHandler is a middleware that handles errors consistently
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if there are any errors
		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			// Check if it's a validation error
			if validationErrs, ok := err.Err.(validator.ValidationErrors); ok {
				var details []ValidationErrorResponse
				for _, e := range validationErrs {
					details = append(details, ValidationErrorResponse{
						Field:   e.Field(),
						Message: getValidationErrorMessage(e),
					})
				}

				c.JSON(http.StatusBadRequest, ErrorResponse{
					Error:   "Validation failed",
					Details: map[string]interface{}{"validation_errors": details},
				})
				return
			}

			// Generic error
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error: err.Error(),
			})
		}
	}
}

// getValidationErrorMessage returns a human-readable validation error message
func getValidationErrorMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return "Value is too small"
	case "max":
		return "Value is too large"
	default:
		return "Invalid value"
	}
}
