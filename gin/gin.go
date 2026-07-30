// Package unirategin exposes the UniRate API as a set of Gin HTTP handlers.
//
// Register wires four routes onto a *gin.Engine (or any gin.IRouter such as
// a route group), each backed by a *unirate.Client:
//
//	/rate?from=USD&to=EUR
//	/convert?from=USD&to=EUR&amount=100
//	/currencies
//	/vat?country=DE   (country optional; omit for all countries)
//
// UniRate client errors are mapped to appropriate HTTP status codes and a
// JSON error body of the form {"error": "...", "status": <code>}.
package unirategin

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/UniRate-API/unirate-go-web/internal/httperr"
	"github.com/UniRate-API/unirate-go-web/internal/params"
	unirate "github.com/UniRate-API/unirate-go-web/internal/unirate"
)

// Client is the UniRate client type this adapter wraps. It is an alias for
// the underlying UniRate Go client.
type Client = unirate.Client

// Option configures a Client (alias of the underlying client's Option).
type Option = unirate.Option

// New constructs a UniRate Client for use with Register / Handlers. It is a
// thin re-export of the underlying client's constructor so callers need only
// import this package.
//
//	client := unirategin.New(os.Getenv("UNIRATE_API_KEY"))
//	unirategin.Register(r, client)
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
// *gin.Engine or a *gin.RouterGroup — anything satisfying gin.IRouter.
func Register(r gin.IRouter, client *Client) {
	r.GET("/rate", rateHandler(client))
	r.GET("/convert", convertHandler(client))
	r.GET("/currencies", currenciesHandler(client))
	r.GET("/vat", vatHandler(client))
}

// Handlers returns the four route handlers without registering them, letting
// callers mount them under custom paths or middleware chains.
func Handlers(client *Client) (rate, convert, currencies, vat gin.HandlerFunc) {
	return rateHandler(client), convertHandler(client), currenciesHandler(client), vatHandler(client)
}

func rateHandler(client *Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		from, to, err := params.Rate(c.Query("from"), c.Query("to"))
		if err != nil {
			c.JSON(http.StatusBadRequest, httperr.Body{Error: "query parameter 'to' is required", Status: http.StatusBadRequest})
			return
		}
		v, err := client.GetRate(c.Request.Context(), from, to)
		if err != nil {
			status, body := httperr.Map(err)
			c.JSON(status, body)
			return
		}
		c.JSON(http.StatusOK, gin.H{"from": from, "to": to, "rate": v})
	}
}

func convertHandler(client *Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		from, to, amount, err := params.Convert(c.Query("from"), c.Query("to"), c.Query("amount"))
		if err != nil {
			msg := "query parameter 'to' is required"
			if err == params.ErrInvalidAmount {
				msg = "query parameter 'amount' must be a number"
			}
			c.JSON(http.StatusBadRequest, httperr.Body{Error: msg, Status: http.StatusBadRequest})
			return
		}
		v, err := client.Convert(c.Request.Context(), amount, from, to)
		if err != nil {
			status, body := httperr.Map(err)
			c.JSON(status, body)
			return
		}
		c.JSON(http.StatusOK, gin.H{"from": from, "to": to, "amount": amount, "result": v})
	}
}

func currenciesHandler(client *Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		codes, err := client.GetSupportedCurrencies(c.Request.Context())
		if err != nil {
			status, body := httperr.Map(err)
			c.JSON(status, body)
			return
		}
		c.JSON(http.StatusOK, gin.H{"currencies": codes})
	}
}

func vatHandler(client *Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		country := params.VAT(c.Query("country"))
		if country == "" {
			resp, err := client.GetVATRates(c.Request.Context())
			if err != nil {
				status, body := httperr.Map(err)
				c.JSON(status, body)
				return
			}
			c.JSON(http.StatusOK, resp)
			return
		}
		resp, err := client.GetVATRate(c.Request.Context(), country)
		if err != nil {
			status, body := httperr.Map(err)
			c.JSON(status, body)
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}
