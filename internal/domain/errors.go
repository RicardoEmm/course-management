package domain

import "errors"

var (
	ErrCourseNotFound      = errors.New("course not found")
	ErrCourseAlreadyExists = errors.New("course already exists")
	ErrUnmarshal           = errors.New("couldn't unmarshal item")
	ErrMarshal             = errors.New("couldn't marshal item")
	ErrInvalidCourse       = errors.New("invalid course")
)
