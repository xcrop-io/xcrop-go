package xcrop

import (
	"errors"
	"fmt"
	"time"
)

// APIError represents an error returned by the XCROP API.
type APIError struct {
	// StatusCode is the HTTP status code.
	StatusCode int
	// Message is the human-readable error message.
	Message string
	// Code is the machine-readable error code (e.g., "RATE_LIMITED", "NOT_FOUND").
	Code string
	// Reason is the machine-readable detail some 404s carry: "suspended",
	// "deactivated" or "not_found" (with USER_SUSPENDED / USER_UNAVAILABLE / NOT_FOUND).
	Reason string
	// XReason is X's own wording on NOT_FOUND / X_REFUSED write errors (the body field x_reason).
	XReason string
	// RetryAfter is the duration from the Retry-After header (429 responses only).
	RetryAfter time.Duration
}

// Error codes the API returns in the "code" field of an error body.
const (
	// ErrCodeNotFound: the tweet, user, list or community does not exist (404).
	ErrCodeNotFound = "NOT_FOUND"
	// ErrCodeUserSuspended: the account is suspended (404, Reason "suspended").
	ErrCodeUserSuspended = "USER_SUSPENDED"
	// ErrCodeUserUnavailable: the account is deactivated or restricted (404; see Reason).
	ErrCodeUserUnavailable = "USER_UNAVAILABLE"
	// ErrCodeBadCommunityID: the community id is not numeric (400).
	ErrCodeBadCommunityID = "BAD_COMMUNITY_ID"
	// ErrCodeBadTimeWindow: invalid since/until, or since after until (400).
	ErrCodeBadTimeWindow = "BAD_TIME_WINDOW"
	// ErrCodeBadUserID: invalid numeric user id in id:<digits> or user_id (400).
	ErrCodeBadUserID = "BAD_USER_ID"
	// ErrCodeBadSort: unsupported sort value (400).
	ErrCodeBadSort = "BAD_SORT"
	// ErrCodeXRefused: X refused the write (400); see APIError.XReason.
	ErrCodeXRefused = "X_REFUSED"
	// ErrCodeDMNotAllowed: the recipient's DM settings refuse this account (403).
	ErrCodeDMNotAllowed = "DM_NOT_ALLOWED"
	// ErrCodeNoXAccount: no X account connected, call Account.Connect first (403).
	ErrCodeNoXAccount = "NO_X_ACCOUNT"
	// ErrCodePermissionDenied: the API key has no write permission (403).
	ErrCodePermissionDenied = "PERMISSION_DENIED"
	// ErrCodePlanUpgradeRequired: the Write API needs a paid plan (403).
	ErrCodePlanUpgradeRequired = "PLAN_UPGRADE_REQUIRED"
	// ErrCodeSessionExpired: the connected X session expired, reconnect the account (401).
	ErrCodeSessionExpired = "SESSION_EXPIRED"
	// ErrCodeInternalError: unexpected server error (500).
	ErrCodeInternalError = "INTERNAL_ERROR"
)

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("xcrop: %s (code=%s, status=%d)", e.Message, e.Code, e.StatusCode)
	}
	return fmt.Sprintf("xcrop: %s (status=%d)", e.Message, e.StatusCode)
}

// IsNotFound reports whether the error is a 404 Not Found.
func IsNotFound(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == 404
	}
	return false
}

// HasCode reports whether err is an *APIError carrying the given error code
// (see the ErrCode constants).
func HasCode(err error, code string) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == code
	}
	return false
}

// IsUserSuspended reports whether the error says the account is suspended (code USER_SUSPENDED).
func IsUserSuspended(err error) bool { return HasCode(err, ErrCodeUserSuspended) }

// IsUserUnavailable reports whether the error says the account is deactivated or
// restricted (code USER_UNAVAILABLE). Use IsUserSuspended for suspended accounts.
func IsUserUnavailable(err error) bool { return HasCode(err, ErrCodeUserUnavailable) }

// IsRateLimited reports whether the error is a 429 Too Many Requests.
func IsRateLimited(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == 429
	}
	return false
}

// IsUnauthorized reports whether the error is a 401 Unauthorized.
func IsUnauthorized(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == 401
	}
	return false
}

// IsForbidden reports whether the error is a 403 Forbidden.
func IsForbidden(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == 403
	}
	return false
}

// IsServerError reports whether the error is a 5xx server error.
func IsServerError(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode >= 500 && apiErr.StatusCode < 600
	}
	return false
}
