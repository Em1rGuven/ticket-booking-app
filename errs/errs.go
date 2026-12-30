package errs

import "errors"

var (
	InvalidInput     = errors.New("invalid input")
	InvalidLoginInfo = errors.New("invalid login info")
	UserAlreadyExist = errors.New("user already exist")
	RequestCancelled = errors.New("request cancelled")
)
