package flip

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
)

// KYCService provides the separate Agent KYC API.
type KYCService struct{ client *Client }

// Upload is a named multipart file. Reader is consumed before the request is sent.
type Upload struct {
	Filename string
	Reader   io.Reader
}
type IdentityImageRequest struct {
	RequestID, UserType, IdentityType string
	Image                             Upload
	Selfie                            *int
}
type ImageResponse struct {
	ImageURL string `json:"image_url"`
}
type KYCDocumentsRequest struct {
	RequestID, UserID                                                                                                                                                                                      string
	UserType                                                                                                                                                                                               int
	StudentCard, StudentCardSelfie, EmployeeCard, EmployeeCardSelfie, LastCertificate, LastCertificateSelfie, Passport, PassportSelfie, FamilyCard, FamilyCardSelfie, DrivingLicense, DrivingLicenseSelfie *Upload
}
type KYCDocument struct {
	ID        json.Number `json:"id"`
	Type      json.Number `json:"type"`
	Selfie    bool        `json:"selfie"`
	Path      string      `json:"path"`
	CreatedAt string      `json:"created_at"`
	UpdatedAt string      `json:"updated_at"`
}
type KYCMessage struct {
	Message string `json:"message"`
}
type RepairAgentIdentityRequest struct {
	RequestID                                                                                                                                                                                                                                                                   string
	UserType                                                                                                                                                                                                                                                                    int
	Name, IdentityType, IdentityNumber, BirthDate, BirthPlace, CountryID, ProvinceID, CityID, DistrictID, Address, Gender, Occupation, PhoneNumber, UserIdentityAddress, Email, ResidenceCountryID, ResidenceProvinceID, ResidenceCityID, ResidenceDistrictID, ResidenceAddress *string
}
type RepairedAgentIdentity struct {
	UserID              json.Number     `json:"user_id"`
	UserType            json.Number     `json:"user_type"`
	Name                string          `json:"name"`
	BirthPlace          string          `json:"birth_place"`
	BirthDate           string          `json:"birth_date"`
	Gender              json.Number     `json:"gender"`
	Status              json.Number     `json:"status"`
	BasicDataFilled     bool            `json:"basic_data_filled"`
	IdentityType        json.Number     `json:"identity_type"`
	NIK                 string          `json:"nik"`
	PassportNumber      json.RawMessage `json:"passport_number"`
	Occupation          string          `json:"occupation"`
	CountryID           json.Number     `json:"country_id"`
	ProvinceID          json.Number     `json:"province_id"`
	CityID              json.Number     `json:"city_id"`
	DistrictID          json.Number     `json:"district_id"`
	Address             string          `json:"address"`
	ResidenceCountryID  json.Number     `json:"residence_country_id"`
	ResidenceProvinceID json.Number     `json:"residence_province_id"`
	ResidenceCityID     json.Number     `json:"residence_city_id"`
	ResidenceDistrictID json.Number     `json:"residence_district_id"`
	ResidenceAddress    string          `json:"residence_address"`
	CreatedAt           string          `json:"created_at"`
	UpdatedAt           string          `json:"updated_at"`
}
type KYCRegion struct {
	ID   json.Number `json:"id"`
	Name string      `json:"name"`
}
type KYCRegions struct {
	Countries []KYCRegion `json:"countries,omitempty"`
	Provinces []KYCRegion `json:"provinces,omitempty"`
	Cities    []KYCRegion `json:"cities,omitempty"`
	Districts []KYCRegion `json:"districts,omitempty"`
}
type KYCRegionOptions struct {
	RequestID             string
	UserType              int
	CountryID, ProvinceID *int
	CityID                *string
}

func multipartBody(fields map[string]string, files map[string]*Upload) (*bytes.Buffer, string, error) {
	b := new(bytes.Buffer)
	w := multipart.NewWriter(b)
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			return nil, "", err
		}
	}
	for k, f := range files {
		if f == nil {
			continue
		}
		if f.Filename == "" {
			return nil, "", fmt.Errorf("flip: %s filename is required", k)
		}
		if f.Reader == nil {
			return nil, "", fmt.Errorf("flip: %s reader is required", k)
		}
		p, err := w.CreateFormFile(k, f.Filename)
		if err != nil {
			return nil, "", err
		}
		if _, err = io.Copy(p, f.Reader); err != nil {
			return nil, "", err
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return b, w.FormDataContentType(), nil
}
func (s *KYCService) UploadIdentityImage(ctx context.Context, id string, r IdentityImageRequest) (*ImageResponse, error) {
	fields := map[string]string{"user_type": r.UserType, "identity_type": r.IdentityType}
	if r.Selfie != nil {
		fields["selfie"] = fmt.Sprint(*r.Selfie)
	}
	b, ct, err := multipartBody(fields, map[string]*Upload{"image": &r.Image})
	if err != nil {
		return nil, err
	}
	h := http.Header{"Request-ID": {r.RequestID}}
	var out ImageResponse
	return &out, s.client.do(ctx, s.client.kycBaseURL, http.MethodPut, "users/"+escaped(id)+"/identities", nil, ct, b, h, &out)
}
func (s *KYCService) UploadDocuments(ctx context.Context, r KYCDocumentsRequest) ([]KYCDocument, error) {
	files := map[string]*Upload{"student_card": r.StudentCard, "student_card_selfie": r.StudentCardSelfie, "employee_card": r.EmployeeCard, "employee_card_selfie": r.EmployeeCardSelfie, "last_certificate": r.LastCertificate, "last_certificate_selfie": r.LastCertificateSelfie, "passport": r.Passport, "passport_selfie": r.PassportSelfie, "family_card": r.FamilyCard, "family_card_selfie": r.FamilyCardSelfie, "driving_license": r.DrivingLicense, "driving_license_selfie": r.DrivingLicenseSelfie}
	b, ct, err := multipartBody(map[string]string{"user_id": r.UserID, "user_type": fmt.Sprint(r.UserType)}, files)
	if err != nil {
		return nil, err
	}
	var out []KYCDocument
	return out, s.client.do(ctx, s.client.kycBaseURL, http.MethodPost, "documents", nil, ct, b, http.Header{"Request-ID": {r.RequestID}}, &out)
}
func (s *KYCService) Submit(ctx context.Context, id, requestID string, userType int) (*KYCMessage, error) {
	b, ct, err := multipartBody(map[string]string{"user_type": fmt.Sprint(userType)}, nil)
	if err != nil {
		return nil, err
	}
	var out KYCMessage
	return &out, s.client.do(ctx, s.client.kycBaseURL, http.MethodPut, "users/"+escaped(id)+"/submit", nil, ct, b, http.Header{"Request-ID": {requestID}}, &out)
}
func (s *KYCService) RepairIdentity(ctx context.Context, id string, r RepairAgentIdentityRequest) (*RepairedAgentIdentity, error) {
	v := url.Values{"user_type": {fmt.Sprint(r.UserType)}}
	set(v, "name", r.Name)
	set(v, "identity_type", r.IdentityType)
	set(v, "identity_number", r.IdentityNumber)
	set(v, "birth_date", r.BirthDate)
	set(v, "birth_place", r.BirthPlace)
	set(v, "country_id", r.CountryID)
	set(v, "province_id", r.ProvinceID)
	set(v, "city_id", r.CityID)
	set(v, "district_id", r.DistrictID)
	set(v, "address", r.Address)
	set(v, "gender", r.Gender)
	set(v, "occupation", r.Occupation)
	set(v, "phone_number", r.PhoneNumber)
	set(v, "user_identity_address", r.UserIdentityAddress)
	set(v, "email", r.Email)
	set(v, "residence_country_id", r.ResidenceCountryID)
	set(v, "residence_province_id", r.ResidenceProvinceID)
	set(v, "residence_city_id", r.ResidenceCityID)
	set(v, "residence_district_id", r.ResidenceDistrictID)
	set(v, "residence_address", r.ResidenceAddress)
	var out RepairedAgentIdentity
	return &out, s.client.do(ctx, s.client.kycBaseURL, http.MethodPut, "users/"+escaped(id)+"/repair", nil, "application/x-www-form-urlencoded", formBody(v), http.Header{"Request-ID": {r.RequestID}}, &out)
}
func (s *KYCService) RepairIdentityImage(ctx context.Context, id, requestID string, userType int, image Upload) (*ImageResponse, error) {
	return s.repairImage(ctx, id, requestID, userType, image, "repairPhoto")
}
func (s *KYCService) RepairSelfie(ctx context.Context, id, requestID string, userType int, image Upload) (*ImageResponse, error) {
	return s.repairImage(ctx, id, requestID, userType, image, "repairSelfie")
}
func (s *KYCService) repairImage(ctx context.Context, id, requestID string, userType int, image Upload, path string) (*ImageResponse, error) {
	b, ct, err := multipartBody(map[string]string{"user_type": fmt.Sprint(userType)}, map[string]*Upload{"image": &image})
	if err != nil {
		return nil, err
	}
	var out ImageResponse
	return &out, s.client.do(ctx, s.client.kycBaseURL, http.MethodPut, "users/"+escaped(id)+"/"+path, nil, ct, b, http.Header{"Request-ID": {requestID}}, &out)
}
func (s *KYCService) Countries(ctx context.Context, o KYCRegionOptions) (*KYCRegions, error) {
	return s.regions(ctx, "countries", o)
}
func (s *KYCService) Provinces(ctx context.Context, o KYCRegionOptions) (*KYCRegions, error) {
	return s.regions(ctx, "provinces", o)
}
func (s *KYCService) Cities(ctx context.Context, o KYCRegionOptions) (*KYCRegions, error) {
	return s.regions(ctx, "cities", o)
}
func (s *KYCService) Districts(ctx context.Context, o KYCRegionOptions) (*KYCRegions, error) {
	return s.regions(ctx, "districts", o)
}
func (s *KYCService) regions(ctx context.Context, path string, o KYCRegionOptions) (*KYCRegions, error) {
	q := url.Values{"user_type": {fmt.Sprint(o.UserType)}}
	setInt(q, "country_id", o.CountryID)
	setInt(q, "province_id", o.ProvinceID)
	set(q, "city_id", o.CityID)
	var out KYCRegions
	return &out, s.client.do(ctx, s.client.kycBaseURL, http.MethodGet, path, q, "", nil, http.Header{"Request-ID": {o.RequestID}}, &out)
}
