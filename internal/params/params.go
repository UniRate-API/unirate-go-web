// Package params holds the shared query-parameter parsing used by all three
// framework adapters, so request handling stays identical across gin, echo,
// and fiber.
package params

import (
	"errors"
	"strconv"
	"strings"
)

// ErrMissingParam is returned when a required query parameter is absent.
var ErrMissingParam = errors.New("missing required query parameter")

// ErrInvalidAmount is returned when the amount query parameter is not a
// parseable number.
var ErrInvalidAmount = errors.New("invalid amount parameter")

// DefaultFrom is the base currency used when `from` is omitted, matching the
// client default in the canonical spec.
const DefaultFrom = "USD"

// Rate parses parameters for the /rate route: from (default USD) and to
// (required). Returned codes are uppercased.
func Rate(from, to string) (fromCode, toCode string, err error) {
	from = normalize(from)
	to = normalize(to)
	if from == "" {
		from = DefaultFrom
	}
	if to == "" {
		return "", "", ErrMissingParam
	}
	return from, to, nil
}

// Convert parses parameters for the /convert route: from (default USD), to
// (required), amount (default 1).
func Convert(from, to, amount string) (fromCode, toCode string, amt float64, err error) {
	from = normalize(from)
	to = normalize(to)
	if from == "" {
		from = DefaultFrom
	}
	if to == "" {
		return "", "", 0, ErrMissingParam
	}
	amt = 1
	if strings.TrimSpace(amount) != "" {
		v, perr := strconv.ParseFloat(strings.TrimSpace(amount), 64)
		if perr != nil {
			return "", "", 0, ErrInvalidAmount
		}
		amt = v
	}
	return from, to, amt, nil
}

// VAT parses the optional country parameter for the /vat route. An empty
// return means "all countries".
func VAT(country string) string {
	return normalize(country)
}

func normalize(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}
