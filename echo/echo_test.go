package unirateecho

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	unirate "github.com/UniRate-API/unirate-go-web/internal/unirate"
)

func mockUpstream(t *testing.T, h http.HandlerFunc) (*httptest.Server, *unirate.Client) {
	t.Helper()
	srv := httptest.NewServer(h)
	client := unirate.New("test-key", unirate.WithBaseURL(srv.URL), unirate.WithHTTPClient(srv.Client()))
	return srv, client
}

func newEcho(client *unirate.Client) *echo.Echo {
	e := echo.New()
	Register(e, client)
	return e
}

func do(t *testing.T, e *echo.Echo, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	return w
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

	w := do(t, newEcho(client), "/rate?from=usd&to=eur")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	var body struct {
		From, To string
		Rate     float64
	}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.From != "USD" || body.To != "EUR" || body.Rate != 0.92 {
		t.Errorf("body = %+v", body)
	}
}

func TestRateMissingTo(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("upstream should not be hit when 'to' is missing")
	})
	defer srv.Close()

	w := do(t, newEcho(client), "/rate?from=usd")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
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

	w := do(t, newEcho(client), "/convert?from=USD&to=EUR&amount=100")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Result float64
		Amount float64
	}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Result != 92.5 || body.Amount != 100 {
		t.Errorf("body = %+v", body)
	}
}

func TestConvertBadAmount(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("upstream should not be hit with a bad amount")
	})
	defer srv.Close()

	w := do(t, newEcho(client), "/convert?to=EUR&amount=abc")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestCurrenciesOK(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"currencies":["USD","EUR","GBP"]}`))
	})
	defer srv.Close()

	w := do(t, newEcho(client), "/currencies")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var body struct{ Currencies []string }
	_ = json.Unmarshal(w.Body.Bytes(), &body)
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

	w := do(t, newEcho(client), "/vat?country=de")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var body unirate.VATCountryResponse
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Country != "DE" || body.VATData.VATRate != 19.0 {
		t.Errorf("body = %+v", body)
	}
}

func TestVATAllOK(t *testing.T) {
	srv, client := mockUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"total_countries":1,"vat_rates":{"DE":{"country_code":"DE","country_name":"Germany","vat_rate":19.0}}}`))
	})
	defer srv.Close()

	w := do(t, newEcho(client), "/vat")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var body unirate.VATRatesResponse
	_ = json.Unmarshal(w.Body.Bytes(), &body)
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

			w := do(t, newEcho(client), "/rate?from=USD&to=EUR")
			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tc.wantStatus)
			}
			var body struct {
				Error  string
				Status int
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("body not JSON: %s", w.Body.String())
			}
			if body.Error == "" || body.Status != tc.wantStatus {
				t.Errorf("error body = %+v", body)
			}
		})
	}
}
