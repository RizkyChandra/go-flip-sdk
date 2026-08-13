package flip

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// AgentService provides agent identity and agent-transfer operations.
type AgentService struct{ client *Client }
type CreateAgentDisbursementRequest struct {
	AgentID                             int
	AccountNumber                       string
	Amount                              int
	BankCode, Direction, IdempotencyKey string
	Timestamp, Remark, BeneficiaryEmail *string
}
type AgentDisbursementListOptions struct {
	AgentID, Pagination, Page, Amount *int
	Sort, ID, Status                  *string
}
type AgentIdentityRequest struct {
	Name, IdentityType, IdentityNumber, BirthDate, BirthPlace, CountryID                              string
	ProvinceID, CityID, DistrictID                                                                    int
	Address, Gender, Occupation, PhoneNumber                                                          string
	UseIdentityAddress, ResidenceCountryID, ResidenceProvinceID, ResidenceCityID, ResidenceDistrictID *int
	ResidenceAddress, Email                                                                           *string
}
type UpdateAgentIdentityRequest struct {
	Name, IdentityType, IdentityNumber, BirthDate, BirthPlace, CountryID                              *string
	ProvinceID, CityID, DistrictID                                                                    *int
	Address, Gender, Occupation, PhoneNumber                                                          *string
	UseIdentityAddress, ResidenceCountryID, ResidenceProvinceID, ResidenceCityID, ResidenceDistrictID *int
	ResidenceAddress, Email                                                                           *string
}
type AgentIdentity struct {
	ID                    json.Number     `json:"id"`
	CompanyID             json.Number     `json:"company_id"`
	Name                  string          `json:"name"`
	IdentityType          string          `json:"identity_type"`
	IdentityNumber        string          `json:"identity_number"`
	BirthPlace            string          `json:"birth_place"`
	BirthDate             string          `json:"birth_date"`
	Gender                string          `json:"gender"`
	CountryID             json.Number     `json:"country_id"`
	CountryName           string          `json:"country_name"`
	ProvinceID            json.Number     `json:"province_id"`
	ProvinceName          string          `json:"province_name"`
	CityID                json.Number     `json:"city_id"`
	CityName              string          `json:"city_name"`
	DistrictID            json.Number     `json:"district_id"`
	DistrictName          string          `json:"district_name"`
	Address               string          `json:"address"`
	ResidenceCountryID    json.Number     `json:"residence_country_id"`
	ResidenceCountryName  string          `json:"residence_country_name"`
	ResidenceProvinceID   json.Number     `json:"residence_province_id"`
	ResidenceProvinceName string          `json:"residence_province_name"`
	ResidenceCityID       json.Number     `json:"residence_city_id"`
	ResidenceCityName     string          `json:"residence_city_name"`
	ResidenceDistrictID   json.Number     `json:"residence_district_id"`
	ResidenceDistrictName string          `json:"residence_district_name"`
	ResidenceAddress      string          `json:"residence_address"`
	Occupation            string          `json:"occupation"`
	PhoneNumber           string          `json:"phone_number"`
	Email                 string          `json:"email"`
	KYCStatus             string          `json:"kyc_status"`
	RejectedReasonCode    json.RawMessage `json:"rejected_reason_code"`
	RejectedReason        string          `json:"rejected_reason"`
	Status                string          `json:"status"`
	CreatedAt             string          `json:"created_at"`
}

func (s *AgentService) CreateDisbursement(ctx context.Context, r CreateAgentDisbursementRequest) (*Disbursement, error) {
	v := url.Values{"agent_id": {fmt.Sprint(r.AgentID)}, "account_number": {r.AccountNumber}, "amount": {fmt.Sprint(r.Amount)}, "bank_code": {r.BankCode}, "direction": {r.Direction}}
	set(v, "remark", r.Remark)
	set(v, "beneficiary_email", r.BeneficiaryEmail)
	var out Disbursement
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPost, "v2/agent-disbursements", nil, "application/x-www-form-urlencoded", formBody(v), requestHeaders(r.IdempotencyKey, r.Timestamp), &out)
}
func (s *AgentService) ListDisbursements(ctx context.Context, o *AgentDisbursementListOptions) ([]Disbursement, error) {
	q := url.Values{}
	if o != nil {
		setInt(q, "agent_id", o.AgentID)
		setInt(q, "pagination", o.Pagination)
		setInt(q, "page", o.Page)
		set(q, "sort", o.Sort)
		set(q, "id", o.ID)
		setInt(q, "amount", o.Amount)
		set(q, "status", o.Status)
	}
	var out oneOrMany[Disbursement]
	err := s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/agent-disbursements", q, "", nil, nil, &out)
	return []Disbursement(out), err
}
func (s *AgentService) GetDisbursement(ctx context.Context, id string) (*Disbursement, error) {
	var out Disbursement
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/agent-disbursements/"+escaped(id), nil, "", nil, nil, &out)
}
func agentForm(r AgentIdentityRequest) url.Values {
	v := url.Values{"name": {r.Name}, "identity_type": {r.IdentityType}, "identity_number": {r.IdentityNumber}, "birth_date": {r.BirthDate}, "birth_place": {r.BirthPlace}, "country_id": {r.CountryID}, "province_id": {fmt.Sprint(r.ProvinceID)}, "city_id": {fmt.Sprint(r.CityID)}, "district_id": {fmt.Sprint(r.DistrictID)}, "address": {r.Address}, "gender": {r.Gender}, "occupation": {r.Occupation}, "phone_number": {r.PhoneNumber}}
	setInt(v, "use_identity_address", r.UseIdentityAddress)
	setInt(v, "residence_country_id", r.ResidenceCountryID)
	setInt(v, "residence_province_id", r.ResidenceProvinceID)
	setInt(v, "residence_city_id", r.ResidenceCityID)
	setInt(v, "residence_district_id", r.ResidenceDistrictID)
	set(v, "residence_address", r.ResidenceAddress)
	set(v, "email", r.Email)
	return v
}
func (s *AgentService) CreateIdentity(ctx context.Context, r AgentIdentityRequest) (*AgentIdentity, error) {
	var out AgentIdentity
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPost, "v2/agents", nil, "application/x-www-form-urlencoded", formBody(agentForm(r)), nil, &out)
}
func (s *AgentService) UpdateIdentity(ctx context.Context, id string, r UpdateAgentIdentityRequest) (*AgentIdentity, error) {
	v := url.Values{}
	set(v, "name", r.Name)
	set(v, "identity_type", r.IdentityType)
	set(v, "identity_number", r.IdentityNumber)
	set(v, "birth_date", r.BirthDate)
	set(v, "birth_place", r.BirthPlace)
	set(v, "country_id", r.CountryID)
	setInt(v, "province_id", r.ProvinceID)
	setInt(v, "city_id", r.CityID)
	setInt(v, "district_id", r.DistrictID)
	set(v, "address", r.Address)
	set(v, "gender", r.Gender)
	set(v, "occupation", r.Occupation)
	set(v, "phone_number", r.PhoneNumber)
	setInt(v, "use_identity_address", r.UseIdentityAddress)
	setInt(v, "residence_country_id", r.ResidenceCountryID)
	setInt(v, "residence_province_id", r.ResidenceProvinceID)
	setInt(v, "residence_city_id", r.ResidenceCityID)
	setInt(v, "residence_district_id", r.ResidenceDistrictID)
	set(v, "residence_address", r.ResidenceAddress)
	set(v, "email", r.Email)
	var out AgentIdentity
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPut, "v2/agents/"+escaped(id), nil, "application/x-www-form-urlencoded", formBody(v), nil, &out)
}
func (s *AgentService) GetIdentity(ctx context.Context, id string) (*AgentIdentity, error) {
	var out AgentIdentity
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/agents/"+escaped(id), nil, "", nil, nil, &out)
}
