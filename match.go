package wise

import (
	"errors"
	"time"
)

// Every typed error below embeds [APIError] and unwraps to it, so one
// extraction, errors.AsType[*APIError], reaches the status, headers and
// structured details of EVERY status class through any wrap chain (the SDK's
// oops layers, go-retry's exhaustion envelope, the caller's own %w wraps).
// The subtype stays the richer match: it alone carries RetryAfter or the SCA
// token.

func (e *RateLimitError) Unwrap() error    { return &e.APIError }
func (e *AuthError) Unwrap() error         { return &e.APIError }
func (e *SCAChallengeError) Unwrap() error { return &e.APIError }
func (e *NotFoundError) Unwrap() error     { return &e.APIError }
func (e *BadRequestError) Unwrap() error   { return &e.APIError }
func (e *ServerError) Unwrap() error       { return &e.APIError }

// HasCode reports whether err is a Wise API error whose structured envelope
// carries the given granular code. It is the chain-aware form of
// [APIError.HasCode]: no type extraction first, and it works for every
// status class (curated codes additionally match errors.Is against their
// Err* sentinel).
func HasCode(err error, code WiseErrorCode) bool {
	apiErr, ok := errors.AsType[*APIError](err)

	return ok && apiErr.HasCode(code)
}

// Code returns the first granular Wise code carried by err, in wire order,
// and whether err was a Wise API error with a decodable envelope at all.
// It is the open-enum read: switch on the result, handle unknown values
// explicitly, and use the second return to tell "Wise said no" from "the
// request never reached Wise".
func Code(err error) (WiseErrorCode, bool) {
	apiErr, ok := errors.AsType[*APIError](err)
	if !ok || len(apiErr.Details) == 0 {
		return "", false
	}

	return apiErr.Details[0].Code, true
}

// IsNotFound reports whether Wise answered that the addressed resource does
// not exist (HTTP 404, any body). It is the status-driven form of the
// curated ErrResourceNotFound sentinel, which needs the structured code in
// the body and therefore misses the 404s Wise answers with an empty or
// plain-text body.
func IsNotFound(err error) bool {
	_, ok := errors.AsType[*NotFoundError](err)

	return ok
}

// IsRetryable reports whether a failed request is worth sending again: rate
// limits and server errors are, every other Wise verdict is not, and an
// error that is not a Wise verdict at all (network failure, request
// construction) is treated as transient. This is the SDK's own retry
// decision, so a caller that re-dispatches on it behaves like the client's
// built-in retry loop.
func IsRetryable(err error) bool {
	if _, ok := errors.AsType[*RateLimitError](err); ok {
		return true
	}

	if _, ok := errors.AsType[*ServerError](err); ok {
		return true
	}

	_, isWiseVerdict := errors.AsType[*APIError](err)

	return !isWiseVerdict
}

// RetryAfter returns the wait Wise advised on a rate-limit verdict (the
// Retry-After header, falling back to one second when absent) and whether
// err carries one. A consumer retry loop should sleep at least that long
// before re-dispatching.
func RetryAfter(err error) (time.Duration, bool) {
	limited, ok := errors.AsType[*RateLimitError](err)
	if !ok {
		return 0, false
	}

	return limited.RetryAfter, true
}
