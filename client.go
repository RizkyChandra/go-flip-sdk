// Package flip provides a dependency-free client for the Flip for Business API.
package flip

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	SandboxBaseURL       = "https://bigflip.id/big_sandbox_api"
	ProductionBaseURL    = "https://bigflip.id/api"
	SandboxKYCBaseURL    = "https://api.flip.id/kyc-sandbox/api/v1"
	ProductionKYCBaseURL = "https://api.flip.id/kyc/api/v1"
)

// Client is a Flip API client. Its service fields group related endpoints.
type Client struct {
	httpClient                           *http.Client
	username, password                   string
	baseURL, kycBaseURL, staticVABaseURL *url.URL
	General                              *GeneralService
	Disbursements                        *DisbursementService
	Agents                               *AgentService
	KYC                                  *KYCService
	PaymentsV2                           *PaymentV2Service
	PaymentsV3                           *PaymentV3Service
	Settlements                          *SettlementService
	StaticVA                             *StaticVAService
}

// Option configures a Client.
type Option func(*clientConfig) error
type clientConfig struct {
	httpClient                           *http.Client
	baseURL, kycBaseURL, staticVABaseURL string
}

// WithHTTPClient uses hc for all requests. A nil client is rejected.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *clientConfig) error {
		if hc == nil {
			return fmt.Errorf("flip: nil HTTP client")
		}
		c.httpClient = hc
		return nil
	}
}

// WithBaseURL overrides the main API base URL.
func WithBaseURL(v string) Option { return func(c *clientConfig) error { c.baseURL = v; return nil } }

// WithKYCBaseURL overrides the Agent KYC API base URL.
func WithKYCBaseURL(v string) Option {
	return func(c *clientConfig) error { c.kycBaseURL = v; return nil }
}

// WithStaticVABaseURL overrides the Static VA API base URL. The specification only publishes a placeholder host, so callers must configure this before using StaticVA.
func WithStaticVABaseURL(v string) Option {
	return func(c *clientConfig) error { c.staticVABaseURL = v; return nil }
}

// WithProduction selects documented production URL patterns. Static VA still requires WithStaticVABaseURL.
func WithProduction() Option {
	return func(c *clientConfig) error {
		c.baseURL, c.kycBaseURL = ProductionBaseURL, ProductionKYCBaseURL
		return nil
	}
}

// WithSandbox selects the sandbox endpoints (the default).
func WithSandbox() Option {
	return func(c *clientConfig) error { c.baseURL, c.kycBaseURL = SandboxBaseURL, SandboxKYCBaseURL; return nil }
}

// NewClient constructs a client using HTTP Basic authentication.
func NewClient(username, password string, opts ...Option) (*Client, error) {
	cfg := clientConfig{httpClient: http.DefaultClient, baseURL: SandboxBaseURL, kycBaseURL: SandboxKYCBaseURL}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}
	parse := func(name, raw string, required bool) (*url.URL, error) {
		if raw == "" && !required {
			return nil, nil
		}
		u, err := url.Parse(raw)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("flip: invalid %s URL %q", name, raw)
		}
		u.Path = strings.TrimRight(u.Path, "/")
		return u, nil
	}
	b, err := parse("base", cfg.baseURL, true)
	if err != nil {
		return nil, err
	}
	k, err := parse("KYC base", cfg.kycBaseURL, true)
	if err != nil {
		return nil, err
	}
	s, err := parse("Static VA base", cfg.staticVABaseURL, false)
	if err != nil {
		return nil, err
	}
	c := &Client{httpClient: cfg.httpClient, username: username, password: password, baseURL: b, kycBaseURL: k, staticVABaseURL: s}
	c.General = &GeneralService{c}
	c.Disbursements = &DisbursementService{c}
	c.Agents = &AgentService{c}
	c.KYC = &KYCService{c}
	c.PaymentsV2 = &PaymentV2Service{c}
	c.PaymentsV3 = &PaymentV3Service{c}
	c.Settlements = &SettlementService{c}
	c.StaticVA = &StaticVAService{c}
	return c, nil
}

func (c *Client) do(ctx context.Context, base *url.URL, method, path string, query url.Values, contentType string, body io.Reader, headers http.Header, out any) error {
	if base == nil {
		return fmt.Errorf("flip: endpoint base URL is not configured")
	}
	u := *base
	rawPath := strings.TrimRight(base.EscapedPath(), "/") + "/" + strings.TrimLeft(path, "/")
	decodedPath, err := url.PathUnescape(rawPath)
	if err != nil {
		return fmt.Errorf("flip: invalid request path: %w", err)
	}
	u.Path, u.RawPath = decodedPath, rawPath
	u.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.username, c.password)
	accept := "application/json; charset=UTF-8"
	if base == c.kycBaseURL || base == c.staticVABaseURL || strings.Contains(path, "/pwf/") || strings.Contains(path, "settlement-report") {
		accept = "application/json"
	}
	req.Header.Set("Accept", accept)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, vv := range headers {
		for _, v := range vv {
			req.Header.Add(k, v)
		}
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return decodeAPIError(resp)
	}
	if out == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("flip: decode response: %w", err)
	}
	return nil
}

func jsonBody(v any) (io.Reader, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(b), nil
}
func formBody(v url.Values) io.Reader { return strings.NewReader(v.Encode()) }
func set(v url.Values, key string, p *string) {
	if p != nil {
		v.Set(key, *p)
	}
}
func setInt(v url.Values, key string, p *int) {
	if p != nil {
		v.Set(key, fmt.Sprint(*p))
	}
}
func escaped(v string) string { return url.PathEscape(v) }

// oneOrMany accepts both the array shape expected from list endpoints and the
// single-object shape shown in several FLIP.md list response examples.
type oneOrMany[T any] []T

func (o *oneOrMany[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("flip: empty list response")
	}
	if trimmed[0] == '[' {
		return json.Unmarshal(trimmed, (*[]T)(o))
	}
	var one T
	if err := json.Unmarshal(trimmed, &one); err != nil {
		return err
	}
	*o = oneOrMany[T]{one}
	return nil
}
