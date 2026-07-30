// Package httperr centralises the mapping from UniRate client errors to
// an HTTP status code and a JSON-serialisable error body. All three
// framework adapters (gin, echo, fiber) share this logic so error mapping
// stays identical across them.
package httperr

import (
	"errors"
	"net/http"

	unirate "github.com/UniRate-API/unirate-go-web/internal/unirate"
)

// Body is the JSON error envelope returned to clients.
type Body struct {
	Error  string `json:"error"`
	Status int    `json:"status"`
}

// Map inspects a UniRate client error and returns the HTTP status code and
// the JSON body to emit. It never returns a zero status: unclassified
// errors map to 500.
//
// The mapping follows the canonical spec:
//
//	400 -> ErrInvalidDate      "Invalid request parameters"
//	401 -> ErrAuthentication   "Missing or invalid API key"
//	403 -> APIError(403)       "Endpoint requires a Pro subscription"
//	404 -> ErrInvalidCurrency  "Currency not found or no data available"
//	429 -> ErrRateLimit        "Rate limit exceeded"
//	503 -> APIError(503)       "Service unavailable"
//	other APIError             pass through its status
//	network / unknown          500 "Internal server error"
func Map(err error) (int, Body) {
	switch {
	case errors.Is(err, unirate.ErrInvalidDate):
		return http.StatusBadRequest, Body{Error: "Invalid request parameters", Status: http.StatusBadRequest}
	case errors.Is(err, unirate.ErrAuthentication):
		return http.StatusUnauthorized, Body{Error: "Missing or invalid API key", Status: http.StatusUnauthorized}
	case errors.Is(err, unirate.ErrInvalidCurrency):
		return http.StatusNotFound, Body{Error: "Currency not found or no data available", Status: http.StatusNotFound}
	case errors.Is(err, unirate.ErrRateLimit):
		return http.StatusTooManyRequests, Body{Error: "Rate limit exceeded", Status: http.StatusTooManyRequests}
	}

	var apiErr *unirate.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusForbidden:
			return http.StatusForbidden, Body{Error: "Endpoint requires a Pro subscription", Status: http.StatusForbidden}
		case http.StatusServiceUnavailable:
			return http.StatusServiceUnavailable, Body{Error: "Service unavailable", Status: http.StatusServiceUnavailable}
		default:
			msg := apiErr.Body
			if msg == "" {
				msg = "Upstream API error"
			}
			return apiErr.StatusCode, Body{Error: msg, Status: apiErr.StatusCode}
		}
	}

	// Network / transport / decode / unknown.
	return http.StatusInternalServerError, Body{Error: "Internal server error", Status: http.StatusInternalServerError}
}
