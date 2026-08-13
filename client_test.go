package flip

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func testHTTPClient(h http.Handler) *http.Client {
	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Result(), nil
	})}
}

func TestGeneralBalanceTransportAndAuth(t *testing.T) {
	var gotAuth, gotAccept string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v2/general/balance" {
			t.Fatalf("request = %s %s", r.Method, r.URL.String())
		}
		gotAuth, gotAccept = r.Header.Get("Authorization"), r.Header.Get("Accept")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"balance":49656053}`))
	})
	c, err := NewClient("user", "pass", WithBaseURL("https://test.invalid"), WithHTTPClient(testHTTPClient(h)))
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.General.Balance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Balance != 49656053 || gotAuth != "Basic dXNlcjpwYXNz" || gotAccept != "application/json; charset=UTF-8" {
		t.Fatalf("got %#v auth=%q accept=%q", got, gotAuth, gotAccept)
	}
}

func TestTypedAPIError(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"code":"VALIDATION_ERROR","errors":[{"attribute":"code","code":1033,"message":"Invalid bank code"}]}`))
	})
	c, _ := NewClient("u", "p", WithBaseURL("https://test.invalid"), WithHTTPClient(testHTTPClient(h)))
	_, err := c.General.Banks(context.Background(), &BankListOptions{Code: ptr("bad")})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 || apiErr.Code != "VALIDATION_ERROR" || len(apiErr.Errors) != 1 {
		t.Fatalf("error = %#v", err)
	}
}

func TestContextCancellation(t *testing.T) {
	hc := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) { return nil, r.Context().Err() })}
	c, _ := NewClient("u", "p", WithBaseURL("https://test.invalid"), WithHTTPClient(hc))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := c.General.Maintenance(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v", err)
	}
}

func TestProductionBaseURLs(t *testing.T) {
	c, err := NewClient("u", "p", WithProduction())
	if err != nil {
		t.Fatal(err)
	}
	if got := c.baseURL.String(); got != "https://bigflip.id/api" {
		t.Fatalf("production base URL = %q", got)
	}
	if got := c.kycBaseURL.String(); got != ProductionKYCBaseURL {
		t.Fatalf("production KYC base URL = %q", got)
	}
}

func ptr[T any](v T) *T { return &v }
