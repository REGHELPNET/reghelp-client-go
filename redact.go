package reghelp

import (
	"errors"
	"net/url"
	"strings"
)

// redacted replaces the API key in errors returned to the caller.
const redacted = "REDACTED"

// networkError wraps a transport failure as an *Error with Code "NETWORK".
//
// The API key travels in the query string, and net/http puts the request URL
// into its errors, so both Message and Cause carry the key replaced by
// REDACTED.
func (c *Client) networkError(err error) *Error {
	clean := c.redactError(err)
	return &Error{Code: "NETWORK", Message: clean.Error(), Cause: clean}
}

// redactError returns err with the API key removed from its text.
//
// A *url.Error is copied with a cleaned URL and its own Err, so errors.Is and
// errors.As still reach context.DeadlineExceeded, *net.OpError and the like.
// Any other error whose text holds the key is wrapped in a *redactedError,
// which answers errors.Is / errors.As for the original error without handing
// it out through Unwrap. Errors without the key are returned unchanged.
func (c *Client) redactError(err error) error {
	if err == nil || c.apiKey == "" {
		return err
	}
	if ue, ok := err.(*url.Error); ok {
		return &url.Error{Op: ue.Op, URL: c.redactString(ue.URL), Err: c.redactError(ue.Err)}
	}
	msg := err.Error()
	clean := c.redactString(msg)
	if clean == msg {
		return err
	}
	return &redactedError{msg: clean, err: err}
}

// redactString replaces the API key, raw and query-escaped, with REDACTED.
func (c *Client) redactString(s string) string {
	if c.apiKey == "" {
		return s
	}
	s = strings.ReplaceAll(s, c.apiKey, redacted)
	if escaped := url.QueryEscape(c.apiKey); escaped != c.apiKey {
		s = strings.ReplaceAll(s, escaped, redacted)
	}
	return s
}

// redactedError is an error whose text had the API key in it.
type redactedError struct {
	msg string
	err error
}

func (e *redactedError) Error() string { return e.msg }

// Is reports whether the original error matches target.
func (e *redactedError) Is(target error) bool { return errors.Is(e.err, target) }

// As finds the first error in the original chain that matches target.
func (e *redactedError) As(target any) bool { return errors.As(e.err, target) }

// Timeout reports whether the original error is a timeout.
func (e *redactedError) Timeout() bool {
	var t interface{ Timeout() bool }
	return errors.As(e.err, &t) && t.Timeout()
}
