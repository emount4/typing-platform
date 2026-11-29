package exercise

import "errors"

var (
	ErrConstraintsUnsatisfiable = errors.New("целевые связки не помещаются в допустимую длину")
	ErrGenerationFailed         = errors.New("не удалось создать допустимый текст за 20 попыток")
)

// ValidationError описывает неверный параметр без привязки к HTTP.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func invalid(field, message string) *ValidationError {
	return &ValidationError{Field: field, Message: message}
}
