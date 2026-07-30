// Package uniratefiber exposes the UniRate API as a set of Fiber HTTP handlers.
//
// Register wires four routes onto a *fiber.App (or any fiber.Router such as
// a group), each backed by a *unirate.Client:
//
//	/rate?from=USD&to=EUR
//	/convert?from=USD&to=EUR&amount=100
//	/currencies
//	/vat?country=DE   (country optional; omit for all countries)
//
// UniRate client errors are mapped to appropriate HTTP status codes and a
// JSON error body of the form {"error": "...", "status": <code>}.
package uniratefiber

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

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

// Register attaches the UniRate routes to r using client. r may be a
// *fiber.App or any fiber.Router (e.g. an app.Group).
func Register(r fiber.Router, client *Client) {
	r.Get("/rate", RateHandler(client))
	r.Get("/convert", ConvertHandler(client))
	r.Get("/currencies", CurrenciesHandler(client))
	r.Get("/vat", VATHandler(client))
}

// RateHandler returns the /rate handler.
func RateHandler(client *Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		from, to, err := params.Rate(c.Query("from"), c.Query("to"))
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(httperr.Body{Error: "query parameter 'to' is required", Status: http.StatusBadRequest})
		}
		v, err := client.GetRate(c.UserContext(), from, to)
		if err != nil {
			status, body := httperr.Map(err)
			return c.Status(status).JSON(body)
		}
		return c.JSON(fiber.Map{"from": from, "to": to, "rate": v})
	}
}

// ConvertHandler returns the /convert handler.
func ConvertHandler(client *Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		from, to, amount, err := params.Convert(c.Query("from"), c.Query("to"), c.Query("amount"))
		if err != nil {
			msg := "query parameter 'to' is required"
			if err == params.ErrInvalidAmount {
				msg = "query parameter 'amount' must be a number"
			}
			return c.Status(http.StatusBadRequest).JSON(httperr.Body{Error: msg, Status: http.StatusBadRequest})
		}
		v, err := client.Convert(c.UserContext(), amount, from, to)
		if err != nil {
			status, body := httperr.Map(err)
			return c.Status(status).JSON(body)
		}
		return c.JSON(fiber.Map{"from": from, "to": to, "amount": amount, "result": v})
	}
}

// CurrenciesHandler returns the /currencies handler.
func CurrenciesHandler(client *Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		codes, err := client.GetSupportedCurrencies(c.UserContext())
		if err != nil {
			status, body := httperr.Map(err)
			return c.Status(status).JSON(body)
		}
		return c.JSON(fiber.Map{"currencies": codes})
	}
}

// VATHandler returns the /vat handler.
func VATHandler(client *Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		country := params.VAT(c.Query("country"))
		if country == "" {
			resp, err := client.GetVATRates(c.UserContext())
			if err != nil {
				status, body := httperr.Map(err)
				return c.Status(status).JSON(body)
			}
			return c.JSON(resp)
		}
		resp, err := client.GetVATRate(c.UserContext(), country)
		if err != nil {
			status, body := httperr.Map(err)
			return c.Status(status).JSON(body)
		}
		return c.JSON(resp)
	}
}
