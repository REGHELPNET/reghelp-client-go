package reghelp

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// WaitForResult polls the matching getStatus endpoint until the task reaches
// a terminal state (done, error or timeout), the deadline elapses, or ctx is
// canceled. A failed task is returned, not turned into an error: check Status
// and read Message. The timeout status is reported only for email tasks whose
// code did not arrive in time.
//
// timeout 0 → 180s (matches Python SDK default).
// pollInterval 0 → 2s (matches Python SDK default).
//
// Returns the concrete *XxxStatusResponse (use AnyStatus for the interface
// boundary). On timeout returns an error matching ErrTimeout (use errors.Is);
// when ctx is canceled returns an error matching ctx.Err() (use errors.Is).
//
// A temporary HTTP 503 from the status endpoint (errors.Is(err, ErrUnavailable))
// does not end the wait: polling continues until the deadline.
func (c *Client) WaitForResult(
	ctx context.Context,
	taskID string,
	service Service,
	timeout time.Duration,
	pollInterval time.Duration,
) (AnyStatus, error) {
	if timeout <= 0 {
		timeout = 180 * time.Second
	}
	if pollInterval <= 0 {
		pollInterval = 2 * time.Second
	}

	deadline := time.Now().Add(timeout)
	// One poll may itself repeat a 503 and wait for Retry-After, so every poll
	// runs under the wait deadline, not only under the caller's ctx.
	pollCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	var lastUnavailable error
	timedOut := func() error {
		if lastUnavailable != nil {
			return fmt.Errorf("%w (last status read: %v)", ErrTimeout, lastUnavailable)
		}
		return ErrTimeout
	}

	for {
		pause := pollInterval
		st, err := c.pollStatus(pollCtx, service, taskID)
		switch {
		case err == nil:
			if st.getStatus().IsTerminal() {
				return st, nil
			}
			lastUnavailable = nil
		case ctx.Err() == nil && pollCtx.Err() != nil:
			// Our own deadline cut the poll short, not the caller's ctx.
			return nil, timedOut()
		case errors.Is(err, ErrUnavailable) && ctx.Err() == nil:
			// The status read failed, the task did not: keep polling until
			// the caller's own deadline instead of giving the task up.
			var apiErr *Error
			if errors.As(err, &apiErr) && apiErr.RetryAfter > pause {
				pause = apiErr.RetryAfter
			}
			lastUnavailable = err
		default:
			return nil, err
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, timedOut()
		}
		if pause > remaining {
			pause = remaining
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pause):
		}
	}
}

func (c *Client) pollStatus(ctx context.Context, service Service, taskID string) (AnyStatus, error) {
	switch service {
	case ServicePush:
		return c.GetPushStatus(ctx, taskID)
	case ServiceEmail:
		return c.GetEmailStatus(ctx, taskID)
	case ServiceIntegrity:
		return c.GetIntegrityStatus(ctx, taskID)
	case ServiceRecaptcha:
		return c.GetRecaptchaMobileStatus(ctx, taskID)
	case ServiceVoIP:
		return c.GetVoIPStatus(ctx, taskID)
	case ServiceAttestation:
		return c.GetAttestationStatus(ctx, taskID)
	default:
		return nil, &Error{Code: "INVALID_PARAM", Message: "unknown service: " + string(service)}
	}
}

// WaitForPush polls /push/getPushes until a notification arrives or reception
// ends, the deadline elapses, or ctx is canceled.
//
// timeout 0 → 90s; pollInterval 0 → 2s.
//
// It returns as soon as there is something to read, so a caller waiting for a
// verification code gets it without waiting out the whole window. It returns
// just as readily when nothing can arrive any more -- reception ended, or the
// task has no reception -- instead of polling to the deadline for an answer
// that cannot change.
//
// On timeout, while reception is still open and empty, returns an error
// matching ErrTimeout (use errors.Is). A temporary HTTP 503 does not end the
// wait: polling continues until the deadline, as in [Client.WaitForResult].
//
// What arrives is the body as the transport delivered it: readable only if the
// token was registered without a secret; otherwise the ciphertext sits in
// Payload["p"] and is yours to decrypt. See [Client.GetPushes].
func (c *Client) WaitForPush(
	ctx context.Context,
	taskID string,
	timeout time.Duration,
	pollInterval time.Duration,
) (*PushListResponse, error) {
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	if pollInterval <= 0 {
		pollInterval = 2 * time.Second
	}

	deadline := time.Now().Add(timeout)
	// One poll may itself repeat a 503 and wait for Retry-After, so every poll
	// runs under the wait deadline, not only under the caller's ctx.
	pollCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	var lastUnavailable error
	timedOut := func() error {
		if lastUnavailable != nil {
			return fmt.Errorf("%w (last read: %v)", ErrTimeout, lastUnavailable)
		}
		return ErrTimeout
	}

	for {
		pause := pollInterval
		received, err := c.GetPushes(pollCtx, taskID)
		switch {
		case err == nil:
			// Something to read, or nothing more can come: either way, done.
			if len(received.Pushes) > 0 || received.Finished() || !received.Listened() {
				return received, nil
			}
			lastUnavailable = nil
		case ctx.Err() == nil && pollCtx.Err() != nil:
			// Our own deadline cut the poll short, not the caller's ctx.
			return nil, timedOut()
		case errors.Is(err, ErrUnavailable) && ctx.Err() == nil:
			// The read failed, the task did not: keep polling until the
			// caller's own deadline instead of giving the task up.
			var apiErr *Error
			if errors.As(err, &apiErr) && apiErr.RetryAfter > pause {
				pause = apiErr.RetryAfter
			}
			lastUnavailable = err
		default:
			return nil, err
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, timedOut()
		}
		if pause > remaining {
			pause = remaining
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pause):
		}
	}
}
