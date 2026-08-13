package flip

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type ItemDetail struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Price       json.Number `json:"price"`
	Quantity    json.Number `json:"quantity"`
	Description string      `json:"desc"`
	ImageURL    string      `json:"image_url"`
}
type Customer struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
}
type ReceiverBankAccount struct {
	AccountNumber string `json:"account_number"`
	AccountType   string `json:"account_type"`
	BankCode      string `json:"bank_code"`
	AccountHolder string `json:"account_holder"`
}
type BillPayment struct {
	ID                  string              `json:"id"`
	Amount              json.Number         `json:"amount"`
	UniqueCode          json.Number         `json:"unique_code"`
	Status              string              `json:"status"`
	SenderBank          string              `json:"sender_bank"`
	SenderBankType      string              `json:"sender_bank_type"`
	ReceiverBankAccount ReceiverBankAccount `json:"receiver_bank_account"`
	UserAddress         string              `json:"user_address"`
	UserPhone           string              `json:"user_phone"`
	CreatedAt           json.Number         `json:"created_at"`
}
type Bill struct {
	LinkID                json.Number     `json:"link_id"`
	LinkURL               string          `json:"link_url"`
	Title                 string          `json:"title"`
	Type                  string          `json:"type"`
	Amount                json.Number     `json:"amount"`
	RedirectURL           string          `json:"redirect_url"`
	ExpiredDate           json.RawMessage `json:"expired_date"`
	CreatedFrom           string          `json:"created_from"`
	Status                string          `json:"status"`
	Step                  json.RawMessage `json:"step"`
	IsAddressRequired     json.RawMessage `json:"is_address_required"`
	IsPhoneNumberRequired json.RawMessage `json:"is_phone_number_required"`
	CompanyCode           string          `json:"company_code"`
	ProductCode           string          `json:"product_code"`
	ReferenceID           string          `json:"reference_id"`
	SubMerchantCode       string          `json:"sub_merchant_code"`
	Customer              *Customer       `json:"customer,omitempty"`
	ItemDetails           []ItemDetail    `json:"item_details,omitempty"`
	BillPayment           *BillPayment    `json:"bill_payment,omitempty"`
	PaymentURL            string          `json:"payment_url,omitempty"`
}
type CreateBillV3Request struct {
	Title, Type                                                                                 string
	Amount                                                                                      *int64 `json:"-"`
	ExpiredDate, RedirectURL, ReferenceID                                                       *string
	IsAddressRequired, IsPhoneNumberRequired                                                    *bool
	Step, SenderName, SenderEmail, SenderPhoneNumber, SenderAddress, SenderBank, SenderBankType *string
	CustomizedVAUniqueNumbers                                                                   map[string]string
	SubMerchantCode                                                                             *string
	ItemDetails                                                                                 []ItemDetail
}

func (r CreateBillV3Request) MarshalJSON() ([]byte, error) {
	m := map[string]any{"title": r.Title, "type": r.Type}
	if r.Amount != nil {
		m["amount"] = *r.Amount
	}
	if r.ExpiredDate != nil {
		m["expired_date"] = *r.ExpiredDate
	}
	if r.RedirectURL != nil {
		m["redirect_url"] = *r.RedirectURL
	}
	if r.ReferenceID != nil {
		m["reference_id"] = *r.ReferenceID
	}
	if r.IsAddressRequired != nil {
		m["is_address_required"] = *r.IsAddressRequired
	}
	if r.IsPhoneNumberRequired != nil {
		m["is_phone_number_required"] = *r.IsPhoneNumberRequired
	}
	if r.Step != nil {
		m["step"] = *r.Step
	}
	if r.SenderName != nil {
		m["sender_name"] = *r.SenderName
	}
	if r.SenderEmail != nil {
		m["sender_email"] = *r.SenderEmail
	}
	if r.SenderPhoneNumber != nil {
		m["sender_phone_number"] = *r.SenderPhoneNumber
	}
	if r.SenderAddress != nil {
		m["sender_address"] = *r.SenderAddress
	}
	if r.SenderBank != nil {
		m["sender_bank"] = *r.SenderBank
	}
	if r.SenderBankType != nil {
		m["sender_bank_type"] = *r.SenderBankType
	}
	if r.CustomizedVAUniqueNumbers != nil {
		m["customized_va_unique_numbers"] = r.CustomizedVAUniqueNumbers
	}
	if r.SubMerchantCode != nil {
		m["sub_merchant_code"] = *r.SubMerchantCode
	}
	if r.ItemDetails != nil {
		m["item_details"] = r.ItemDetails
	}
	return json.Marshal(m)
}

type EditBillV3Request struct {
	Title                 *string `json:"title,omitempty"`
	Type                  *string `json:"type,omitempty"`
	ExpiredDate           *string `json:"expired_date,omitempty"`
	RedirectURL           *string `json:"redirect_url,omitempty"`
	Status                *string `json:"status,omitempty"`
	Amount                *int64  `json:"amount,omitempty"`
	IsAddressRequired     *bool   `json:"is_address_required,omitempty"`
	IsPhoneNumberRequired *bool   `json:"is_phone_number_required,omitempty"`
}
type CreateBillV2Request struct {
	Title, Type                                                                           string
	Amount                                                                                *int64
	ExpiredDate, RedirectURL                                                              *string
	IsAddressRequired, IsPhoneNumberRequired                                              *int
	Step                                                                                  int
	SenderName, SenderEmail, SenderPhoneNumber, SenderAddress, SenderBank, SenderBankType *string
}
type EditBillV2Request struct {
	Title, Type, ExpiredDate, RedirectURL, Status *string
	Amount                                        *int64
	IsAddressRequired, IsPhoneNumberRequired      *int
}
type PaymentListOptions struct {
	StartDate, EndDate            *string
	Pagination, Page              *int
	SortBy, SortType, ReferenceID *string
}
type Payment struct {
	ID                   string       `json:"id"`
	LinkID               json.Number  `json:"link_id"`
	BillLink             string       `json:"bill_link"`
	BillTitle            string       `json:"bill_title"`
	SenderName           string       `json:"sender_name"`
	SenderBank           string       `json:"sender_bank"`
	SenderBankType       string       `json:"sender_bank_type"`
	VirtualAccountNumber string       `json:"virtual_account_number"`
	Amount               json.Number  `json:"amount"`
	Status               string       `json:"status"`
	SettlementStatus     string       `json:"settlement_status"`
	ReferenceID          string       `json:"reference_id"`
	PaymentURL           string       `json:"payment_url"`
	CreatedAt            string       `json:"created_at"`
	CompletedAt          string       `json:"completed_at"`
	SettlementDate       string       `json:"settlement_date"`
	ItemDetails          []ItemDetail `json:"item_details,omitempty"`
}
type PaymentList struct {
	LinkID      json.Number `json:"link_id"`
	TotalData   json.Number `json:"total_data"`
	DataPerPage json.Number `json:"data_per_page"`
	TotalPage   json.Number `json:"total_page"`
	Page        json.Number `json:"page"`
	Data        []Payment   `json:"data"`
}
type PaymentV3Service struct{ client *Client }
type PaymentV2Service struct{ client *Client }

func paymentQuery(o *PaymentListOptions) url.Values {
	q := url.Values{}
	if o != nil {
		set(q, "start_date", o.StartDate)
		set(q, "end_date", o.EndDate)
		setInt(q, "pagination", o.Pagination)
		setInt(q, "page", o.Page)
		set(q, "sort_by", o.SortBy)
		set(q, "sort_type", o.SortType)
		set(q, "reference_id", o.ReferenceID)
	}
	return q
}
func (s *PaymentV3Service) CreateBill(ctx context.Context, r CreateBillV3Request) (*Bill, error) {
	b, e := jsonBody(r)
	if e != nil {
		return nil, e
	}
	var out Bill
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPost, "v3/pwf/bill", nil, "application/json", b, nil, &out)
}
func (s *PaymentV3Service) ListBills(ctx context.Context) ([]Bill, error) {
	var out oneOrMany[Bill]
	err := s.client.do(ctx, s.client.baseURL, http.MethodGet, "v3/pwf/bill", nil, "", nil, nil, &out)
	return []Bill(out), err
}
func (s *PaymentV3Service) GetBill(ctx context.Context, id string) (*Bill, error) {
	var out Bill
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v3/pwf/"+escaped(id)+"/bill", nil, "", nil, nil, &out)
}
func (s *PaymentV3Service) EditBill(ctx context.Context, id string, r EditBillV3Request) (*Bill, error) {
	b, e := jsonBody(r)
	if e != nil {
		return nil, e
	}
	var out Bill
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPut, "v3/pwf/"+escaped(id)+"/bill", nil, "application/json", b, nil, &out)
}
func (s *PaymentV3Service) GetPayments(ctx context.Context, id string, o *PaymentListOptions) (*PaymentList, error) {
	var out PaymentList
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v3/pwf/"+escaped(id)+"/payment", paymentQuery(o), "", nil, nil, &out)
}
func (s *PaymentV3Service) ListPayments(ctx context.Context, o *PaymentListOptions) (*PaymentList, error) {
	var out PaymentList
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v3/pwf/payment", paymentQuery(o), "application/json", nil, nil, &out)
}
func billV2Form(r CreateBillV2Request) url.Values {
	v := url.Values{"title": {r.Title}, "type": {r.Type}, "step": {fmt.Sprint(r.Step)}}
	if r.Amount != nil {
		v.Set("amount", fmt.Sprint(*r.Amount))
	}
	set(v, "expired_date", r.ExpiredDate)
	set(v, "redirect_url", r.RedirectURL)
	setInt(v, "is_address_required", r.IsAddressRequired)
	setInt(v, "is_phone_number_required", r.IsPhoneNumberRequired)
	set(v, "sender_name", r.SenderName)
	set(v, "sender_email", r.SenderEmail)
	set(v, "sender_phone_number", r.SenderPhoneNumber)
	set(v, "sender_address", r.SenderAddress)
	set(v, "sender_bank", r.SenderBank)
	set(v, "sender_bank_type", r.SenderBankType)
	return v
}
func (s *PaymentV2Service) CreateBill(ctx context.Context, r CreateBillV2Request) (*Bill, error) {
	var out Bill
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPost, "v2/pwf/bill", nil, "application/x-www-form-urlencoded", formBody(billV2Form(r)), nil, &out)
}
func (s *PaymentV2Service) ListBills(ctx context.Context) ([]Bill, error) {
	var out oneOrMany[Bill]
	err := s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/pwf/bill", nil, "", nil, nil, &out)
	return []Bill(out), err
}
func (s *PaymentV2Service) GetBill(ctx context.Context, id string) (*Bill, error) {
	var out Bill
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/pwf/"+escaped(id)+"/bill", nil, "", nil, nil, &out)
}
func (s *PaymentV2Service) EditBill(ctx context.Context, id string, r EditBillV2Request) (*Bill, error) {
	v := url.Values{}
	set(v, "title", r.Title)
	set(v, "type", r.Type)
	if r.Amount != nil {
		v.Set("amount", fmt.Sprint(*r.Amount))
	}
	set(v, "expired_date", r.ExpiredDate)
	set(v, "redirect_url", r.RedirectURL)
	set(v, "status", r.Status)
	setInt(v, "is_address_required", r.IsAddressRequired)
	setInt(v, "is_phone_number_required", r.IsPhoneNumberRequired)
	var out Bill
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodPut, "v2/pwf/"+escaped(id)+"/bill", nil, "application/x-www-form-urlencoded", formBody(v), nil, &out)
}
func (s *PaymentV2Service) GetPayments(ctx context.Context, id string, o *PaymentListOptions) (*PaymentList, error) {
	var out PaymentList
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/pwf/"+escaped(id)+"/payment", paymentQuery(o), "application/x-www-form-urlencoded", nil, nil, &out)
}
func (s *PaymentV2Service) ListPayments(ctx context.Context, o *PaymentListOptions) (*PaymentList, error) {
	var out PaymentList
	return &out, s.client.do(ctx, s.client.baseURL, http.MethodGet, "v2/pwf/payment", paymentQuery(o), "application/x-www-form-urlencoded", nil, nil, &out)
}
