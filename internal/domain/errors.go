package domain

import "errors"

// ErrValidation is the sentinel error matched by every domain invariant violation.
var ErrValidation = errors.New("domain validation error")

// DomainError reports that a domain rule or invariant was violated.
type DomainError struct {
	Message string
}

// NewDomainError creates a typed domain validation error.
func NewDomainError(message string) error {
	return &DomainError{Message: message}
}

func (e *DomainError) Error() string {
	return e.Message
}

func (e *DomainError) Unwrap() error {
	return ErrValidation
}
