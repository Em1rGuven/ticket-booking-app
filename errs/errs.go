package errs

import "errors"

var (
	InvalidInput     = errors.New("invalid input")
	UserAlreadyExist = errors.New("user already exist")
	RequestCancelled = errors.New("request cancelled")
)
