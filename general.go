package flip

import (
	"context"
	"net/http"
	"net/url"
)

// GeneralService provides account and availability information.
type GeneralService struct{ client *Client }
type Balance struct {
	Balance int64 `json:"balance"`
}
type Bank struct {
	BankCode string `json:"bank_code"`
	Name     string `json:"name"`
	Fee      int64  `json:"fee"`
	Queue    int    `json:"queue"`
	Status   string `json:"status"`
}
type BankListOptions struct{ Code *string }
type Maintenance struct {
	Maintenance bool `json:"maintenance"`
}

func (s *GeneralService) Balance(ctx context.Context) (*Balance, error) {
	var out Balance
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/general/balance", nil, "", nil, nil, &out)
}
func (s *GeneralService) Banks(ctx context.Context, o *BankListOptions) ([]Bank, error) {
	q := url.Values{}
	if o != nil {
		set(q, "code", o.Code)
	}
	var out []Bank
	return out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/general/banks", q, "", nil, nil, &out)
}
func (s *GeneralService) Maintenance(ctx context.Context) (*Maintenance, error) {
	var out Maintenance
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/general/maintenance", nil, "", nil, nil, &out)
}
