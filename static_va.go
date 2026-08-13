package flip

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type StaticVAService struct{ client *Client }
type CreateStaticVARequest struct {
	Email, CustomerName, PaymentMethodName, AmountType        string
	Amount                                                    *int64
	ReferenceID, Type, ExpiredDate, CustomizedVAUniqueNumbers *string
}
type GetStaticVAOptions struct {
	Email, PaymentMethodName string
	AmountType               *string
}
type UpdateStaticVARequest struct {
	VirtualAccountNumber, Email, PaymentMethodName string
	Amount                                         *int64
	ReferenceID, Type, ExpiredDate                 *string
}
type StaticVA struct {
	Email                string      `json:"email"`
	CustomerName         string      `json:"customer_name"`
	VirtualAccountNumber string      `json:"virtual_account_number"`
	PaymentMethodName    string      `json:"payment_method_name"`
	AmountType           string      `json:"amount_type"`
	Amount               json.Number `json:"amount"`
	ReferenceID          string      `json:"reference_id"`
	Type                 string      `json:"type"`
	ExpiredDate          string      `json:"expired_date"`
	Status               string      `json:"status"`
}
type StaticVAStatus struct {
	VirtualAccountNumber string `json:"virtual_account_number"`
	IsDisabled           int    `json:"is_disabled"`
}

func (s *StaticVAService) Create(ctx context.Context, r CreateStaticVARequest) (*StaticVA, error) {
	v := url.Values{"email": {r.Email}, "customer_name": {r.CustomerName}, "payment_method_name": {r.PaymentMethodName}, "amount_type": {r.AmountType}}
	if r.Amount != nil {
		v.Set("amount", fmt.Sprint(*r.Amount))
	}
	set(v, "reference_id", r.ReferenceID)
	set(v, "type", r.Type)
	set(v, "expired_date", r.ExpiredDate)
	set(v, "customized_va_unique_numbers", r.CustomizedVAUniqueNumbers)
	var out StaticVA
	return &out, s.client.do(ctx, s.client.staticVABaseURL, http.MethodPost, "payment-gateway/static-va", nil, "application/x-www-form-urlencoded", formBody(v), nil, &out)
}
func (s *StaticVAService) Get(ctx context.Context, o GetStaticVAOptions) (*StaticVA, error) {
	q := url.Values{"email": {o.Email}, "payment_method_name": {o.PaymentMethodName}}
	set(q, "amount_type", o.AmountType)
	var out StaticVA
	return &out, s.client.do(ctx, s.client.staticVABaseURL, http.MethodGet, "payment-gateway/static-va", q, "", nil, nil, &out)
}
func (s *StaticVAService) Update(ctx context.Context, r UpdateStaticVARequest) (*StaticVA, error) {
	v := url.Values{"virtual_account_number": {r.VirtualAccountNumber}, "email": {r.Email}, "payment_method_name": {r.PaymentMethodName}}
	if r.Amount != nil {
		v.Set("amount", fmt.Sprint(*r.Amount))
	}
	set(v, "reference_id", r.ReferenceID)
	set(v, "type", r.Type)
	set(v, "expired_date", r.ExpiredDate)
	var out StaticVA
	return &out, s.client.do(ctx, s.client.staticVABaseURL, http.MethodPut, "payment-gateway/static-va", nil, "application/x-www-form-urlencoded", formBody(v), nil, &out)
}
func (s *StaticVAService) UpdateStatus(ctx context.Context, number string, disabled int) (*StaticVAStatus, error) {
	v := url.Values{"virtual_account_number": {number}, "is_disabled": {fmt.Sprint(disabled)}}
	var out StaticVAStatus
	return &out, s.client.do(ctx, s.client.staticVABaseURL, http.MethodPut, "payment-gateway/static-va/status", nil, "application/x-www-form-urlencoded", formBody(v), nil, &out)
}
func (s *StaticVAService) ListPayments(ctx context.Context, o *PaymentListOptions) (*PaymentList, error) {
	var out PaymentList
	return &out, s.client.do(ctx, s.client.staticVABaseURL, http.MethodGet, "v2/pwf/payment", paymentQuery(o), "application/x-www-form-urlencoded", nil, nil, &out)
}
