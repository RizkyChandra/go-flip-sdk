package flip

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// DisbursementService provides domestic and special transfers.
type DisbursementService struct{ client *Client }
type BankAccountInquiryRequest struct {
	AccountNumber string
	BankCode      string
	InquiryKey    *string
}
type BankAccountInquiry struct {
	BankCode         string `json:"bank_code"`
	AccountNumber    string `json:"account_number"`
	AccountHolder    string `json:"account_holder"`
	Status           string `json:"status"`
	InquiryKey       string `json:"inquiry_key"`
	IsVirtualAccount bool   `json:"is_virtual_account"`
}
type CreateDisbursementRequest struct {
	AccountNumber    string
	BankCode         string
	Amount           string
	Remark           *string
	RecipientCity    *int
	BeneficiaryEmail *string
	IdempotencyKey   string
	Timestamp        *string
}
type Sender struct {
	SenderName           string      `json:"sender_name"`
	PlaceOfBirth         json.Number `json:"place_of_birth"`
	DateOfBirth          string      `json:"date_of_birth"`
	Address              string      `json:"address"`
	SenderIdentityType   string      `json:"sender_identity_type"`
	SenderIdentityNumber string      `json:"sender_identity_number"`
	SenderCountry        json.Number `json:"sender_country"`
	Job                  string      `json:"job"`
}
type Disbursement struct {
	ID               json.Number     `json:"id"`
	UserID           json.Number     `json:"user_id"`
	Amount           json.Number     `json:"amount"`
	Status           string          `json:"status"`
	Reason           string          `json:"reason"`
	Timestamp        string          `json:"timestamp"`
	BankCode         string          `json:"bank_code"`
	AccountNumber    string          `json:"account_number"`
	RecipientName    string          `json:"recipient_name"`
	SenderBank       string          `json:"sender_bank"`
	Remark           string          `json:"remark"`
	Receipt          string          `json:"receipt"`
	TimeServed       string          `json:"time_served"`
	BundleID         json.Number     `json:"bundle_id"`
	CompanyID        json.Number     `json:"company_id"`
	RecipientCity    json.Number     `json:"recipient_city"`
	CreatedFrom      string          `json:"created_from"`
	Direction        string          `json:"direction"`
	Sender           json.RawMessage `json:"sender"`
	Fee              json.Number     `json:"fee"`
	BeneficiaryEmail string          `json:"beneficiary_email"`
	IdempotencyKey   string          `json:"idempotency_key"`
	IsVirtualAccount bool            `json:"is_virtual_account"`
}
type DisbursementListOptions struct {
	Pagination, Page                                                                                 *int
	Sort, ID, Status, Timestamp, BankCode, RecipientName, Remark, TimeServed, CreatedFrom, Direction *string
	Amount                                                                                           *int
}
type DisbursementLookupOptions struct{ ID, IdempotencyKey *string }
type SpecialDisbursementRequest struct {
	CreateDisbursementRequest
	SenderCountry        int
	SenderPlaceOfBirth   *int
	SenderDateOfBirth    *string
	SenderIdentityType   *string
	SenderName           string
	SenderAddress        string
	SenderIdentityNumber *string
	SenderJob            string
	Direction            string
}

func (s *DisbursementService) BankAccountInquiry(ctx context.Context, r BankAccountInquiryRequest) (*BankAccountInquiry, error) {
	v := url.Values{"account_number": {r.AccountNumber}, "bank_code": {r.BankCode}}
	set(v, "inquiry_key", r.InquiryKey)
	var out BankAccountInquiry
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPost, "v2/disbursement/bank-account-inquiry", nil, "application/x-www-form-urlencoded", formBody(v), nil, &out)
}
func disbursementForm(r CreateDisbursementRequest) url.Values {
	v := url.Values{"account_number": {r.AccountNumber}, "bank_code": {r.BankCode}, "amount": {r.Amount}}
	set(v, "remark", r.Remark)
	setInt(v, "recipient_city", r.RecipientCity)
	set(v, "beneficiary_email", r.BeneficiaryEmail)
	return v
}
func requestHeaders(idem string, ts *string) http.Header {
	h := http.Header{}
	if idem != "" {
		h.Set("idempotency-key", idem)
	}
	if ts != nil {
		h.Set("X-TIMESTAMP", *ts)
	}
	return h
}
func (s *DisbursementService) Create(ctx context.Context, r CreateDisbursementRequest) (*Disbursement, error) {
	var out Disbursement
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPost, "v3/disbursement", nil, "application/x-www-form-urlencoded", formBody(disbursementForm(r)), requestHeaders(r.IdempotencyKey, r.Timestamp), &out)
}
func listDisbursementQuery(o *DisbursementListOptions) url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	setInt(q, "pagination", o.Pagination)
	setInt(q, "page", o.Page)
	set(q, "sort", o.Sort)
	set(q, "id", o.ID)
	setInt(q, "amount", o.Amount)
	set(q, "status", o.Status)
	set(q, "timestamp", o.Timestamp)
	set(q, "bank_code", o.BankCode)
	set(q, "recipient_name", o.RecipientName)
	set(q, "remark", o.Remark)
	set(q, "time_served", o.TimeServed)
	set(q, "created_from", o.CreatedFrom)
	set(q, "direction", o.Direction)
	return q
}
func (s *DisbursementService) List(ctx context.Context, o *DisbursementListOptions) ([]Disbursement, error) {
	var out oneOrMany[Disbursement]
	err := s.client.do(ctx, s.client.baseURL, http.MethodGet, "v3/disbursement", listDisbursementQuery(o), "", nil, nil, &out)
	return []Disbursement(out), err
}
func (s *DisbursementService) Get(ctx context.Context, o DisbursementLookupOptions) (*Disbursement, error) {
	q := url.Values{}
	set(q, "id", o.ID)
	set(q, "idempotency-key", o.IdempotencyKey)
	var out Disbursement
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v3/get-disbursement", q, "", nil, nil, &out)
}
func (s *DisbursementService) CreateSpecial(ctx context.Context, r SpecialDisbursementRequest) (*Disbursement, error) {
	v := disbursementForm(r.CreateDisbursementRequest)
	v.Set("sender_country", fmt.Sprint(r.SenderCountry))
	setInt(v, "sender_place_of_birth", r.SenderPlaceOfBirth)
	set(v, "sender_date_of_birth", r.SenderDateOfBirth)
	set(v, "sender_identity_type", r.SenderIdentityType)
	v.Set("sender_name", r.SenderName)
	v.Set("sender_address", r.SenderAddress)
	set(v, "sender_identity_number", r.SenderIdentityNumber)
	v.Set("sender_job", r.SenderJob)
	v.Set("direction", r.Direction)
	var out Disbursement
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPost, "v3/special-disbursement", nil, "application/x-www-form-urlencoded", formBody(v), requestHeaders(r.IdempotencyKey, r.Timestamp), &out)
}
func (s *DisbursementService) Cities(ctx context.Context) (map[string]string, error) {
	return s.codes(ctx, "v2/disbursement/city-list")
}
func (s *DisbursementService) Countries(ctx context.Context) (map[string]string, error) {
	return s.codes(ctx, "v2/disbursement/country-list")
}
func (s *DisbursementService) CitiesAndCountries(ctx context.Context) (map[string]string, error) {
	return s.codes(ctx, "v2/disbursement/city-country-list")
}
func (s *DisbursementService) codes(ctx context.Context, path string) (map[string]string, error) {
	out := map[string]string{}
	return out, s.client.do(ctx, s.client.baseURL, http.MethodGet, path, nil, "", nil, nil, &out)
}
