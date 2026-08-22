package apperrors

import "errors"

var (
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
	ErrInvalid    = errors.New("invalid input")
	ErrClosed     = errors.New("survey is closed")
	ErrAlertState = errors.New("alert state blocks ingestion")
)

func IsNotFound(err error) bool   { return errors.Is(err, ErrNotFound) }
func IsConflict(err error) bool   { return errors.Is(err, ErrConflict) }
func IsInvalid(err error) bool    { return errors.Is(err, ErrInvalid) }
func IsClosed(err error) bool     { return errors.Is(err, ErrClosed) }
func IsAlertState(err error) bool { return errors.Is(err, ErrAlertState) }
