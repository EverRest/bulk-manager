package errors

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrNotImplemented    = errors.New("not implemented")
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrParentNotFinished = errors.New("parent bulk process is not finished")
	ErrInvalidProcessKey = errors.New("invalid process key")
	ErrInvalidTag        = errors.New("invalid tag")
)
