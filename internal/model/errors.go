package model

import "errors"

var (
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("resource conflict")
	ErrInvalidState = errors.New("invalid state transition")
	ErrUnavailable  = errors.New("responder unavailable")
	ErrInvalidInput = errors.New("invalid input")
)
