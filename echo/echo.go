// Package unirateecho exposes the UniRate API as a set of Echo HTTP handlers.
//
// Register wires four routes onto an *echo.Echo (or any echo.Group), each
// backed by a *unirate.Client:
//
//	/rate?from=USD&to=EUR
//	/convert?from=USD&to=EUR&amount=100
//	/currencies
//	/vat?country=DE   (country optional; omit for all countries)
//
// UniRate client errors are mapped to appropriate HTTP status codes and a
// JSON error body of the form {"error": "...", "status": <code>}.
package unirateecho

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/UniRate-API/unirate-go-web/internal/httperr"
	"github.com/UniRate-API/unirate-go-web/internal/params"
	unirate "github.com/UniRate-API/unirate-go-web/internal/unirate"
)

// Client is the UniRate client type this adapter wraps.
type Client = unirate.Client

// Option configures a Client (alias of the underlying client's Option).
type Option = unirate.Option

// New constructs a UniRate Client for use with Register. Thin re-export of
// the underlying client's constructor so callers need only import this package.
func New(apiKey string, opts ...Option) *Client {
	return unirate.New(apiKey, opts...)
}

// WithTimeout, WithHTTPClient and WithBaseURL are re-exported client options.
var (
	WithTimeout    = unirate.WithTimeout
	WithHTTPClient = unirate.WithHTTPClient
	WithBaseURL    = unirate.WithBaseURL
)

// Router is the minimal Echo routing surface Register needs. Both *echo.Echo
// and *echo.Group satisfy it.
type Router interface {
	GET(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) *echo.Route
}

// Register attaches the UniRate routes to e using client.
func Register(e Router, client *Client) {
	e.GET("/rate", RateHandler(client))
	e.GET("/convert", ConvertHandler(client))
	e.GET("/currencies", CurrenciesHandler(client))
	e.GET("/vat", VATHandler(client))
}

// RateHandler returns the /rate handler.
func RateHandler(client *Client) echo.HandlerFunc {
	return func(c echo.Context) error {
		from, to, err := params.Rate(c.QueryParam("from"), c.QueryParam("to"))
		if err != nil {
			return c.JSON(http.StatusBadRequest, httperr.Body{Error: "query parameter 'to' is required", Status: http.StatusBadRequest})
		}
		v, err := client.GetRate(c.Request().Context(), from, to)
		if err != nil {
			status, body := httperr.Map(err)
			return c.JSON(status, body)
		}
		return c.JSON(http.StatusOK, map[string]any{"from": from, "to": to, "rate": v})
	}
}

// ConvertHandler returns the /convert handler.
func ConvertHandler(client *Client) echo.HandlerFunc {
	return func(c echo.Context) error {
		from, to, amount, err := params.Convert(c.QueryParam("from"), c.QueryParam("to"), c.QueryParam("amount"))
		if err != nil {
			msg := "query parameter 'to' is required"
			if err == params.ErrInvalidAmount {
				msg = "query parameter 'amount' must be a number"
			}
			return c.JSON(http.StatusBadRequest, httperr.Body{Error: msg, Status: http.StatusBadRequest})
		}
		v, err := client.Convert(c.Request().Context(), amount, from, to)
		if err != nil {
			status, body := httperr.Map(err)
			return c.JSON(status, body)
		}
		return c.JSON(http.StatusOK, map[string]any{"from": from, "to": to, "amount": amount, "result": v})
	}
}

// CurrenciesHandler returns the /currencies handler.
func CurrenciesHandler(client *Client) echo.HandlerFunc {
	return func(c echo.Context) error {
		codes, err := client.GetSupportedCurrencies(c.Request().Context())
		if err != nil {
			status, body := httperr.Map(err)
			return c.JSON(status, body)
		}
		return c.JSON(http.StatusOK, map[string]any{"currencies": codes})
	}
}

// VATHandler returns the /vat handler.
func VATHandler(client *Client) echo.HandlerFunc {
	return func(c echo.Context) error {
		country := params.VAT(c.QueryParam("country"))
		if country == "" {
			resp, err := client.GetVATRates(c.Request().Context())
			if err != nil {
				status, body := httperr.Map(err)
				return c.JSON(status, body)
			}
			return c.JSON(http.StatusOK, resp)
		}
		resp, err := client.GetVATRate(c.Request().Context(), country)
		if err != nil {
			status, body := httperr.Map(err)
			return c.JSON(status, body)
		}
		return c.JSON(http.StatusOK, resp)
	}
}
