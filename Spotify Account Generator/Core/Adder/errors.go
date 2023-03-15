package add

import "errors"

var (
	InvalidCredentialsError error = errors.New("Invalid Credentials")
	UnknownError            error = errors.New("Invalid Recaptcha Token")
	RateLimited             error = errors.New("Ratelimited Proxy")
)
