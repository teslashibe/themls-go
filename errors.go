package themls

import (
	"errors"
	"fmt"
)

// Sentinel errors.
var (
	ErrInvalidAuth   = errors.New("themls: missing or invalid auth credentials")
	ErrUnauthorized  = errors.New("themls: unauthorized (session expired)")
	ErrForbidden     = errors.New("themls: forbidden")
	ErrNotFound      = errors.New("themls: not found")
	ErrRateLimited   = errors.New("themls: rate limited")
	ErrInvalidParams = errors.New("themls: invalid parameters")
	ErrRequestFailed = errors.New("themls: request failed")
	ErrLoginFailed   = errors.New("themls: login failed (bad agent id / password)")
)

// HTTPError is returned for unexpected non-2xx HTTP responses.
type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("themls: HTTP %d: %s", e.StatusCode, e.Body)
}
