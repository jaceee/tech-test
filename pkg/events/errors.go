package events

import "errors"

var (
	ErrNotFound                = errors.New("event not found")
	ErrNoTitle                 = errors.New("event does not have a title")
	ErrTitleTooLong            = errors.New("event title must not be longer than 100 characters")
	ErrEventTimesInconsistency = errors.New("event start time must be before end time")
)
