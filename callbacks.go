package flip

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// Callback contains the common form callback envelope. Token is opaque; FLIP.md does not define a cryptographic verification scheme.
type Callback[T any] struct {
	Data  T
	Token string
}

// ParseCallback decodes the data JSON and token fields from a form payload.
func ParseCallback[T any](values url.Values) (*Callback[T], error) {
	raw := values.Get("data")
	if raw == "" {
		return nil, fmt.Errorf("flip: callback data is required")
	}
	var data T
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, fmt.Errorf("flip: decode callback data: %w", err)
	}
	token := values.Get("token")
	if token == "" {
		return nil, fmt.Errorf("flip: callback token is required")
	}
	return &Callback[T]{Data: data, Token: token}, nil
}

// VerifyCallbackToken performs constant-time equality against an expected opaque callback token.
func VerifyCallbackToken(got, expected string) bool {
	if got == "" || expected == "" || len(got) != len(expected) {
		return false
	}
	var diff byte
	for i := range got {
		diff |= got[i] ^ expected[i]
	}
	return diff == 0
}

// BankAccountInquiryCallback is the inquiry callback data.
type BankAccountInquiryCallback = Callback[BankAccountInquiry]

// ParseBankAccountInquiryCallback parses the documented inquiry form callback.
func ParseBankAccountInquiryCallback(v url.Values) (*BankAccountInquiryCallback, error) {
	return ParseCallback[BankAccountInquiry](v)
}

// DisbursementCallback is the transaction callback envelope.
type DisbursementCallback = Callback[Disbursement]

func ParseDisbursementCallback(v url.Values) (*DisbursementCallback, error) {
	return ParseCallback[Disbursement](v)
}

// PaymentCallbackData retains callback fields across payment versions without losing numeric precision.
type PaymentCallbackData map[string]json.RawMessage
type PaymentCallback = Callback[PaymentCallbackData]

func ParsePaymentCallback(v url.Values) (*PaymentCallback, error) {
	return ParseCallback[PaymentCallbackData](v)
}
