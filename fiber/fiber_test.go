package uniratefiber

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	unirate "github.com/UniRate-API/unirate-go-web/internal/unirate"
)

func mockUpstream(t *testing.T, h http.HandlerFunc) (*httptest.Server, *unirate.Client) {
	t.Helper()
	srv := httptest.NewServer(h)
	client := unirate.New("test-key", unirate.WithBaseURL(srv.URL), unirate.WithHTTPClient(srv.Client()))
	return srv, client
}

func newApp(client *unirate.Client) *fiber.App {
	app := fiber.New()
	Register(app, client)
	return app
}

// do runs a request through Fiber's in-memory test harness and returns the
// response plus the fully-read body bytes.
func do(t *testing.T, app *fiber.App, target string) (*http.Response, []byte) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	_ = resp.Body.Close()
	return resp, b
}

func TestRateOK(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("from") != "USD" || q.Get("to") != "EUR" {
			t.Errorf("upstream query = %v", q)
		}
		_, _ = w.Write([]byte(`{"rate":"0.92"}`))
	})
	defer srv.Close()

	resp, b := do(t, newApp(client), "/rate?from=usd&to=eur")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body=%s", resp.StatusCode, b)
	}
	var body struct {
		From, To string
		Rate     float64
	}
	_ = json.Unmarshal(b, &body)
	if body.From != "USD" || body.To != "EUR" || body.Rate != 0.92 {
		t.Errorf("body = %+v", body)
	}
}

func TestRateMissingTo(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("upstream should not be hit when 'to' is missing")
	})
	defer srv.Close()

	resp, _ := do(t, newApp(client), "/rate?from=usd")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestConvertOK(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("amount") != "100" {
			t.Errorf("amount = %q", r.URL.Query().Get("amount"))
		}
		_, _ = w.Write([]byte(`{"result":"92.5"}`))
	})
	defer srv.Close()

	resp, b := do(t, newApp(client), "/convert?from=USD&to=EUR&amount=100")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body=%s", resp.StatusCode, b)
	}
	var body struct {
		Result float64
		Amount float64
	}
	_ = json.Unmarshal(b, &body)
	if body.Result != 92.5 || body.Amount != 100 {
		t.Errorf("body = %+v", body)
	}
}

func TestConvertBadAmount(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("upstream should not be hit with a bad amount")
	})
	defer srv.Close()

	resp, _ := do(t, newApp(client), "/convert?to=EUR&amount=abc")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestCurrenciesOK(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"currencies":["USD","EUR","GBP"]}`))
	})
	defer srv.Close()

	resp, b := do(t, newApp(client), "/currencies")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var body struct{ Currencies []string }
	_ = json.Unmarshal(b, &body)
	if len(body.Currencies) != 3 {
		t.Errorf("body = %+v", body)
	}
}

func TestVATCountryOK(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("country") != "DE" {
			t.Errorf("country = %q", r.URL.Query().Get("country"))
		}
		_, _ = w.Write([]byte(`{"country":"DE","vat_data":{"country_code":"DE","country_name":"Germany","vat_rate":19.0}}`))
	})
	defer srv.Close()

	resp, b := do(t, newApp(client), "/vat?country=de")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var body unirate.VATCountryResponse
	_ = json.Unmarshal(b, &body)
	if body.Country != "DE" || body.VATData.VATRate != 19.0 {
		t.Errorf("body = %+v", body)
	}
}

func TestVATAllOK(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"total_countries":1,"vat_rates":{"DE":{"country_code":"DE","country_name":"Germany","vat_rate":19.0}}}`))
	})
	defer srv.Close()

	resp, b := do(t, newApp(client), "/vat")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var body unirate.VATRatesResponse
	_ = json.Unmarshal(b, &body)
	if body.TotalCountries != 1 {
		t.Errorf("body = %+v", body)
	}
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		upstream   int
		wantStatus int
	}{
		{"auth", http.StatusUnauthorized, http.StatusUnauthorized},
		{"notfound", http.StatusNotFound, http.StatusNotFound},
		{"ratelimit", http.StatusTooManyRequests, http.StatusTooManyRequests},
		{"prohibited", http.StatusForbidden, http.StatusForbidden},
		{"unavailable", http.StatusServiceUnavailable, http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.upstream)
			})
			defer srv.Close()

			resp, b := do(t, newApp(client), "/rate?from=USD&to=EUR")
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			var body struct {
				Error  string
				Status int
			}
			if err := json.Unmarshal(b, &body); err != nil {
				t.Fatalf("body not JSON: %s", b)
			}
			if body.Error == "" || body.Status != tc.wantStatus {
				t.Errorf("error body = %+v", body)
			}
		})
	}
}
