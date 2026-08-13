# go-flip-sdk

Dependency-free Go client for the Flip for Business APIs documented in [`FLIP.md`](FLIP.md). The module targets Go 1.21 or newer and preserves API identifiers with `json.Number` so large values are never rounded.

## Install

```sh
go get github.com/RizkyChandra/go-flip-sdk
```

## Configure

```go
client, err := flip.NewClient("username", "password") // sandbox by default
if err != nil {
	log.Fatal(err)
}

balance, err := client.General.Balance(context.Background())
```

Use `flip.WithProduction()` for the main and KYC production URL patterns. A custom HTTP client and every API origin can be configured independently:

```go
client, err := flip.NewClient("username", "password",
	flip.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	flip.WithBaseURL("https://merchant-api.example/base"),
	flip.WithKYCBaseURL("https://kyc.example/api/v1"),
	flip.WithStaticVABaseURL("https://static-va.example"),
)
```

The specification publishes `flip-staging-domain` as a Static VA placeholder, so the SDK intentionally has no Static VA default. Configure `WithStaticVABaseURL` before using `client.StaticVA`.

## Examples

Create a disbursement:

```go
result, err := client.Disbursements.Create(ctx, flip.CreateDisbursementRequest{
	AccountNumber:  "1122333300",
	BankCode:       "bni",
	Amount:         "10000",
	IdempotencyKey: "merchant-transfer-1",
})
if err != nil {
	var apiErr *flip.APIError
	if errors.As(err, &apiErr) {
		log.Printf("Flip rejected the request: HTTP %d, %s", apiErr.StatusCode, apiErr.Message)
	}
}
```

Upload an Agent identity image:

```go
f, _ := os.Open("identity.jpg")
defer f.Close()
image, err := client.KYC.UploadIdentityImage(ctx, "123", flip.IdentityImageRequest{
	RequestID:   "bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71",
	UserType:    "1",
	IdentityType: "1",
	Image: flip.Upload{Filename: "identity.jpg", Reader: f},
})
```

Parse an inquiry callback and compare its opaque token:

```go
if err := r.ParseForm(); err != nil { /* handle */ }
callback, err := flip.ParseBankAccountInquiryCallback(r.PostForm)
if err == nil && flip.VerifyCallbackToken(callback.Token, configuredToken) {
	// Process callback.Data and return HTTP 200.
}
```

`FLIP.md` defines callback tokens but no signature or cryptographic validation algorithm. `VerifyCallbackToken` therefore only performs constant-time opaque-token comparison.

## Endpoint coverage

- General: balance, banks, maintenance.
- Disbursement: inquiry, create/list/get, special transfer, city/country reference data.
- Agent: create/list/get disbursement and create/update/get identity.
- Agent KYC: identity image, documents, submit, identity repair, identity/selfie repair images, countries/provinces/cities/districts.
- Accept Payment v2 and v3: create/list/get/edit bills and bill/all-payment listings.
- Settlement reports: generate and status.
- Static Virtual Accounts: create/get/update/status and payment status.

Every network method accepts `context.Context`. Path values are escaped and query/form values use `net/url` encoding. Non-2xx responses return `*flip.APIError`, including both array- and object-shaped validation errors.

## Specification assumptions

- `FLIP.md` shows only the API root for settlement status. The isolated default is `flip.SettlementStatusPath` (`v3/settlement-report/status`). Override the main base URL when a deployment routes this operation differently.
- The duplicated KYC repair prefix in the example is treated as a documentation typo; the SDK uses `{kycBase}/users/{agent_id}/repair`.
- The KYC provinces request says `us` once while all adjacent endpoints use `user_type`; the SDK sends `user_type`.
- Static VA has no default because the document provides only `flip-staging-domain`.

## License

MIT
