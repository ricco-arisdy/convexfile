package application

import "errors"

// ErrorCategory represents an application error classification.
type ErrorCategory string

const (
	ErrorCategoryRequest    ErrorCategory = "ERR-01"
	ErrorCategoryInput      ErrorCategory = "ERR-02"
	ErrorCategoryDependency ErrorCategory = "ERR-03"
	ErrorCategoryConversion ErrorCategory = "ERR-04"
	ErrorCategoryOutput     ErrorCategory = "ERR-05"
	ErrorCategoryInternal   ErrorCategory = "ERR-06"
)

// AppError represents a classified application error.
type AppError struct {
	Category ErrorCategory
	Message  string
	Cause    error
}

// Error returns the user-facing error description.
func (e *AppError) Error() string {
	return e.Message
}

// Unwrap preserves the underlying error for internal inspection.
func (e *AppError) Unwrap() error {
	return e.Cause
}

// NewAppError creates a classified application error.
func NewAppError(
	category ErrorCategory,
	message string,
	cause error,
) *AppError {
	return &AppError{
		Category: category,
		Message:  message,
		Cause:    cause,
	}
}

// CategoryOf returns the error category.
// Unclassified errors are treated as internal errors.
func CategoryOf(err error) ErrorCategory {
	var appError *AppError

	if errors.As(err, &appError) {
		return appError.Category
	}

	return ErrorCategoryInternal
}
