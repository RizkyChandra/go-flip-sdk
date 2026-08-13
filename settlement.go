package flip

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// SettlementStatusPath is the assumed status endpoint because FLIP.md shows only the API root for this operation.
const SettlementStatusPath = "v3/settlement-report/status"

type SettlementService struct{ client *Client }
type GenerateSettlementRequest struct {
	SettlementDateStart string `json:"settlement_date_start"`
	SettlementDateEnd   string `json:"settlement_date_end"`
}
type SettlementRequest struct {
	RequestID string `json:"request_id"`
}
type SettlementStatusOptions struct{ RequestID, DisbursementID *string }
type SettlementStatus struct {
	RequestID      string      `json:"request_id"`
	DisbursementID json.Number `json:"disbursement_id"`
	Status         string      `json:"status"`
	FileURL        string      `json:"file_url"`
}

func (s *SettlementService) Generate(ctx context.Context, r GenerateSettlementRequest) (*SettlementRequest, error) {
	b, e := jsonBody(r)
	if e != nil {
		return nil, e
	}
	var out SettlementRequest
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPost, "v3/settlement-report/generate", nil, "application/json", b, nil, &out)
}
func (s *SettlementService) Status(ctx context.Context, o SettlementStatusOptions) (*SettlementStatus, error) {
	q := url.Values{}
	set(q, "request_id", o.RequestID)
	set(q, "disbursement_id", o.DisbursementID)
	var out SettlementStatus
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, SettlementStatusPath, q, "", nil, nil, &out)
}
