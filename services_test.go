package flip

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestDisbursementCreateFormHeadersAndLargeID(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/root/v3/disbursement" {
			t.Fatalf("request = %s %s", r.Method, r.URL.String())
		}
		if r.Header.Get("idempotency-key") != "idem-1" || r.Header.Get("X-TIMESTAMP") != "2026-01-02T03:04:05Z" {
			t.Fatalf("headers = %v", r.Header)
		}
		if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Fatal(r.Header)
		}
		_ = r.ParseForm()
		if r.Form.Get("account_number") != "123 45" || r.Form.Get("remark") != "a&b" || r.Form.Has("recipient_city") {
			t.Fatalf("form = %v", r.Form)
		}
		_, _ = w.Write([]byte(`{"id":1234567890123456800,"amount":10000}`))
	})
	c, _ := NewClient("u", "p", WithBaseURL("https://test.invalid/root"), WithHTTPClient(testHTTPClient(h)))
	got, err := c.Disbursements.Create(context.Background(), CreateDisbursementRequest{AccountNumber: "123 45", BankCode: "bca", Amount: "10000", Remark: ptr("a&b"), IdempotencyKey: "idem-1", Timestamp: ptr("2026-01-02T03:04:05Z")})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID.String() != "1234567890123456800" {
		t.Fatalf("ID = %s", got.ID)
	}
}

func TestPathAndQueryEscaping(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/v2/agents/a%2Fb%20c" {
			t.Fatalf("path = %s", r.URL.EscapedPath())
		}
		_, _ = w.Write([]byte(`{"id":1}`))
	})
	c, _ := NewClient("u", "p", WithBaseURL("https://test.invalid"), WithHTTPClient(testHTTPClient(h)))
	if _, err := c.Agents.GetIdentity(context.Background(), "a/b c"); err != nil {
		t.Fatal(err)
	}
}

func TestPaymentV3JSONAndOptionalFalse(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v3/pwf/bill" || r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("request = %s %s %s", r.Method, r.URL.Path, r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Fatalf("Accept = %q", r.Header.Get("Accept"))
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["is_address_required"] != false {
			t.Fatalf("body = %#v", body)
		}
		if _, ok := body["redirect_url"]; ok {
			t.Fatalf("optional value sent: %#v", body)
		}
		_, _ = w.Write([]byte(`{"link_id":2502091430251230000}`))
	})
	c, _ := NewClient("u", "p", WithBaseURL("https://test.invalid"), WithHTTPClient(testHTTPClient(h)))
	got, err := c.PaymentsV3.CreateBill(context.Background(), CreateBillV3Request{Title: "T", Type: "SINGLE", IsAddressRequired: ptr(false)})
	if err != nil || got.LinkID.String() != "2502091430251230000" {
		t.Fatalf("got=%#v err=%v", got, err)
	}
}

func TestKYCMultipartAndSeparateBase(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "kyc.invalid" || r.URL.EscapedPath() != "/api/v1/users/agent%201/identities" || r.Header.Get("Request-ID") != "bigflip-id" || r.Header.Get("Accept") != "application/json" {
			t.Fatalf("request=%s headers=%v", r.URL, r.Header)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		f, fh, err := r.FormFile("image")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		b, _ := io.ReadAll(f)
		if fh.Filename != "id.jpg" || string(b) != "image-data" || r.FormValue("selfie") != "0" {
			t.Fatalf("multipart filename=%q body=%q form=%v", fh.Filename, b, r.MultipartForm.Value)
		}
		_, _ = w.Write([]byte(`{"image_url":"someurl.png"}`))
	})
	c, _ := NewClient("u", "p", WithKYCBaseURL("https://kyc.invalid/api/v1"), WithHTTPClient(testHTTPClient(h)))
	_, err := c.KYC.UploadIdentityImage(context.Background(), "agent 1", IdentityImageRequest{RequestID: "bigflip-id", UserType: "1", IdentityType: "1", Selfie: ptr(0), Image: Upload{Filename: "id.jpg", Reader: strings.NewReader("image-data")}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestStaticVABaseRequiredAndQuery(t *testing.T) {
	c, _ := NewClient("u", "p", WithHTTPClient(testHTTPClient(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))))
	if _, err := c.StaticVA.Get(context.Background(), GetStaticVAOptions{}); err == nil {
		t.Fatal("expected missing base error")
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "va.invalid" || r.URL.Path != "/payment-gateway/static-va" || r.URL.Query().Get("email") != "a+b@example.com" {
			t.Fatalf("URL=%s", r.URL)
		}
		_, _ = w.Write([]byte(`{"virtual_account_number":"8899"}`))
	})
	c, _ = NewClient("u", "p", WithStaticVABaseURL("https://va.invalid"), WithHTTPClient(testHTTPClient(h)))
	if _, err := c.StaticVA.Get(context.Background(), GetStaticVAOptions{Email: "a+b@example.com", PaymentMethodName: "bca"}); err != nil {
		t.Fatal(err)
	}
}

func TestCallbackParsingAndToken(t *testing.T) {
	v := url.Values{"data": {`{"bank_code":"bca","is_virtual_account":true}`}, "token": {"secret"}}
	got, err := ParseBankAccountInquiryCallback(v)
	if err != nil || got.Data.BankCode != "bca" || !got.Data.IsVirtualAccount {
		t.Fatalf("got=%#v err=%v", got, err)
	}
	if !VerifyCallbackToken(got.Token, "secret") || VerifyCallbackToken(got.Token, "other") || VerifyCallbackToken("", "") {
		t.Fatal("token comparison")
	}
	if _, err := ParseBankAccountInquiryCallback(url.Values{"data": {`{}`}}); err == nil {
		t.Fatal("expected missing callback token error")
	}
}

type closeBody struct {
	io.Reader
	closed bool
}

func (b *closeBody) Close() error { b.closed = true; return nil }
func TestResponseBodyClosed(t *testing.T) {
	body := &closeBody{Reader: strings.NewReader(`{"balance":1}`)}
	hc := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: body}, nil
	})}
	c, _ := NewClient("u", "p", WithHTTPClient(hc))
	if _, err := c.General.Balance(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !body.closed {
		t.Fatal("response body was not closed")
	}
}

func TestSettlementStatusPath(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3/settlement/settlement-report/check-status" || r.URL.Query().Get("request_id") != "r&1" {
			t.Fatalf("URL=%s", r.URL)
		}
		_, _ = w.Write([]byte(`{"status":"pending"}`))
	})
	c, _ := NewClient("u", "p", WithBaseURL("https://test.invalid"), WithHTTPClient(testHTTPClient(h)))
	if _, err := c.Settlements.Status(context.Background(), SettlementStatusOptions{RequestID: ptr("r&1")}); err != nil {
		t.Fatal(err)
	}
}

func TestMultipartUploadsRejectMissingFileData(t *testing.T) {
	c, _ := NewClient("u", "p", WithKYCBaseURL("https://kyc.invalid"), WithHTTPClient(testHTTPClient(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("invalid upload must not send an HTTP request")
	}))))
	tests := []struct {
		name string
		call func() error
	}{
		{"identity image", func() error {
			_, err := c.KYC.UploadIdentityImage(context.Background(), "1", IdentityImageRequest{})
			return err
		}},
		{"document", func() error {
			_, err := c.KYC.UploadDocuments(context.Background(), KYCDocumentsRequest{StudentCard: &Upload{Filename: "student-card.jpg"}})
			return err
		}},
		{"repair image", func() error {
			_, err := c.KYC.RepairIdentityImage(context.Background(), "1", "request", 1, Upload{})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Fatalf("panicked: %v", recovered)
				}
			}()
			if err := tt.call(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestObjectShapedValidationError(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"code":"VALIDATION_ERROR","errors":{"attribute":"email","code":7159,"message":"already exists"}}`))
	})
	c, _ := NewClient("u", "p", WithStaticVABaseURL("https://va.invalid"), WithHTTPClient(testHTTPClient(h)))
	_, err := c.StaticVA.Get(context.Background(), GetStaticVAOptions{})
	apiErr, ok := err.(*APIError)
	if !ok || len(apiErr.Errors) != 1 || apiErr.Errors[0].Code.String() != "7159" {
		t.Fatalf("error = %#v", err)
	}
}

func TestKYCDocumentSnakeCaseFields(t *testing.T) {
	var got KYCDocument
	if err := json.Unmarshal([]byte(`{"id":1,"type":2,"selfie":true,"path":"documents/id.jpg","created_at":"2022-01-02T15:38:49+07:00","updated_at":"2022-01-03T15:38:49+07:00"}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.Path != "documents/id.jpg" || got.CreatedAt != "2022-01-02T15:38:49+07:00" || got.UpdatedAt != "2022-01-03T15:38:49+07:00" {
		t.Fatalf("document = %#v", got)
	}
}

func TestListEndpointsAcceptDocumentedSingleObject(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v3/disbursement":
			_, _ = w.Write([]byte(`{"id":1234567890123456800,"status":"PENDING"}`))
		case "/v3/pwf/bill":
			_, _ = w.Write([]byte(`{"link_id":2502091430251230000,"title":"Coffee Table"}`))
		default:
			t.Fatalf("path = %s", r.URL.Path)
		}
	})
	c, _ := NewClient("u", "p", WithBaseURL("https://test.invalid"), WithHTTPClient(testHTTPClient(h)))
	disbursements, err := c.Disbursements.List(context.Background(), nil)
	if err != nil || len(disbursements) != 1 || disbursements[0].ID.String() != "1234567890123456800" {
		t.Fatalf("disbursements=%#v err=%v", disbursements, err)
	}
	bills, err := c.PaymentsV3.ListBills(context.Background())
	if err != nil || len(bills) != 1 || bills[0].LinkID.String() != "2502091430251230000" {
		t.Fatalf("bills=%#v err=%v", bills, err)
	}
}

func TestKYCRegionQueries(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/provinces" || r.URL.Query().Get("user_type") != "1" || r.URL.Query().Get("country_id") != "100252" || r.URL.Query().Has("province_id") || r.Header.Get("Request-ID") != "bigflip-regions" {
			t.Fatalf("URL=%s headers=%v", r.URL, r.Header)
		}
		_, _ = w.Write([]byte(`{"provinces":[{"id":12,"name":"Jawa Barat"}]}`))
	})
	c, _ := NewClient("u", "p", WithKYCBaseURL("https://kyc.invalid"), WithHTTPClient(testHTTPClient(h)))
	got, err := c.KYC.Provinces(context.Background(), KYCRegionOptions{RequestID: "bigflip-regions", UserType: 1, CountryID: ptr(100252)})
	if err != nil || len(got.Provinces) != 1 || got.Provinces[0].ID.String() != "12" {
		t.Fatalf("got=%#v err=%v", got, err)
	}
}

func TestStaticVAStatusSendsDisabledZero(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("virtual_account_number") != "8899" || r.Form.Get("is_disabled") != "0" {
			t.Fatalf("form=%v", r.Form)
		}
		_, _ = w.Write([]byte(`{"virtual_account_number":"8899","is_disabled":0}`))
	})
	c, _ := NewClient("u", "p", WithStaticVABaseURL("https://va.invalid"), WithHTTPClient(testHTTPClient(h)))
	if _, err := c.StaticVA.UpdateStatus(context.Background(), "8899", 0); err != nil {
		t.Fatal(err)
	}
}
