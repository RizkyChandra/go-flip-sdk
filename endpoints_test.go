package flip

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestDocumentedEndpointRouting(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name, method, path, response string
		call                         func(context.Context, *Client) error
	}{
		{"inquiry", http.MethodPost, "/v2/disbursement/bank-account-inquiry", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.Disbursements.BankAccountInquiry(ctx, BankAccountInquiryRequest{})
			return err
		}},
		{"lookup disbursement", http.MethodGet, "/v3/get-disbursement", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.Disbursements.Get(ctx, DisbursementLookupOptions{})
			return err
		}},
		{"special disbursement", http.MethodPost, "/v3/special-disbursement", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.Disbursements.CreateSpecial(ctx, SpecialDisbursementRequest{})
			return err
		}},
		{"cities", http.MethodGet, "/v2/disbursement/city-list", `{}`, func(ctx context.Context, c *Client) error { _, err := c.Disbursements.Cities(ctx); return err }},
		{"countries", http.MethodGet, "/v2/disbursement/country-list", `{}`, func(ctx context.Context, c *Client) error { _, err := c.Disbursements.Countries(ctx); return err }},
		{"cities and countries", http.MethodGet, "/v2/disbursement/city-country-list", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.Disbursements.CitiesAndCountries(ctx)
			return err
		}},
		{"create agent disbursement", http.MethodPost, "/v2/agent-disbursements", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.Agents.CreateDisbursement(ctx, CreateAgentDisbursementRequest{})
			return err
		}},
		{"list agent disbursements", http.MethodGet, "/v2/agent-disbursements", `{}`, func(ctx context.Context, c *Client) error { _, err := c.Agents.ListDisbursements(ctx, nil); return err }},
		{"get agent disbursement", http.MethodGet, "/v2/agent-disbursements/transaction%2F1", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.Agents.GetDisbursement(ctx, "transaction/1")
			return err
		}},
		{"create agent identity", http.MethodPost, "/v2/agents", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.Agents.CreateIdentity(ctx, AgentIdentityRequest{})
			return err
		}},
		{"update agent identity", http.MethodPut, "/v2/agents/agent%2F1", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.Agents.UpdateIdentity(ctx, "agent/1", UpdateAgentIdentityRequest{})
			return err
		}},
		{"upload KYC documents", http.MethodPost, "/documents", `[]`, func(ctx context.Context, c *Client) error {
			_, err := c.KYC.UploadDocuments(ctx, KYCDocumentsRequest{})
			return err
		}},
		{"submit KYC", http.MethodPut, "/users/agent%2F1/submit", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.KYC.Submit(ctx, "agent/1", "request", 1)
			return err
		}},
		{"repair KYC identity", http.MethodPut, "/users/agent%2F1/repair", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.KYC.RepairIdentity(ctx, "agent/1", RepairAgentIdentityRequest{})
			return err
		}},
		{"repair KYC photo", http.MethodPut, "/users/agent%2F1/repairPhoto", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.KYC.RepairIdentityImage(ctx, "agent/1", "request", 1, Upload{Filename: "id.jpg", Reader: strings.NewReader("image")})
			return err
		}},
		{"repair KYC selfie", http.MethodPut, "/users/agent%2F1/repairSelfie", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.KYC.RepairSelfie(ctx, "agent/1", "request", 1, Upload{Filename: "selfie.jpg", Reader: strings.NewReader("image")})
			return err
		}},
		{"KYC countries", http.MethodGet, "/countries", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.KYC.Countries(ctx, KYCRegionOptions{})
			return err
		}},
		{"KYC provinces", http.MethodGet, "/provinces", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.KYC.Provinces(ctx, KYCRegionOptions{})
			return err
		}},
		{"KYC cities", http.MethodGet, "/cities", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.KYC.Cities(ctx, KYCRegionOptions{})
			return err
		}},
		{"KYC districts", http.MethodGet, "/districts", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.KYC.Districts(ctx, KYCRegionOptions{})
			return err
		}},
		{"create v3 bill", http.MethodPost, "/v3/pwf/bill", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.PaymentsV3.CreateBill(ctx, CreateBillV3Request{})
			return err
		}},
		{"get v3 bill", http.MethodGet, "/v3/pwf/bill%2F1/bill", `{}`, func(ctx context.Context, c *Client) error { _, err := c.PaymentsV3.GetBill(ctx, "bill/1"); return err }},
		{"edit v3 bill", http.MethodPut, "/v3/pwf/bill%2F1/bill", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.PaymentsV3.EditBill(ctx, "bill/1", EditBillV3Request{})
			return err
		}},
		{"get v3 bill payments", http.MethodGet, "/v3/pwf/bill%2F1/payment", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.PaymentsV3.GetPayments(ctx, "bill/1", nil)
			return err
		}},
		{"list v3 payments", http.MethodGet, "/v3/pwf/payment", `{}`, func(ctx context.Context, c *Client) error { _, err := c.PaymentsV3.ListPayments(ctx, nil); return err }},
		{"create v2 bill", http.MethodPost, "/v2/pwf/bill", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.PaymentsV2.CreateBill(ctx, CreateBillV2Request{})
			return err
		}},
		{"list v2 bills", http.MethodGet, "/v2/pwf/bill", `{}`, func(ctx context.Context, c *Client) error { _, err := c.PaymentsV2.ListBills(ctx); return err }},
		{"get v2 bill", http.MethodGet, "/v2/pwf/bill%2F1/bill", `{}`, func(ctx context.Context, c *Client) error { _, err := c.PaymentsV2.GetBill(ctx, "bill/1"); return err }},
		{"edit v2 bill", http.MethodPut, "/v2/pwf/bill%2F1/bill", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.PaymentsV2.EditBill(ctx, "bill/1", EditBillV2Request{})
			return err
		}},
		{"get v2 bill payments", http.MethodGet, "/v2/pwf/bill%2F1/payment", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.PaymentsV2.GetPayments(ctx, "bill/1", nil)
			return err
		}},
		{"list v2 payments", http.MethodGet, "/v2/pwf/payment", `{}`, func(ctx context.Context, c *Client) error { _, err := c.PaymentsV2.ListPayments(ctx, nil); return err }},
		{"generate settlement", http.MethodPost, "/v3/settlement-report/generate", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.Settlements.Generate(ctx, GenerateSettlementRequest{})
			return err
		}},
		{"create static VA", http.MethodPost, "/payment-gateway/static-va", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.StaticVA.Create(ctx, CreateStaticVARequest{})
			return err
		}},
		{"update static VA", http.MethodPut, "/payment-gateway/static-va", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.StaticVA.Update(ctx, UpdateStaticVARequest{})
			return err
		}},
		{"update static VA status", http.MethodPut, "/payment-gateway/static-va/status", `{}`, func(ctx context.Context, c *Client) error {
			_, err := c.StaticVA.UpdateStatus(ctx, "8899", 1)
			return err
		}},
		{"list static VA payments", http.MethodGet, "/v2/pwf/payment", `{}`, func(ctx context.Context, c *Client) error { _, err := c.StaticVA.ListPayments(ctx, nil); return err }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tt.method || r.URL.EscapedPath() != tt.path {
					t.Fatalf("request = %s %s, want %s %s", r.Method, r.URL.EscapedPath(), tt.method, tt.path)
				}
				_, _ = w.Write([]byte(tt.response))
			})
			c, err := NewClient("u", "p",
				WithBaseURL("https://test.invalid"),
				WithKYCBaseURL("https://test.invalid"),
				WithStaticVABaseURL("https://test.invalid"),
				WithHTTPClient(testHTTPClient(h)),
			)
			if err != nil {
				t.Fatal(err)
			}
			if err := tt.call(ctx, c); err != nil {
				t.Fatal(err)
			}
		})
	}
}
