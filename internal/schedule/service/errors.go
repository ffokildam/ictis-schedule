package service

import "errors"

var (
	ErrGroupNotFound = errors.New("group not found")
	ErrWeekNotFound  = errors.New("week not found")
)
