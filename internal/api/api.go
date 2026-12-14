package api

import (
	"errors"
	"fmt"
	"time"
)

// defaultRetryAfter is the API's rate limit window, used when a 429 response
// does not say how long to wait
const defaultRetryAfter = time.Minute

// APIError represents an error returned by the API
type APIError struct {
	StatusCode int
	Errors     []string

	// RetryAfter is how long to wait before sending a rate-limited (429)
	// request again
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	switch e.StatusCode {
	case 401:
		return "Authentication failed. Check your API key."
	case 403:
		return "Permission denied. Check your API key permissions."
	case 404:
		return "Resource not found."
	case 422:
		if len(e.Errors) > 0 {
			return fmt.Sprintf("Validation error: %s", e.Errors[0])
		}
		return "Validation error. Check your input."
	case 429:
		if e.RetryAfter > 0 {
			return fmt.Sprintf("Rate limit exceeded. Try again in %s.", FormatWait(e.RetryAfter))
		}
		return "Rate limit exceeded. Please try again later."
	default:
		if len(e.Errors) > 0 {
			return e.Errors[0]
		}
		return fmt.Sprintf("API error: status %d", e.StatusCode)
	}
}

// IsAuthError reports whether the error is an API authentication (401) error.
func IsAuthError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == 401
}

// RetryAfter reports how long to wait before sending a request again when the
// error is an API rate limit (429) error.
func RetryAfter(err error) (time.Duration, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == 429 {
		return apiErr.RetryAfter, true
	}
	return 0, false
}

// FormatWait formats a rate limit delay for humans, e.g. "1 second" or "60 seconds".
func FormatWait(d time.Duration) string {
	seconds := int((d + time.Second - 1) / time.Second)
	if seconds == 1 {
		return "1 second"
	}
	return fmt.Sprintf("%d seconds", seconds)
}
