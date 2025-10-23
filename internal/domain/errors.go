package domain

import "errors"

var (
	ErrFieldsNotSpecified   = errors.New("fields are not specified")
	ErrInvalidFieldRange    = errors.New("invalid field range")
	ErrFieldNumIsZero       = errors.New("fields are numbered starting from 1")
	ErrInvalidFlagArgument  = errors.New("invalid flag argument")
	ErrDelimIsNotSingleChar = errors.New("delimiter must be a single character")
)
