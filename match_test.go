package wise

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/samber/oops"
)

var errDialRefused = errors.New("dial tcp: connection refused")

// wrapped builds the chain a real consumer receives: the typed error under
// two SDK-style oops context layers and one caller %w layer.
func wrapped(err error) error {
	return fmt.Errorf("sync: %w", oops.Wrapf(oops.Wrapf(err, "list statements"), "refresh balance"))
}

func newSCAHeaders() http.Header {
	headers := http.Header{}
	headers.Set(HeaderTwoFAApprovalResult, "verification_required")
	headers.Set(HeaderTwoFAApproval, "ott-value")

	return headers
}

func TestTypedErrorsUnwrapToAPIError(t *testing.T) {
	t.Parallel()

	const envelope = `{"errors":[{"code":"%s","message":"wire message"}]}`

	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{
			name: "rate limit",
			err: newAPIError(
				http.StatusTooManyRequests,
				fmt.Sprintf(envelope, "rate_limit_exceeded"),
				nil,
				3*time.Second,
				"ip",
			),
			wantStatus: http.StatusTooManyRequests,
		},
		{
			name: "auth",
			err: newAPIError(
				http.StatusUnauthorized,
				fmt.Sprintf(envelope, "unauthorized"),
				nil,
				0,
				"",
			),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "SCA challenge",
			err:        newAPIError(http.StatusForbidden, "", newSCAHeaders(), 0, ""),
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "not found",
			err:        newAPIError(http.StatusNotFound, "", nil, 0, ""),
			wantStatus: http.StatusNotFound,
		},
		{
			name: "bad request",
			err: newAPIError(
				http.StatusBadRequest,
				fmt.Sprintf(envelope, "not.valid"),
				nil,
				0,
				"",
			),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "server error",
			err:        newAPIError(http.StatusBadGateway, "", nil, 0, ""),
			wantStatus: http.StatusBadGateway,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			apiErr, ok := errors.AsType[*APIError](wrapped(tt.err))
			if !ok {
				t.Fatalf("AsType[*APIError] = false through the wrap chain, want true")
			}

			if apiErr.StatusCode != tt.wantStatus {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, tt.wantStatus)
			}
		})
	}
}

// matcherFixtures are the typed errors the package-level matchers are pinned
// against, one per class the retry decision distinguishes.
type matcherFixtures struct {
	rateLimited  error
	badRequest   error
	notFound     error
	serverErr    error
	unauthorized error
}

func newMatcherFixtures() matcherFixtures {
	return matcherFixtures{
		rateLimited: newAPIError(
			http.StatusTooManyRequests,
			`{"errors":[{"code":"rate_limit_exceeded","message":"slow down"}]}`,
			nil,
			7*time.Second,
			"ip",
		),
		badRequest: newAPIError(
			http.StatusBadRequest,
			`{"errors":[{"code":"not.valid","message":"bad"},{"code":"missing_value","message":"gone"}]}`,
			nil,
			0,
			"",
		),
		notFound:     newAPIError(http.StatusNotFound, "", nil, 0, ""),
		serverErr:    newAPIError(http.StatusServiceUnavailable, "", nil, 0, ""),
		unauthorized: newAPIError(http.StatusUnauthorized, "", nil, 0, ""),
	}
}

func TestPackageHasCode(t *testing.T) {
	t.Parallel()

	fixtures := newMatcherFixtures()

	if !HasCode(wrapped(fixtures.badRequest), WiseErrorCodeMissingValue) {
		t.Errorf("HasCode(missing_value, uncurated, second entry) = false, want true")
	}

	if HasCode(wrapped(fixtures.badRequest), WiseErrorCodeSystemError) {
		t.Errorf("HasCode(system_error) = true, want false")
	}

	if HasCode(wrapped(errDialRefused), WiseErrorCodeNotValid) {
		t.Errorf("HasCode on a non-Wise error = true, want false")
	}

	if HasCode(nil, WiseErrorCodeNotValid) {
		t.Errorf("HasCode(nil) = true, want false")
	}
}

func TestPackageCode(t *testing.T) {
	t.Parallel()

	fixtures := newMatcherFixtures()

	code, ok := Code(wrapped(fixtures.badRequest))
	if !ok || code != WiseErrorCodeNotValid {
		t.Errorf(
			"Code() = %q, %t; want %q, true (first entry, wire order)",
			code,
			ok,
			WiseErrorCodeNotValid,
		)
	}

	if code, ok := Code(wrapped(fixtures.notFound)); ok || code != "" {
		t.Errorf("Code(empty body) = %q, %t; want \"\", false", code, ok)
	}

	if _, ok := Code(wrapped(errDialRefused)); ok {
		t.Errorf("Code(non-Wise error) ok = true, want false")
	}
}

func TestPackageIsNotFound(t *testing.T) {
	t.Parallel()

	fixtures := newMatcherFixtures()

	if !IsNotFound(wrapped(fixtures.notFound)) {
		t.Errorf("IsNotFound(404 with empty body) = false, want true")
	}

	if errors.Is(fixtures.notFound, ErrResourceNotFound) {
		t.Errorf(
			"the sentinel matched an empty body; the doc claim that it needs the code is wrong",
		)
	}

	if IsNotFound(wrapped(fixtures.badRequest)) || IsNotFound(wrapped(errDialRefused)) ||
		IsNotFound(nil) {
		t.Errorf("IsNotFound matched a non-404, want false")
	}
}

func TestPackageIsRetryable(t *testing.T) {
	t.Parallel()

	fixtures := newMatcherFixtures()

	for _, err := range []error{fixtures.rateLimited, fixtures.serverErr} {
		if !IsRetryable(wrapped(err)) {
			t.Errorf("IsRetryable(%T) = false, want true", err)
		}
	}

	for _, err := range []error{fixtures.badRequest, fixtures.notFound, fixtures.unauthorized} {
		if IsRetryable(wrapped(err)) {
			t.Errorf("IsRetryable(%T) = true, want false", err)
		}
	}

	if !IsRetryable(errDialRefused) {
		t.Errorf("IsRetryable(network error) = false, want true (transient, like the README table)")
	}
}

func TestPackageRetryAfter(t *testing.T) {
	t.Parallel()

	fixtures := newMatcherFixtures()

	delay, ok := RetryAfter(wrapped(fixtures.rateLimited))
	if !ok || delay != 7*time.Second {
		t.Errorf("RetryAfter(rate limit) = %v, %t; want 7s, true", delay, ok)
	}

	if _, ok := RetryAfter(wrapped(fixtures.serverErr)); ok {
		t.Errorf("RetryAfter(server error) ok = true, want false")
	}

	if _, ok := RetryAfter(nil); ok {
		t.Errorf("RetryAfter(nil) ok = true, want false")
	}
}
