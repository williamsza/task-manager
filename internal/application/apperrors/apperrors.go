package apperrors

import "errors"

// ValidationError representa um erro de validação de negócio
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

// NotFoundError representa um recurso não encontrado
type NotFoundError struct{ Msg string }

func (e *NotFoundError) Error() string { return e.Msg }

// NewValidationError cria um ValidationError
func NewValidationError(msg string) error { return &ValidationError{Msg: msg} }

// NewNotFoundError cria um NotFoundError
func NewNotFoundError(msg string) error { return &NotFoundError{Msg: msg} }

// HTTPStatusFromError mapeia um erro de aplicação para o status HTTP apropriado
func HTTPStatusFromError(err error) int {
	if err == nil {
		return 200
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		return 400
	}
	var nfe *NotFoundError
	if errors.As(err, &nfe) {
		return 404
	}
	return 500
}
