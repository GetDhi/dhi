package database

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// UniqueFieldError exposes an actionable conflict without leaking another entry's value.
type UniqueFieldError struct {
	Field   string
	Message string
	cause   error
}

func (e *UniqueFieldError) Error() string { return e.Message }
func (e *UniqueFieldError) Unwrap() error { return e.cause }

func UniqueFieldViolation(err error) *UniqueFieldError {
	var existing *UniqueFieldError
	if errors.As(err, &existing) {
		return existing
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "entries_unique_field" {
		return &UniqueFieldError{Field: pg.ColumnName, Message: pg.Message, cause: err}
	}
	return nil
}
