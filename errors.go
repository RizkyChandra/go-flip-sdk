package flip

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// FieldError describes a field-level validation failure returned by Flip.
type FieldError struct {
	Attribute string      `json:"attribute"`
	Code      json.Number `json:"code"`
	Message   string      `json:"message"`
}

// APIError represents a non-2xx Flip response.
type APIError struct {
	StatusCode int          `json:"-"`
	Name       string       `json:"name,omitempty"`
	Code       string       `json:"code,omitempty"`
	Message    string       `json:"message,omitempty"`
	Errors     []FieldError `json:"-"`
	Body       []byte       `json:"-"`
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = e.Code
	}
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("flip: API error %d: %s", e.StatusCode, msg)
}

func decodeAPIError(resp *http.Response) error {
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("flip: read error response: %w", err)
	}
	var raw struct {
		Name, Code, Message string
		Errors              json.RawMessage `json:"errors"`
	}
	_ = json.Unmarshal(b, &raw)
	e := &APIError{StatusCode: resp.StatusCode, Name: raw.Name, Code: raw.Code, Message: raw.Message, Body: b}
	if len(raw.Errors) > 0 {
		if raw.Errors[0] == '[' {
			_ = json.Unmarshal(raw.Errors, &e.Errors)
		} else {
			var one FieldError
			if json.Unmarshal(raw.Errors, &one) == nil {
				e.Errors = []FieldError{one}
			}
		}
	}
	return e
}
