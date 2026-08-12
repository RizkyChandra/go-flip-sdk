## General

### Deposit balance
This API retrieves the current Flip account balance in Rupiah (IDR). You can use this endpoint to ensure that your balance is sufficient before submitting a disbursement transaction via API.This can also help you have a better disbursement success rate.

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/general/balance' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Responses

- 200
```json
{
  "balance": 49656053
}
```

- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```


### List of Bank
This endpoint will return list of bank codes, along with several other information. We recommend you to hit this endpoint before creating a disbursement so that you can give information like queue or status to your user or customer.

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/general/banks' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```
#### Request
Query Parameters
- code (string) Flip’s bank code. cimb is the code for both CIMB Niaga and CIMB Niaga Syariah

#### Responses
- 200 LIST OF BANKS
```json
[
  {
    "bank_code": "mandiri",
    "name": "Mandiri",
    "fee": 5000,
    "queue": 8,
    "status": "DISTURBED"
  },
  {
    "bank_code": "bca",
    "name": "BCA",
    "fee": 4000,
    "queue": 6,
    "status": "OPERATIONAL"
  },
  {
    "bank_code": "bni",
    "name": "BNI",
    "fee": 4000,
    "queue": 10,
    "status": "HEAVILY_DISTURBED"
  }
]
```
- 200 BANK SPECIFIC
```json
[
  {
    "bank_code": "mandiri",
    "name": "Mandiri",
    "fee": 5000,
    "queue": 8,
    "status": "DISTURBED"
  }
]
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "message": "BANK_NOT_FOUND"
}
```

### Maintenance Info
This endpoint will return information whether Flip currently is on maintenance or not. If there is maintenance on Flip, any request to all Flip API endpoint will return 503 status code

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/general/maintenance' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Responses
- 200
```json
{
  "maintenance": false
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 503
```json
{
  "name": "SERVICE_UNAVAILABLE",
  "message": "Service or server is under maintenance",
  "status": 503
}
```

## Disbursement

Money Transfer is one of the products within Flip for Business which was created with the aim to facilitate users complete high volume transactions in an easier, faster, and more cost-efficient manner. With Money Transfer, users can transfer money up to 20,000 accounts in one go across different beneficiaries.

### Bank Account Inquiry

You can use this endpoint to get the bank account holder name. For now, it still take us a few seconds to do the inquiry. The result will be returned as a callback if we haven’t cached it yet. If it have been cached, you will get the result instantly. Be sure to set up your callback inquiry entry in your Flip for Business Dashboard.

```bash
curl -L -X POST 'https://bigflip.id/big_sandbox_api/v2/disbursement/bank-account-inquiry' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Body (required)

- account_number (string required) The account number of the bank account. For synchronous testing, you can use the dummy account for testing below .
- bank_code (string required) Bank code of the account. Accepted value are listed above
- inquiry_key (string) Inquiry key for handling multiple request with multiple callback. Only alphanumeric characters (A-Z, a-z, 0-9) and hyphens (-) are allowed.

#### Responses
- 200
```json
{
  "bank_code": "bca",
  "account_number": "5465327020",
  "account_holder": "PT Fliptech Lentera IP",
  "status": "SUCCESS",
  "inquiry_key": "aVncCDdKW9dciRvH9qSH",
  "is_virtual_account": false
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "bank_code",
      "code": 1033,
      "message": "Invalid bank code"
    }
  ]
}
```

#### List Dummy Account for Testing


| Bank    | Account Number     | Name                         | Status                 | Virtual Account |
| ------- | ------------------ | ---------------------------- | ---------------------- | --------------- |
| BRI     | 570000002233331    | Dummy Bank Account BRI A     | SUCCESS                | No              |
| BRI     | 570000002233332    | Dummy Bank Account BRI B     | INVALID_ACCOUNT_NUMBER | No              |
| BRI     | 570000002233333    | Dummy Bank Account BRI C     | BLACK_LISTED           | No              |
| BRI     | 570000002233334    | Dummy Bank Account BRI D     | SUSPECTED_ACCOUNT      | No              |
| BRI     | 145670000002233441 | Dummy Account VA BRI A       | SUCCESS                | Yes             |
| BRI     | 145670000002233442 | Dummy Account VA BRI B       | INVALID_ACCOUNT_NUMBER | Yes             |
| BRI     | 145670000002233443 | Dummy Account VA BRI C       | BLACK_LISTED           | Yes             |
| BRI     | 145670000002233444 | Dummy Account VA BRI D       | SUSPECTED_ACCOUNT      | Yes             |
| BNI     | 6700012345         | Dummy Bank Account BNI A     | SUCCESS                | No              |
| BNI     | 6700012346         | Dummy Bank Account BNI B     | INVALID_ACCOUNT_NUMBER | No              |
| BNI     | 6700012347         | Dummy Bank Account BNI C     | BLACK_LISTED           | No              |
| BNI     | 6700012348         | Dummy Bank Account BNI D     | SUSPECTED_ACCOUNT      | No              |
| BNI     | 145680000004455661 | Dummy Account VA BNI A       | SUCCESS                | Yes             |
| BNI     | 145680000004455662 | Dummy Account VA BNI B       | INVALID_ACCOUNT_NUMBER | Yes             |
| BNI     | 145680000004455663 | Dummy Account VA BNI C       | BLACK_LISTED           | Yes             |
| BNI     | 145680000004455664 | Dummy Account VA BNI D       | SUSPECTED_ACCOUNT      | Yes             |
| Mandiri | 1360006473001      | Dummy Bank Account Mandiri A | SUCCESS                | No              |
| Mandiri | 1360006473002      | Dummy Bank Account Mandiri B | INVALID_ACCOUNT_NUMBER | No              |
| Mandiri | 1360006473003      | Dummy Bank Account Mandiri C | BLACK_LISTED           | No              |
| Mandiri | 1360006473004      | Dummy Bank Account Mandiri D | SUSPECTED_ACCOUNT      | No              |
| Mandiri | 88800000000000001  | Dummy Account VA Mandiri A   | SUCCESS                | Yes             |
| Mandiri | 88800000000000002  | Dummy Account VA Mandiri B   | INVALID_ACCOUNT_NUMBER | Yes             |
| Mandiri | 88800000000000003  | Dummy Account VA Mandiri C   | BLACK_LISTED           | Yes             |
| Mandiri | 88800000000000004  | Dummy Account VA Mandiri D   | SUSPECTED_ACCOUNT      | Yes             |
| BSI     | 7101234567         | Dummy Bank Account BSI A     | SUCCESS                | No              |
| BSI     | 7101234568         | Dummy Bank Account BSI B     | INVALID_ACCOUNT_NUMBER | No              |
| BSI     | 7101234569         | Dummy Bank Account BSI C     | BLACK_LISTED           | No              |
| BSI     | 7101234570         | Dummy Bank Account BSI D     | SUSPECTED_ACCOUNT      | No              |
| BSI     | 710000000000000001 | Dummy Account VA BSI A       | SUCCESS                | Yes             |
| BSI     | 710000000000000002 | Dummy Account VA BSI B       | INVALID_ACCOUNT_NUMBER | Yes             |
| BSI     | 710000000000000003 | Dummy Account VA BSI C       | BLACK_LISTED           | Yes             |
| BSI     | 710000000000000004 | Dummy Account VA BSI D       | SUSPECTED_ACCOUNT      | Yes             |

#### Callbacks

`POST bankAccountInquiryCallback`

`POST /your-callback-url`

If flip system has completed the bank account inquiry process, then flip will hit the provided URL for the bank inquiry callback. Please make sure that you have set the Bank Account Inquiry callback URL on the Flip for Business dashboard.

application/x-www-form-urlencoded
Body

```json
{
  "type": "object",
  "properties": {
    "data": {
      "type": "object",
      "properties": {
        "bank_code": {
          "type": "string"
        },
        "account_number": {
          "type": "string"
        },
        "account_holder": {
          "type": "string"
        },
        "status": {
          "type": "string"
        },
        "inquiry_key": {
          "type": "string"
        },
        "is_virtual_account": {
          "type": "boolean"
        }
      },
      "required": [
        "bank_code",
        "account_number",
        "account_holder",
        "status",
        "inquiry_key",
        "is_virtual_account"
      ]
    },
    "token": {
      "type": "string"
    }
  },
  "required": ["data", "token"]
}
```

#### Callbacks Responses

URL must return a 200 HTTP Status Code. If the URL returns another HTTP Status Code or if our system doesn’t receive any response within 30 seconds (timeout), our system will retry the request 5 times, with a 2-minute interval for the transaction callback (Money Transfer, Accept Payment, International Transfer).

### Create Disbursement

This API is used to create a common disbursement transaction. For company operating as a Money Transfer Company (Perusahaan Transfer Dana), or anything related to that, please use Create Special Money Transfer V3 endpoint instead

```bash
curl -L -X POST 'https://bigflip.id/big_sandbox_api/v3/disbursement' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Header Parameters

- Content-Type (string required) Request content type application/x-www-form-urlencoded.
- idempotency-key (string required)Only alphanumeric characters (A-Z, a-z, 0-9) and hyphens (-) are allowed. Please see more detail on Idempotent Request section.
- X-TIMESTAMP (string) Request timestamp. The format will follow the ISO8601 format.

Body (required)
- account_number (string required) The account number of the bank account
- bank_code (string required) Bank code of the account. Accepted value are listed above
- amount (string required) The amount of money to be disbursed
- remark (string) Remark to be included in the transfer made to the recipient. Usually will appear as berita transfer or remark in the transfer receipt.
- recipient_city (integer) City code of the recipient city. Accepted values are listed here.
- beneficiary_email (string) List of the recipient emails.

#### Responses
- 200
```json
{
  "id": 1234567890123456800,
  "user_id": 20,
  "amount": 10000,
  "status": "PENDING",
  "reason": "asd",
  "timestamp": "2017-08-28T14:32:47Z",
  "bank_code": "bni",
  "account_number": "1122333300",
  "recipient_name": "John Doe",
  "sender_bank": "bri",
  "remark": "some remark",
  "receipt": "",
  "time_served": "0000-00-00T00:00:00Z",
  "bundle_id": 0,
  "company_id": 7,
  "recipient_city": 391,
  "created_from": "API",
  "direction": "DOMESTIC_TRANSFER",
  "sender": "null",
  "fee": 1500,
  "beneficiary_email": "test@mail.com,user@mail.com",
  "idempotency_key": "idem-key-1",
  "is_virtual_account": false
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "account_number",
      "code": 1001,
      "message": "Account number cannot be empty"
    }
  ]
}
```

### Get All Disbursement

Use this endpoint to get the list of transaction you’ve made. By default, the result will be paginated by 20. You can change the pagination, filter, and sort the result by changing the url parameter.

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v3/disbursement' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Query Parameters
- **pagination** (integer) The pagination of the result. Default value is 20
- **page** (integer) The page number of the result to be viewed.
- **sort** (string) Sort the result by the attribute. Use the attribute name (e.g sort=id) to sort in ascending order or dash+attribute name (e.g sort=-id) to sort in descending order.
- **id** (string) Flip's transaction ID
- **amount** (integer) Amount of the transaction
- **status** (string) Transaction status
- **timestamp** (string) The time when the disbursement request created
- **bank\_code** (string) Bank code of the recipient bank
- **recipient\_name** (string) The name of the recipient account holder
- **remark** (string) Remark to be included in the transfer made to the recipient
- **time\_served** (string) The time when the transaction is finished. Will only show valid value when the status is DONE
- **created\_form** (string) The channel of which the transaction was created
- **direction** (string) The direction of the transaction

#### Responses
- 200 
```json 
{
  "id": 1234567890123456800,
  "user_id": 20,
  "amount": 10000,
  "status": "PENDING",
  "reason": "asd",
  "timestamp": "2017-08-28T14:32:47Z",
  "bank_code": "bni",
  "account_number": "1122333300",
  "recipient_name": "John Doe",
  "sender_bank": "bri",
  "remark": "some remark",
  "receipt": "",
  "time_served": "0000-00-00T00:00:00Z",
  "bundle_id": 0,
  "company_id": 7,
  "recipient_city": 391,
  "created_from": "API",
  "direction": "DOMESTIC_TRANSFER",
  "sender": "null",
  "fee": 1500,
  "beneficiary_email": "test@mail.com,user@mail.com",
  "idempotency_key": "idem-key-1",
  "is_virtual_account": false
}
```
- 401
```json 
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json 
{
  "id": 1234567890123456800,
  "user_id": 20,
  "amount": 10000,
  "status": "PENDING",
  "reason": "asd",
  "timestamp": "2017-08-28T14:32:47Z",
  "bank_code": "bni",
  "account_number": "1122333300",
  "recipient_name": "John Doe",
  "sender_bank": "bri",
  "remark": "some remark",
  "receipt": "",
  "time_served": "0000-00-00T00:00:00Z",
  "bundle_id": 0,
  "company_id": 7,
  "recipient_city": 391,
  "created_from": "API",
  "direction": "DOMESTIC_TRANSFER",
  "sender": "null",
  "fee": 1500,
  "beneficiary_email": "test@mail.com,user@mail.com",
  "idempotency_key": "idem-key-1",
  "is_virtual_account": false
}
```


### Get Disbursement by ID or Idempotency Key

Use this endpoint to get one specific transaction specified by idor idempotency key in the request URL

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v3/get-disbursement' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Query Parameters
- **id** (string) Flip’s transaction id
- **idempotency-key** (string) Merchant's transaction id

#### Responses
- 200
```json
{
  "id": 1234567890123456800,
  "user_id": 20,
  "amount": 10000,
  "status": "DONE",
  "reason": "asd",
  "timestamp": "2017-08-28T14:32:47Z",
  "bank_code": "bni",
  "account_number": "1122333300",
  "recipient_name": "John Doe",
  "sender_bank": "bri",
  "remark": "some remark",
  "receipt": "https://flip-receipt.oss-ap-southeast-5.aliyuncs.com/debit_receipt/",
  "time_served": "0000-00-00T00:00:00Z",
  "bundle_id": 0,
  "company_id": 7,
  "recipient_city": 391,
  "created_from": "API",
  "direction": "DOMESTIC_TRANSFER",
  "sender": "null",
  "fee": 1500,
  "beneficiary_email": "test@mail.com,user@mail.com",
  "idempotency_key": "idem-key-1"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "disbursement_id_not_found",
  "errors": [
    {
      "attribute": "id",
      "code": 1072,
      "message": "Disbursement not found"
    }
  ]
}
```

### Create Special Money Transfer

Special Money Transfer is a type of disbursement for a company with PJP (Penyedia Jasa Pembayaran) license, operating as a Money Transfer Company (Perusahaan Transfer Dana). While in Money Transfer disbursement the original sender is the company, in Special Money Transfer the original sender is the company’s user.

```bash
curl -L -X POST 'https://bigflip.id/big_sandbox_api/v3/special-disbursement' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Header Parameters
- **Content-Type** (string required) Request content type application/x-www-form-urlencoded.
- **idempotency-key** (string required) Only alphanumeric characters (A-Z, a-z, 0-9) and hyphens (-) are allowed.
- **X-TIMESTAMP** (string) Request timestamp. The format will follow the ISO8601 format.

Body (required)

- **account\_number** (string required) The account number of the bank account
- **bank\_code** (string required) Bank code of the account. Accepted value are listed above
- **amount** (string required) The amount of money to be disbursed
- **remark** (string) Remark to be included in the transfer made to the recipient. Usually will appear as berita transfer or remark in the transfer receipt.
- **recipient\_city** (integer) City code of the recipient city. Accepted values are listed here.
- **sender\_country** (integer required) Country code of the sender’s residence.
- **sender\_place\_of\_birth** (integer) City/country code of the sender’s place of birth. Use city code if the sender’s place of birth is in Indonesia, and country code if outside Indonesia
- **sender\_date\_of\_birth** (string) Sender’s birth date.
- **sender\_identity\_type** (string) Sender’s ID type.
  - **nat\_id**: National Id Card or KTP in Indonesia
  - **drv\_lic**: Driving license
  - **passport**
  - **bank\_acc**: Bank Account (DEFAULT)
   - **Possible values:** \[`nat_id`, `drv_lic`, `passport`, `bank_acc`\]

- **sender\_name** (string required) The name of the user of the Money Transfer Company that act as a sender.
- **sender\_address** (string required) Sender’s address.
- **sender\_identity\_number** (string) Sender’s ID number. Default value is from attribute account\_number.
- **sender\_job** (string required) Sender’s job
  - **housewife**
  - **entrepreneur**
  - **private\_employee**
  - **government\_employee**
  - **foundation\_board**: People who work at foundation as an employee
  - **indonesian\_migrant\_worker**: Also known as TKI
  - **company**: If sender is a company, not individual
  - **others**
   - **Possible values:** \[`housewife`, `entrepreneur`, `private_employee`, `government_employee`, `foundation_board`, `indonesian_migrant_worker`, `company`, `others`\]
- **direction** (string required) The direction of the transaction.
  - **DOMESTIC\_SPECIAL\_TRANSFER**: When the sender and the recipient are both residing in Indonesia
  - **FOREIGN\_INBOUND\_SPECIAL\_TRANSFER**: When the sender are in a foreign country, but the recipient are in Indonesia
   - **Possible values:** \[`DOMESTIC_SPECIAL_TRANSFER`, `FOREIGN_INBOUND_SPECIAL_TRANSFER`\]
- **beneficiary\_email** (string) List of the recipient emails.

#### Responses
- 200
```json
{
  "id": 1234567890123456800,
  "user_id": 20,
  "amount": 10000,
  "status": "PENDING",
  "reason": "asd",
  "timestamp": "2017-08-28T14:32:47Z",
  "bank_code": "bni",
  "account_number": "1122333300",
  "recipient_name": "John Doe",
  "sender_bank": "bri",
  "remark": "some remark",
  "receipt": "asdasdasdsa",
  "time_served": "0000-00-00T00:00:00Z",
  "bundle_id": 0,
  "company_id": 7,
  "recipient_city": 391,
  "created_from": "API",
  "direction": "DOMESTIC_TRANSFER",
  "sender": {
    "sender_name": "John Doe",
    "place_of_birth": 391,
    "date_of_birth": "1992-01-01",
    "address": "Some Address Street 123",
    "sender_identity_type": "nat_id",
    "sender_identity_number": "123456789",
    "sender_country": 100252,
    "job": "entrepreneur"
  },
  "fee": 1500,
  "beneficiary_email": "test@mail.com,user@mail.com",
  "idempotency_key": "idem-key-1",
  "is_virtual_account": false
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "account_number",
      "code": 1001,
      "message": "Account number cannot be empty"
    }
  ]
}
```

#### Callbacks
```POST /your-callback-url```

#### Callbacks Responses
URL must return a 200 HTTP Status Code. If the URL returns another HTTP Status Code or if our system doesn’t receive any response within 30 seconds (timeout), our system will retry the request 5 times, with a 2-minute interval for the transaction callback (Money Transfer, Accept Payment, International Transfer).

### City List

This endpoint will return the list of available city code along with it’s name. The city name will be in Indonesian.

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/disbursement/city-list' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Responses
- 200
```json
{
  "102": "Kab. Bekasi",
  "103": "Kab. Purwakarta",
  "106": "Kab. Karawang",
  "108": "Kab. Bogor",
  "109": "Kab. Sukabumi",
  "110": "Kab. Cianjur",
  "111": "Kab. Bandung",
  "112": "Kab. Sumedang",
  "113": "Kab. Tasikmalaya",
  "114": "Kab. Garut",
  "115": "Kab. Ciamis",
  "116": "Kab. Cirebon",
  "117": "Kab. Kuningan",
  "118": "Kab. Indramayu",
  "119": "Kab. Majalengka"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```

### Country List

This endpoint will return the list of available country code along with it’s name. The country name will be in English

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/disbursement/country-list' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Responses

- 200
```json
{
  "100000": "Afghanistan",
  "100002": "Albania",
  "100003": "Algeria/Aljazair",
  "100004": "America Samoa",
  "100005": "Andorra",
  "100006": "Angola",
  "100007": "Anguilla",
  "100008": "Antarctica",
  "100009": "Antigua And Barbuda",
  "100010": "Argentina",
  "100011": "Armenia"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```

### City and Country List

This endpoint will return a combination from city and country list

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/disbursement/city-country-list' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Responses

- 200
```json
{
  "102": "Kab. Bekasi",
  "103": "Kab. Purwakarta",
  "106": "Kab. Karawang",
  "108": "Kab. Bogor",
  "109": "Kab. Sukabumi",
  "110": "Kab. Cianjur",
  "111": "Kab. Bandung",
  "112": "Kab. Sumedang",
  "113": "Kab. Tasikmalaya",
  "114": "Kab. Garut",
  "100000": "Afghanistan",
  "100002": "Albania",
  "100003": "Algeria/Aljazair",
  "100004": "America Samoa",
  "100005": "Andorra",
  "100006": "Angola",
  "100007": "Anguilla",
  "100008": "Antarctica",
  "100009": "Antigua And Barbuda",
  "100010": "Argentina",
  "100011": "Armenia"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```

## Agent Disbursement

Agent Money Transfer is a disbursement type of Special Money Transfer for companies who don’t hold a PJP license but want to provide disbursement service for its users.

### Create Agent Disbursement

This is the endpoint for creating disbursement for Agent that has been verified.

```bash
curl -L -X POST 'https://bigflip.id/big_sandbox_api/v2/agent-disbursements' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request

Header Parameters
- **Content-Type** (string required) Request content type application/x-www-form-urlencoded
- **idempotency-key** (string required) Only alphanumeric characters (A-Z, a-z, 0-9) and hyphens (-) are allowed.
- **X-TIMESTAMP** (string) Request timestamp. The format will follow the ISO8601 format.

Body (Required)
- **agent\_id** (integer required) Agent’s ID from Agent Verificcation API.
- **account\_number** (integer required) The account number of the recipient.
- **amount** (integer required) The amount of money to be disbursed
- **bank\_code** (string required) Bank code of the recipient bank.
- **direction** (string required) The direction of the transaction.
  - **Possible values:** \[`DOMESTIC_SPECIAL_TRANSFER`, `FOREIGN_INBOUND_SPECIAL_TRANSFER`\]
  - **Example:** `DOMESTIC_SPECIAL_TRANSFER`
- **remark** (string) Remark to be included in the transfer made to the recipient. Usually will appear as berita transfer or remark in the transfer receipt
- **beneficiary\_email** (string) List of the recipient emails.

#### Responses
- 200
```json
{
  "id": 1234567890123456800,
  "user_id": 20,
  "amount": 10000,
  "status": "PENDING",
  "reason": "asd",
  "timestamp": "2017-08-28T14:32:47Z",
  "bank_code": "bni",
  "account_number": "1122333300",
  "recipient_name": "John Doe",
  "sender_bank": "bri",
  "remark": "some remark",
  "receipt": "asdasdasdsa",
  "time_served": "0000-00-00T00:00:00Z",
  "bundle_id": 0,
  "company_id": 7,
  "recipient_city": 391,
  "created_from": "API",
  "direction": "DOMESTIC_TRANSFER",
  "sender": {
    "sender_name": "John Doe",
    "place_of_birth": 391,
    "date_of_birth": "1992-01-01",
    "address": "Some Address Street 123",
    "sender_identity_type": "nat_id",
    "sender_identity_number": "123456789",
    "sender_country": 100252,
    "job": "entrepreneur"
  },
  "fee": 1500,
  "beneficiary_email": "test@mail.com,user@mail.com",
  "idempotency_key": "idem-key-1",
  "is_virtual_account": false
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 404
```json
{
  "name": "Not Found",
  "status": 404,
  "message": "Agent not found"
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "account_number",
      "code": 1001,
      "message": "Account number cannot be empty"
    }
  ]
}
```

#### Callbacks

```POST  /your-callback-url```
Agent Disbursement callback will be sent to you if you transaction status is changed to DONE or CANCELLED. This callback is used for the V2 and V3 Disbursement. Please make sure that you have set the Transaction callback URL on the Flip for Business dashboard.

#### Callbacks Responses
URL must return a 200 HTTP Status Code. If the URL returns another HTTP Status Code or if our system doesn’t receive any response within 30 seconds (timeout), our system will retry the request 5 times, with a 2-minute interval for the transaction callback (Money Transfer, Accept Payment, International Transfer).

### Get Agent Disbursement List
Use this endpoint for obtaining all Agent’s disbursement data

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/agent-disbursements' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Query Parameters
- agent_id (integer) The agent ID that wants to be retrieved. If not provided, will return all agent disbursement for the company instead
- pagination (integer) The pagination of the result. Default value is 20
- page (integer) The page number of the result to be viewed.
- sort (string) Sort the result by the attribute. Use the attribute name (e.g sort=id) to sort in ascending order or dash+attribute name (e.g sort=-id) to sort in descending order.
- id (string) Flip's transaction ID
- amount (integer) Amount of the transaction
- status (string) Transaction status

#### Responses
- 200
```json
{
  "id": 1234567890123456800,
  "user_id": 20,
  "amount": 10000,
  "status": "PENDING",
  "reason": "asd",
  "timestamp": "2017-08-28T14:32:47Z",
  "bank_code": "bni",
  "account_number": "1122333300",
  "recipient_name": "John Doe",
  "sender_bank": "bri",
  "remark": "some remark",
  "receipt": "",
  "time_served": "0000-00-00T00:00:00Z",
  "bundle_id": 0,
  "company_id": 7,
  "recipient_city": 391,
  "created_from": "API",
  "direction": "DOMESTIC_TRANSFER",
  "sender": "null",
  "fee": 1500,
  "beneficiary_email": "test@mail.com,user@mail.com",
  "idempotency_key": "idem-key-1",
  "is_virtual_account": false
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "pagination",
      "code": 1032,
      "message": "Pagination should be a number and more than 0"
    }
  ]
}
```

### Get Agent Disbursement data by ID
An endpoint for obtaining the Agent’s disbursement data by it’s ID.

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/agent-disbursements/:transaction_id' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Path Parameters
- transaction_id (string required) Flip’s transaction id

#### Responses
- 200
```json
{
  "id": 1234567890123456800,
  "user_id": 20,
  "amount": 10000,
  "status": "PENDING",
  "reason": "asd",
  "timestamp": "2017-08-28T14:32:47Z",
  "bank_code": "bni",
  "account_number": "1122333300",
  "recipient_name": "John Doe",
  "sender_bank": "bri",
  "remark": "some remark",
  "receipt": "",
  "time_served": "0000-00-00T00:00:00Z",
  "bundle_id": 0,
  "company_id": 7,
  "recipient_city": 391,
  "created_from": "API",
  "direction": "DOMESTIC_TRANSFER",
  "sender": "null",
  "fee": 1500,
  "beneficiary_email": "test@mail.com,user@mail.com",
  "idempotency_key": "idem-key-1",
  "is_virtual_account": false
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 404
```json
{
  "name": "Not Found",
  "status": 404,
  "message": "Agent disbursement not found"
}
```
- 422
```json
{
  "code": "disbursement_id_not_found",
  "errors": [
    {
      "attribute": "id",
      "code": 1072,
      "message": "Disbursement not found"
    }
  ]
}
```

### Create Agent Identity
An endpoint to create company’s user (Agent) in Flip.

```bash
curl -L -X POST 'https://bigflip.id/big_sandbox_api/v2/agents' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Header Parameters
- Content-Type (string required) Request content type application/x-www-form-urlencoded.

Body (required)
- name (string required) Agent’s full name.
- identity_type (string required) Type of identity.
  - Possible values: [ktp, passport]
- identity_number (string required) Identity number based on the type chosen.
- birth_date (string required) Agent’s birth date. DD-MM-YYYY format
- birth_place (string required) Agent’s birth place.
- country_id (string required) Agent’s country code based on the identity chosen. Available values can be retrieved from the country list API here
- province_id (integer required) Agent’s province code based on the identity chosen. Available values can be retrieved from the province list API here.
- city_id (integer required) Agent’s city code based on the identity chosen. Available values can be retrieved from the city list API here.
- district_id (integer required) Agent’s district code based on the identity chosen. Available values can be retrieved from the district list API here.
- address (string required) Agent’s address based on the identity chosen.
- gender (string required) Agent’s gender.
  - Possible values: [male, female]
- occupation (string required) Agent’s job.
  - Possible values: [housewife, entrepreneur, private_employee, government_employee, foundation_board, indonesian_migrant_worker, company, others]
- phone_number (string required) Agent’s phone number. It must be the one that has been verified by the company.
-use_identity_address (integer) A flag to set if the current residential address of the Agent is the same as the identity address. 0 is false, 1 is true.
  - Possible values: [0, 1]
- residence_country_id (integer) Agent’s current residential address country code. Available values can be retrieved from the country list API here.
- residence_province_id (integer) Agent’s current residential address province code. Available values can be retrieved from the province list API here.
- residence_city_id (integer) Agent’s current residential address city code. Available values can be retrieved from the city list API here.
- residence_district_id (integer) Agent’s current residential address district code. Available values can be retrieved from the district list API here.
- residence_address (string) Agent’s current residential address.
- email (string) Agent’s email.

#### Responses
- 200
```json
{
  "id": 1234567890123456800,
  "company_id": 20,
  "name": "John Doe",
  "identity_type": "ktp",
  "identity_number": "1234567890123456",
  "birth_place": "Kota Depok",
  "birth_date": "31-10-1990",
  "gender": "male",
  "country_id": 1,
  "country_name": "Indonesia",
  "province_id": 12,
  "province_name": "Jawa Barat",
  "city_id": 12,
  "city_name": "Kota Depok",
  "district_id": 1234,
  "district_name": "Sukmajaya",
  "address": "Jalan Margonda Raya",
  "residence_country_id": 1,
  "residence_country_name": "Indonesia",
  "residence_province_id": 12,
  "residence_province_name": "Jawa Barat",
  "residence_city_id": 128,
  "residence_city_name": "Kota Depok",
  "residence_district_id": 1234,
  "residence_district_name": "Sukmajaya",
  "residence_address": "Jalan Margonda Raya",
  "occupation": "entrepreneur",
  "phone_number": "+628123456789",
  "email": "example@mail.com",
  "kyc_status": "BASIC_DATA"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "name",
      "code": 1001,
      "message": "name cannot be empty"
    }
  ]
}
```


### Update Agent Identity
Use this endpoint to update data of the Agent.

```bash
curl -L -X PUT 'https://bigflip.id/big_sandbox_api/v2/agents/:agent_id' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Path Parameters
- agent_id (string required) Flip’s Agent id

#### Body (required)
- name (string) Agent’s full name.
- identity_type (string) Type of identity.
  - Possible values: [ktp, passport]
- identity_number (string) Identity number based on the type chosen.
- birth_date (string) Agent’s birth date. DD-MM-YYYY format
- birth_place (string) Agent’s birth place.
- country_id (string) Agent’s country code based on the identity chosen. Available values can be retrieved from the country list API here
- province_id (integer) Agent’s province code based on the identity chosen. Available values can be retrieved from the province list API here.
- city_id (integer) Agent’s city code based on the identity chosen. Available values can be retrieved from the city list API here.
- district_id (integer) Agent’s district code based on the identity chosen. Available values can be retrieved from the district list API here.
- address (string) Agent’s address based on the identity chosen.
- gender (string) Agent’s gender.
  - Possible values: [male, female]
- occupation (string) Agent’s job.
  - Possible values: [housewife, entrepreneur, private_employee, government_employee, foundation_board, indonesian_migrant_worker, company, others]
- phone_number (string) Agent’s phone number. It must be the one that has been verified by the company.
- use_identity_address (integer) A flag to set if the current residential address of the Agent is the same as the identity address. 0 is false, 1 is true.
  - Possible values: [0, 1]
- residence_country_id (integer) Agent’s current residential address country code. Available values can be retrieved from the country list API here.
- residence_province_id (integer) Agent’s current residential address province code. Available values can be retrieved from the province list API here.
- residence_city_id (integer) Agent’s current residential address city code. Available values can be retrieved from the city list API here.
- residence_district_id (integer) Agent’s current residential address district code. Available values can be retrieved from the district list API here.
- residence_address (string) Agent’s current residential address.
- email (string) Agent’s email.

#### Responses
- 200
```json
{
  "id": 1234567890123456800,
  "company_id": 20,
  "name": "John Doe",
  "identity_type": "ktp",
  "identity_number": "1234567890123456",
  "birth_place": "Kota Depok",
  "birth_date": "31-10-1990",
  "gender": "male",
  "country_id": 1,
  "country_name": "Indonesia",
  "province_id": 12,
  "province_name": "Jawa Barat",
  "city_id": 12,
  "city_name": "Kota Depok",
  "district_id": 1234,
  "district_name": "Sukmajaya",
  "address": "Jalan Margonda Raya",
  "residence_country_id": 1,
  "residence_country_name": "Indonesia",
  "residence_province_id": 12,
  "residence_province_name": "Jawa Barat",
  "residence_city_id": 128,
  "residence_city_name": "Kota Depok",
  "residence_district_id": 1234,
  "residence_district_name": "Sukmajaya",
  "residence_address": "Jalan Margonda Raya",
  "occupation": "entrepreneur",
  "phone_number": "+628123456789",
  "email": "example@mail.com",
  "kyc_status": "BASIC_DATA"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "name",
      "code": 1001,
      "message": "name cannot be empty"
    }
  ]
}
```

### Get Agent Identity
An endpoint for obtaining the Agent identity data.

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/agents/:agent_id' \
-H 'Accept: application/json; charset=UTF-8' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Path Parameters
- agent_id (string required) Flip’s Agent id

#### Responses
- 200
```json
{
  "id": 1,
  "company_id": 20,
  "name": "John Doe",
  "identity_type": "ktp",
  "identity_number": "1234567890123456",
  "phone_number": "+628123456789",
  "email": "example@mail.com",
  "kyc_status": "APPROVED",
  "rejected_reason_code": null,
  "rejected_reason": "",
  "status": "ACTIVE",
  "created_at": "2022-01-01 13:00:00"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 404
```json
{
  "name": "Not Found",
  "message": "Agent not found",
  "status": 404
}
```

### AGENT VERIFICATION (KYC PART)

#### Upload Agent Identity Image
This is an endpoint for uploading the created Agent’s identity image. The identity image will be used by Flip for verifiying the agent data.

```bash
curl -L -X PUT 'https://api.flip.id/kyc-sandbox/api/v1/users/:agent_id/identities' \
-H 'Content-Type: multipart/form-data' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

###### Request
Path Parameters
- agent_id (string required) The ID of the agent

Header Parameters
- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".

Body (required)
- user_type (string required) The value should be 1 (user type Agent)
- image (string <binary> required) Image file that wants to be uploaded.
  - Validation:
    ```Size less than 2MB
    Dimension between 256 (W) x 256 (H) and 4096 (W) x 4096 (H)
    File type should be png, jpg, or jpeg
    Image should be uploaded right from Camera app (not Gallery or File or Document app)```
- identity_type (string required) Type of identity. Accepted values "1" National Id Card or KTP in Indonesia "2" Passport
- selfie (string) Flag denotes the uploaded file is the identity image or selfie with identity image. Validation, accepted value are as follows: - 0: False (default). Denotes that the uploaded file is identity image. - 1: True. Denotes that the uploaded file is selfie with identity image.

##### Responses
- 200
```json
{
  "image_url": "someurl.png"
}
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```

#### Upload KYC Documents

This is an endpoint for uploading supporting documents other than the identity image. Supporting documents could be passport, student card, employee card, driving license, etc. At least 1 image should be sent via this API. Image validations are as follows:
- Size less than 2MB
- Dimension between 256 (W) x 256 (H) and 4096 (W) x 4096 (H)
- File type should be png, jpg, or jpeg
- Image should be uploaded right from Camera app (not Gallery or File or Document app)

```bash
curl -L -X POST 'https://api.flip.id/kyc-sandbox/api/v1/documents' \
-H 'Content-Type: multipart/form-data' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Header Parameters
- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".

##### Body (required)
- user_id (string required) The ID of the user Agent, the value should be numeric
- user_type (integer required) The type of user for Agent, the value is 1
- student_card (string<binary>) The student's card image file.
- student_card_selfie (string<binary>) A selfie with the student's card.
- employee_card (string<binary>) The employee's card image file.
- employee_card_selfie (string<binary>) A selfie with the employee's card.
- last_certificate (string<binary>) The last educational certificate image file.
- last_certificate_selfie (string<binary>) A selfie with the last educational certificate.
- passport (string<binary>) The passport image file.
- passport_selfie (string<binary>) A selfie with the passport.
- family_card (string<binary>) The family card image file.
- family_card_selfie (string<binary>) A selfie with the family card.
- driving_license (string<binary>) The driving license image file.
- driving_license_selfie (string<binary>) A selfie with the driving license.

##### Responses
- 200
```json
[
  {
    "id": 1,
    "type": 1,
    "selfie": false,
    "path": "some/path/url/image.png",
    "created_at": "2022-01-02T15:38:49.317601182+07:00",
    "updated_at": "2022-01-02T15:38:49.317601182+07:00"
  }
]
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```

#### Submit KYC Information

Submit the KYC information for a specific user agent

```bash
curl -L -X PUT 'https://api.flip.id/kyc-sandbox/api/v1/users/:agent_id/submit' \
-H 'Content-Type: multipart/form-data' \
-H 'Accept: application/json'
```

##### Request
Path Parameters
- agent_id (string required) The ID of the agent.

Header Parameters
- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".

##### Body (required)
- user_type (integer required) Input 1 for The user type is Agent

##### Responses
- 200
```json
{
  "message": "KYC submission success"
}
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```

#### Update User Agent Identity
An endpoint for resubmit the Agent’s identity data.

```bash
curl -L -X PUT 'https://api.flip.id/kyc-sandbox/api/v1/kyc-sandbox/api/v1/users/:agent_id/repair' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request

Path Parameters
- agent_id (string required) The agent ID of the user.

Header Parameters

- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".

Body
- user_type ((integer required)) Input 1 for The user type is Agent
    Example: 1
- name (string) Alphanumeric Agent's full name
  - Possible values: non-empty and <= 50 characters
- identity_type (string) Type of Identity. Accept value are as follow 1 for (National Id Card/KTP), 2 is Passport
- identity_number (string) Identity number based on the identity_type chosen.
- birth_date (string<date>) Agent's Birth Date; The format is DD-MM-YYYY
- birth_place (string) Agent’s birth place.
  - Possible values: <= 255 characters
- country_id (string) Agent’s country code based on the identity chosen. Available values can be retrieved from the country list API here.
- province_id (string) Agent’s province code based on the identity chosen. Available values can be retrieved from the province list API here.
- city_id (string) Agent’s city code based on the identity chosen. Available values can be retrieved from the city list API here.
- district_id (string) Agent’s district code based on the identity chosen. Available values can be retrieved from the district list API here.
- address (string) Agent’s address based on the identity chosen. Allows Alphanumeric, numbers, spaces, periods, hyphens, slashes, and parentheses.
  - Possible values: >= 10 characters and <= 300 characters, Value must match regular expression ^[a-zA-Z0-9\s\.\-\/\(\)]+$
- gender (string) Agent’s gender. Accepted value are as follows 1 for Male, 2 for Female.
- occupation (string) Agent’s job. Accepted value are as follows housewife, entrepreneur, private_employee, government_employee, foundation_board for People who work at foundation as an employee, indonesian_migrant_worker Also known as TKI, company If sender is a company, not individual, others
- phone_number (string) Agent’s phone number. It must be the one that has been verified by the company.
- user_identity_address (string) A flag to set if the current residential address of the Agent is the same as the identity address. Value 0 for false, `1`` for true
    email
    string<Agent's email address>
- residence_country_id (string) Agent’s Country id code based on the Agent current residence. Available values can be retrieved from the Country Id list API
- residence_province_id (string) Agent’s Province id code based on the Agent current residence. Available values can be retrieved from the Province Id list API
- residence_city_id (string) Agent’s City Id code based on the Agent current residence. Available values can be retrieved from the City Id list API
- residence_district_id (string) Agent’s District Id code based on the Agent current residence. Available values can be retrieved from the District Id list API
- residence_address (string) Agent’s address based on the Agent current address. Allows Alphanumeric, numbers, spaces, periods, hyphens, slashes, and parentheses.

##### Response
- 200
```json
{
  "user_id": 1,
  "user_type": 1,
  "name": "John Smith",
  "birth_place": "Kota Depok",
  "birth_date": "1990-10-31T00:00:00Z",
  "gender": 1,
  "status": 20,
  "basic_data_filled": true,
  "identity_type": 1,
  "nik": "1234567890123456",
  "passport_number": null,
  "occupation": "entrepreneur",
  "country_id": 1,
  "province_id": 12,
  "city_id": 184,
  "district_id": 1234,
  "address": "Jalan Margonda Raya",
  "residence_country_id": 1,
  "residence_province_id": 12,
  "residence_city_id": 128,
  "residence_district_id": 1234,
  "residence_address": "Jalan Margonda Raya",
  "created_at": "2022-04-20T14:37:07+07:00",
  "updated_at": "2022-04-21T13:48:05+07:00"
}
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```

#### Repair Identity Image

Allows an agent to upload a new photo indentity for a user.

```bash
curl -L -X PUT 'https://api.flip.id/kyc-sandbox/api/v1/users/:agent_id/repairPhoto' \
-H 'Content-Type: multipart/form-data' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Path Parameters
- agent_id (string required) The ID of the agent.

Header Parameters
- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".

Body (required)
- user_type (integer required) The type of user. Example 1
- image (string<binary> required) The image file to be uploaded.

##### Responses
- 200
```json
{
  "image_url": "someurl.png"
}
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```

#### Update Agent Selfie Photo
This API use to upload a new selfie for a user.

```bash
curl -L -X PUT 'https://api.flip.id/kyc-sandbox/api/v1/users/:agent_id/repairSelfie' \
-H 'Content-Type: multipart/form-data' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Path Parameters
- agent_id (string required) The ID of the agent.

Header Parameters
- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".

Body required
- user_type (integer required) The type of user. Example 1
- image (string<binary> required) The selfie image file to be uploaded.

##### Responses

- 200
```json
{
  "image_url": "someurl.png"
}
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```

#### Get List of Countries

Retrieve a list of countries based on the user type.

```bash
curl -L 'https://api.flip.id/kyc-sandbox/api/v1/countries' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Query Parameters
- user_type (integer required) The type of user. Example 1

Header Parameters
- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".

##### Responses
- 200
```json
{
  "countries": [
    {
      "id": 1,
      "name": "Indonesia"
    },
    {
      "id": 2,
      "name": "Malaysia"
    }
  ]
}
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```
#### Get List of Provinces
Retrieve a list of provinces based on the user type and country ID.
```bash
curl -L 'https://api.flip.id/kyc-sandbox/api/v1/provinces' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Query Parameters
- us (integer required) The type of user. Example 1
- country_id (integer) The ID of the country.

Header Parameters
- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".
- 
##### Responses
- 200
```json
{
  "provinces": [
    {
      "id": 1,
      "name": "West Java"
    },
    {
      "id": 2,
      "name": "Central Java"
    }
  ]
}
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```
#### Get List of Cities
Retrieve a list of cities based on the user type and province ID.
```bash
curl -L 'https://api.flip.id/kyc-sandbox/api/v1/cities' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Query Parameters
- user_type (integer required) The type of user. Example 1
- province_id (integer) The ID of the province.

Header Parameters
- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".

##### Responses
- 200
```json
{
  "cities": [
    {
      "id": 1,
      "name": "Depok"
    },
    {
      "id": 2,
      "name": "Jakarta"
    }
  ]
}
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```
#### Get List of Districts
Retrieve a list of districts based on the user type and city ID.

```bash
curl -L 'https://api.flip.id/kyc-sandbox/api/v1/districts' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Query Parameters
- user_type (integer required) The type of user. Example 1
- city_id (string) The ID of the city. Use null if not available.

Header Parameters
- Request-ID (string required) A unique identifier for the request, used for tracking and troubleshooting purposes. In case of any errors, Flip can use this value to trace and investigate the specific request. The Request-ID will be formed of bigflip-{uuid}, where the “uuid” (Universally unique identifier) has to be generated on your end. Example: "Request-ID: bigflip-47EB7F57-5565-4BF0-B9DD-46C6268CEE71".

##### Responses
- 200
```json
{
  "districts": [
    {
      "id": 1,
      "name": "Sukmajaya"
    },
    {
      "id": 2,
      "name": "Beji"
    }
  ]
}
```
- 401
```json
{
  "errors": [
    {
      "code": 401,
      "message": "Invalid Auth"
    }
  ]
}
```

## Accept Payment
Hi, Welcome to Flip for Business Accept Payment APIs ! Flip for Business - will help you to accept payment from your customers. You can accept payments from your customers using various payment methods like Bank Transfers, Virtual Accounts, E-Wallets, QRIS, Credit Cards and Retail methods. All payment links, payment transactions, and/or the details can be monitored through the Flip for Business dashboard and various API endpoints. You can integrate with Accept Payment APIs depending on the flow that you want for your customers.

### Create Bill Accept Payment V3
An endpoint to create a payment/bill link

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v3/pwf/bill' \
-H 'Content-Type: application/json' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+' \
--data-raw '{
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 30000,
  "expired_date": "2024-12-30 15:50",
  "redirect_url": "https://someurl.com",
  "reference_id": "MerchantRefID732498",
  "is_address_required": false,
  "is_phone_number_required": false,
  "step": "direct_api",
  "sender_name": "Budi",
  "sender_email": "budi@flip.id",
  "sender_phone_number": "628675647587",
  "sender_address": "Jl. Kebagusan",
  "sender_bank": "mandiri",
  "sender_bank_type": "virtual_account",
  "customized_va_unique_numbers": {
    "mandiri": "80256241"
  },
  "sub_merchant_code": "SUBMERCHANT001",
  "item_details": [
    {
      "id": "SKU017",
      "name": "test product 17",
      "price": 50000,
      "quantity": 1,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image18.png"
    }
  ]
}'
```

#### Request
Body
```json
{
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 30000,
  "expired_date": "2024-12-30 15:50",
  "redirect_url": "https://someurl.com",
  "reference_id": "MerchantRefID732498",
  "is_address_required": false,
  "is_phone_number_required": false,
  "step": "direct_api",
  "sender_name": "Budi",
  "sender_email": "budi@flip.id",
  "sender_phone_number": "628675647587",
  "sender_address": "Jl. Kebagusan",
  "sender_bank": "mandiri",
  "sender_bank_type": "virtual_account",
  "customized_va_unique_numbers": {
    "mandiri": "80256241"
  },
  "sub_merchant_code": "SUBMERCHANT001",
  "item_details": [
    {
      "id": "SKU017",
      "name": "test product 17",
      "price": 50000,
      "quantity": 1,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image18.png"
    }
  ]
}

```

#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50",
  "created_from": "API",
  "status": "ACTIVE",
  "step": "checkout",
  "is_address_required": false,
  "is_phone_number_required": false,
  "company_code": "companytest",
  "product_code": "coffee-table-6925",
  "reference_id": "MerchantRefId7359",
  "sub_merchant_code": "SUBMERCHANT001",
  "item_details": [
    {
      "id": "SKU017",
      "name": "test product 17",
      "price": 5000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image17.png"
    }
  ]
}
```
- 200 Checkout Step Example
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50:00",
  "created_from": "API",
  "status": "ACTIVE",
  "is_address_required": false,
  "is_phone_number_required": false,
  "step": "checkout",
  "company_code": "companytest",
  "product_code": "coffee-table-6925",
  "reference_id": "MerchantRefId7359",
  "item_details": [
    {
      "id": "SKU017",
      "name": "test product 17",
      "price": 5000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image17.png"
    },
    {
      "id": "SKU016",
      "name": "test product 18",
      "price": 10000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image18.png"
    }
  ]
}
```
- 200 Checkout Seamless Example
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50:00",
  "created_from": "API",
  "status": "ACTIVE",
  "is_address_required": false,
  "is_phone_number_required": false,
  "step": "checkout_seamless",
  "company_code": "companytest",
  "product_code": "coffee-table-6925",
  "reference_id": "MerchantRefId7359",
  "customer": {
    "name": "Customer a",
    "email": "customer@gmail.com",
    "address": "Jl. Imam Bonjol No.39, Jakarta.",
    "phone": "+62888888888"
  },
  "item_details": [
    {
      "id": "SKU017",
      "name": "test product 17",
      "price": 5000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image17.png"
    },
    {
      "id": "SKU016",
      "name": "test product 18",
      "price": 10000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image18.png"
    }
  ]
}
```
- 200 Checkout Direct API Example
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50:00",
  "created_from": "API",
  "status": "ACTIVE",
  "is_address_required": false,
  "is_phone_number_required": false,
  "step": "direct_api",
  "company_code": "companytest",
  "product_code": "coffee-table-6925",
  "reference_id": "MerchantRefId7359",
  "customer": {
    "name": "Customer a",
    "email": "customer@gmail.com",
    "address": "Jl. Imam Bonjol No.39, Jakarta.",
    "phone": "+62888888888"
  },
  "item_details": [
    {
      "id": "SKU017",
      "name": "test product 17",
      "price": 5000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image17.png"
    },
    {
      "id": "SKU016",
      "name": "test product 18",
      "price": 10000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image18.png"
    }
  ],
  "bill_payment": {
    "id": "62d8ddde3e10b",
    "amount": 50000,
    "unique_code": 0,
    "status": "PENDING",
    "sender_bank": "mandiri",
    "sender_bank_type": "virtual_account",
    "receiver_bank_account": {
      "account_number": "3453280274531212",
      "account_type": "virtual_account",
      "bank_code": "mandiri",
      "account_holder": "Customer A"
    },
    "user_address": "Jl. Imam Bonjol No.39, Jakarta.",
    "user_phone": "+62888888888",
    "created_at": 1658379743
  },
  "payment_url": "https://flip.id/pwf/transaction/consolidated?redirected_from=internal&id=62d8ddde3e10b"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "title",
      "code": 1043,
      "message": "Param title is required"
    }
  ]
}
```

#### Callbacks
```POST acceptPaymentCallback```

```POST /your-callback-url```

#### Callbacks Responses

URL must return a 200 HTTP Status Code. If the URL returns another HTTP Status Code or if our system doesn’t receive any response within 30 seconds (timeout), our system will retry the request 5 times, with a 2-minute interval for the transaction callback (Money Transfer, Accept Payment, International Transfer).

Accept payment callback will be sent to you if there is a payment status that changed to SUCCESSFUL, CANCELLED, or FAILED. Please make sure that you have set the Accept Payment callback URL on the Flip for Business dashboard.

### Get All Bill V3
An endpoint to get all existing payment links
```bash
curl -L 'https://bigflip.id/big_sandbox_api/v3/pwf/bill' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request

#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50",
  "created_from": "API",
  "status": "ACTIVE",
  "step": "checkout",
  "is_address_required": false,
  "is_phone_number_required": false,
  "company_code": "companytest",
  "product_code": "coffee-table-6925",
  "reference_id": "MerchantRefId7359",
  "sub_merchant_code": "SUBMERCHANT001",
  "item_details": [
    {
      "id": "SKU017",
      "name": "test product 17",
      "price": 5000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image17.png"
    }
  ]
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
-422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Get Bill / Payment Link V3
An endpoint to get a specific payment link.

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v3/pwf/:bill_id/bill' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Path Parameters
- bill_id (string required) Flip’s bill link id

#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50",
  "created_from": "API",
  "status": "ACTIVE",
  "step": "checkout",
  "is_address_required": false,
  "is_phone_number_required": false,
  "company_code": "companytest",
  "product_code": "coffee-table-6925",
  "reference_id": "MerchantRefId7359",
  "sub_merchant_code": "SUBMERCHANT001",
  "item_details": [
    {
      "id": "SKU017",
      "name": "test product 17",
      "price": 5000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image17.png"
    }
  ]
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Edit Bill / Payment Link V3
An endpoint to edit a payment/bill link. Only bill created with checkout or checkout_seamless step can be edited.

```bash
curl -L -X PUT 'https://bigflip.id/big_sandbox_api/v3/pwf/:bill_id/bill' \
-H 'Content-Type: application/json' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+' \
-d '{
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 50000,
  "expired_date": "2024-12-30 21:00",
  "redirect_url": "https://someurl.com",
  "status": "INACTIVE",
  "is_address_required": true,
  "is_phone_number_required": true
}'
```

#### Request
Path Parameters
- bill_id string required Flip’s bill link id

Body required

- title string The title of the bill.
  - Example: Coffee Table
- type string Bill type. For bill created with step 3 only SINGLE is permissible.
  - Possible values: [SINGLE, MULTIPLE]
  - Example: SINGLE
- amount integer Payment amount.
  - Example: 50000
- expired_date string<date-time> Bill expiry date. The bill can’t be used any more beyond the expiry date. Format YYYY-MM-DD HH:mm.
  - Example: 2024-12-30 21:00
- redirect_url string Redirect URL after payment is success.
  - Example: https://someurl.com
- status string Bill activation status
  - Possible values: [ACTIVE, INACTIVE]
  - Example: INACTIVE
- is_address_required boolean A flag if user needs to input their address when creating payment.
- is_phone_number_required boolean A flag if user needs to input their phone number when creating payment.

#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50",
  "created_from": "API",
  "status": "ACTIVE",
  "step": "checkout",
  "is_address_required": false,
  "is_phone_number_required": false,
  "company_code": "companytest",
  "product_code": "coffee-table-6925",
  "reference_id": "MerchantRefId7359",
  "sub_merchant_code": "SUBMERCHANT001",
  "item_details": [
    {
      "id": "SKU017",
      "name": "test product 17",
      "price": 5000,
      "quantity": 2,
      "desc": "product test",
      "image_url": "http://www.merchant.com/image17.png"
    }
  ]
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Get Payment V3
An endpoint to get all payment transaction(s) from a specific bill link.

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v3/pwf/:bill_id/payment' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Path Parameters
- bill_id (string required) Flip’s bill link id

Query Parameters
- start_date (string) Starting date of the data. Example "2020-01-01"
- end_date (string) Ending date of the data. Example "2020-12-12". End date must be greater than start_date.
- pagination (integer) Pagination of the data.
- page (integer) The desired page of the data pagination.
- sort_by (string) Sort the result by the attribute. You can sort by
  - Possible values: [id, bill_link, bill_title, sender_bank, amout, created_at]
- sort_type (string) You can sort in
  - Possible values: [sort_desc, sort_asc]

#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "total_data": 2,
  "data_per_page": 2,
  "total_page": 1,
  "page": 1,
  "data": [
    {
      "id": "PGPWF3453271107384587",
      "link_id": 2502091430251230000,
      "bill_link": "flip.id/$companyname/#coffeetable",
      "bill_title": "Coffee Table",
      "sender_name": "John Smith",
      "sender_bank": "mandiri",
      "sender_bank_type": "virtual_account",
      "virtual_account_number": "8902290270097932",
      "amount": 900000,
      "status": "PENDING",
      "settlement_status": "Pending",
      "reference_id": "null",
      "payment_url": "https://flip.id/pwf/transaction/consolidated?redirected_from=internal&id=1236",
      "created_at": "2021-02-03 14:57:44",
      "completed_at": "null",
      "settlement_date": "null",
      "item_details": [
        {}
      ]
    }
  ]
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Get All Payment V3
An endpoint to get all existing payment transactions.

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v3/pwf/payment' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Query Parameters
- start_date (string) Starting date of the data. Example "2020-01-01".
- end_date (string) Ending date of the data. Example "2020-12-12". End date must be greater than start_date.
- pagination (integer) Pagination of the data.
- page (integer) The desired page of the data pagination.
- sort_by (string) Sort the result by the attribute. You can sort by
  - Possible values: [id, bill_link, bill_title, sender_bank, amount, created_at]
- sort_type (string) You can sort in
  - Possible values: [sort_desc, sort_asc]
- reference_id (string) Reference that is provided by merchant

Header Parameters
- Content-Type (string required) Request content type application/json
    
#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "total_data": 2,
  "data_per_page": 2,
  "total_page": 1,
  "page": 1,
  "data": [
    {
      "id": "PGPWF3453271107384587",
      "link_id": 2502091430251230000,
      "bill_link": "flip.id/$companyname/#coffeetable",
      "bill_title": "Coffee Table",
      "sender_name": "John Smith",
      "sender_bank": "mandiri",
      "sender_bank_type": "virtual_account",
      "virtual_account_number": "8902290270097932",
      "amount": 900000,
      "status": "PENDING",
      "settlement_status": "Pending",
      "reference_id": "null",
      "payment_url": "https://flip.id/pwf/transaction/consolidated?redirected_from=internal&id=1236",
      "created_at": "2021-02-03 14:57:44",
      "completed_at": "null",
      "settlement_date": "null",
      "item_details": [
        {}
      ]
    }
  ]
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Generate Settlement Report API
An endpoint to generate settlement report
```bash
curl -L 'https://bigflip.id/big_sandbox_api/v3/settlement-report/generate' \
-H 'Content-Type: application/json' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+' \
-d '{
  "settlement_date_start": "2024-01-01",
  "settlement_date_end": "2024-01-09"
}'
```

#### Request
Body required
- settlement_date_start (string) Start date of the settlement report. Format YYYY-MM-DD.
  - Example: 2024-01-01
- settlement_date_end (string) End date of the settlement report. Format YYYY-MM-DD.
  - Example: 2024-01-09

#### Responses
- 200
```json
{
  "request_id": "01d2b98a9af44d848a1f05485dc96377"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "settlement_date_start",
      "code": 4024,
      "message": "Settlement date start format must be YYYY-MM-DD."
    },
    {
      "attribute": "settlement_date_end",
      "code": 4025,
      "message": "Settlement date end format must be YYYY-MM-DD."
    }
  ]
}
```

### Check Settlement Report Status API
An endpoint to check the status of the settlement report
```bash
curl -L 'https://bigflip.id/big_sandbox_api' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Query Parameters
- request_id (string) The request ID of the settlement report. Obtained from Generate Settlement Report API.
- disbursement_id (string) The disbursement ID of the settlement report. Obtained from Flip for Business Dashboard.

#### Responses
- 200
```json
{
  "request_id": "01d2b98a9af44d848a1f05485dc96377",
  "disbursement_id": 0,
  "status": "completed",
  "file_url": "https://storage.googleapis.com/flip-merchant-settlement/Jan2025%20-%2009Apr2025%29-1746414026.csv?X-Goog-Algorithm=GOOG4-RSA-SHA256&X-Goog-Credential=b2b-accept-payments-service%40flip-stg-common.iam.gserviceaccount.com%2F20250506%2Fauto%2Fstorage%2Fgoog4_request&X-Goog-Date=20250506T043052Z&X-Goog-Expires=899&X-Goog-Signature=405e7371c31a8e57a7beef9718ce21dd192ec2ebb8570261c785f61d6ae153645453268a360fe753b30fce82fc53bf609d767b9b9e4a433550fc789261539cf2051c52c880417b284bd33985abc9d37ec1477a7bdf4dfce78ec7fab0f34d08752dfa5a10276f24dadf1410ea5bbc23065280ac0d45aa6a5352a66a7957fb258aa3b574bd4c1cd5a5af2e461d40391cd5b952bac746c2c528c2d1c5c293d4c47f0c0bc12cf905b7eec97f3e431df28a3982a43801a4367d8e69fddde6535c9ff663feb6cbcb2a8f5cda85689c3fc4570a864d40c5afad022778267a5d72b3221d65912199c54b8047bea72da00f508a916306336a84b2eda8c73dda0b2e0c5dd2&X-Goog-SignedHeaders=host"
}
```
- 200 Pending
```json
{
  "request_id": "01d2b98a9af44d848a1f05485dc96377",
  "disbursement_id": 0,
  "status": "pending",
  "file_url": "null"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "settlement_file_url",
      "code": 4109,
      "message": "No settlement file request found for given request"
    }
  ]
}
```

### Create Bill
An endpoint to create a payment/bill link
```bash
curl -L -X POST 'https://bigflip.id/big_sandbox_api/v2/pwf/bill' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Body required

- title (string required) The title of the bill.
- type (string required) Bill type. For bill created with step 3 only SINGLE is permissible. Possible values: [SINGLE, MULTIPLE]
- amount (integer) Payment amount, minimum Rp10.000. Leave blank if want to set a flexible amount. Optional for bill created with Step 1 and mandatory for bill created with Step 2/ Step 3.
- expired_date (string) Bill expiry date. The bill can’t be used any more beyond the expiry date. Format YYYY-MM-DD HH:mm
- redirect_url (string) Redirect URL after payment is success.
- is_address_required (integer) A flag if user needs to input their address when creating payment. 0 is false (default)
- is_phone_number_required (integer) A flag if user needs to input their address when creating payment. 0 is false (default)
- step (integer required) Which step the customers will be redirected to when opening the payment link.
  - 1: input-data
  - 2: payment-method
  - 3: payment-confirmation
- sender_name (string) Name of the Customer.
- sender_email (string) Email of the Customer.
- sender_phone_number (string) Phone number of the Customer.
- sender_address (string) Address of the Customer.
- sender_bank (string) Bank that is used for the payment. Value will be bank_code of Flip.
- sender_bank_type (string)
  - bank_account: for payment method using bank transfer
  - virtual_account: payment method using virtual account
  - wallet_account: payment method using E-Wallets
  - online_to_offline_account: payment method using retail store (Alfamart)
  - credit_card_account: payment method using credit card
  - Possible values: [bank_account, virtual_account, wallet_account, online_to_offline_account, credit_card_account]
#### Responses
- 200 Step 1
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50:00",
  "created_from": "API",
  "status": "ACTIVE",
  "is_address_required": 0,
  "is_phone_number_required": 0,
  "step": 1
}
```
- 200 Step 2
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50:00",
  "created_from": "API",
  "status": "ACTIVE",
  "is_address_required": 0,
  "is_phone_number_required": 0,
  "step": 2,
  "customer": {
    "name": "Customer a",
    "email": "customer@gmail.com",
    "address": "Jl. Imam Bonjol No.39, Jakarta.",
    "phone": "+62888888888"
  }
}
```
- 200 Step 3
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$autobisonmaster/#testpgpayment303-5",
  "title": "Test PG Payment 303",
  "type": "SINGLE",
  "amount": 50000,
  "redirect_url": "",
  "expired_date": null,
  "created_from": "API",
  "status": "ACTIVE",
  "is_address_required": 0,
  "is_phone_number_required": 0,
  "step": 3,
  "customer": {
    "name": "Customer A",
    "email": "customer@gmail.com",
    "address": "Jl. Imam Bonjol No.39, Jakarta.",
    "phone": "+62888888888"
  },
  "bill_payment": {
    "id": "62d8ddde3e10b",
    "amount": 50000,
    "unique_code": 0,
    "status": "PENDING",
    "sender_bank": "mandiri",
    "sender_bank_type": "virtual_account",
    "receiver_bank_account": {
      "account_number": "3453280274531212",
      "account_type": "virtual_account",
      "bank_code": "mandiri",
      "account_holder": "Customer A"
    },
    "user_address": "Jl. Imam Bonjol No.39, Jakarta.",
    "user_phone": "+62888888888",
    "created_at": 1658379743
  },
  "payment_url": "https://flip.id/pwf/transaction/consolidated?redirected_from=internal&id=62d8ddde3e10b"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "title",
      "code": 1043,
      "message": "Param title is required"
    }
  ]
}
```

#### Callbacks
```POST /your-callback-url```
Accept payment callback will be sent to you if there is a payment status that changed to SUCCESSFUL, CANCELLED, or FAILED. Please make sure that you have set the Accept Payment callback URL on the Flip for Business dashboard.

#### Callbacks Responses
URL must return a 200 HTTP Status Code. If the URL returns another HTTP Status Code or if our system doesn’t receive any response within 30 seconds (timeout), our system will retry the request 5 times, with a 2-minute interval for the transaction callback (Money Transfer, Accept Payment, International Transfer).


### Get All Bills

```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/pwf/bill' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request

#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50",
  "created_from": "API",
  "status": "ACTIVE",
  "is_address_required": 0,
  "is_phone_number_required": 0,
  "step": 1
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422 
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Edit Bill / Payment Link
An endpoint to edit a payment/bill link
```bash
curl -L -X PUT 'https://bigflip.id/big_sandbox_api/v2/pwf/:bill_id/bill' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Path Parameters

    bill_id
    (string required)

    Flip’s bill link id

    application/x-www-form-urlencoded

Body required
- title (string) The title of the bill.
- type (string) Bill type. For bill created with step 3 only SINGLE is permissible.
  - Possible values: [SINGLE, MULTIPLE]
- amount (integer) Payment amount.
- expired_date (string)<date-time> Bill expiry date. The bill can’t be used any more beyond the expiry date. Format YYYY-MM-DD HH:mm.
- redirect_url (string) Redirect URL after payment is success.
- status (string) Bill activation status
  - Possible values: [ACTIVE, INACTIVE]
- is_address_required (integer) A flag if user needs to input their address when creating payment. 0 is false (default), 1 is true
- is_phone_number_required (integer) A flag if user needs to input their phone number when creating payment. 0 is false (default), 1 is true

#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50",
  "created_from": "API",
  "status": "ACTIVE",
  "is_address_required": 0,
  "is_phone_number_required": 0,
  "step": 1
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Get Bill / Payment Link
An endpoint to get a specific payment link.
```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/pwf/:bill_id/bill' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Path Parameters
- bill_id ( string required) Flip’s bill link id

#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "link_url": "flip.id/$companyname/#coffeetable",
  "title": "Coffee Table",
  "type": "SINGLE",
  "amount": 900000,
  "redirect_url": "https://someurl.com",
  "expired_date": "2022-12-30 15:50",
  "created_from": "API",
  "status": "ACTIVE",
  "is_address_required": 0,
  "is_phone_number_required": 0,
  "step": 1
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Get Payment
An endpoint to get all payment transaction(s) from a specific bill link.
```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/pwf/:bill_id/payment' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Path Parameters
- bill_id (string required) Flip’s bill link id

Query Parameters 
- start_date (string) Starting date of the data. Example "2020-01-01"
- end_date (string) Ending date of the data. Example "2020-12-12". End date must be greater than start_date.
- pagination (integer) Pagination of the data.
- page (integer) The desired page of the data pagination.
- sort_by (string) Sort the result by the attribute. You can sort by
  - Possible values: [id, bill_link, bill_title, sender_bank, amout, created_at] 
- sort_type (string) You can sort in
  - Possible values: [sort_desc, sort_asc]

Header Parameters
- Content-Type (string required) Request content type application/x-www-form-urlencoded

#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "total_data": 2,
  "data_per_page": 2,
  "total_page": 1,
  "page": 1,
  "data": [
    {
      "id": "PGPWF3453271107384587",
      "link_id": 2502091430251230000,
      "bill_link": "flip.id/$companyname/#coffeetable",
      "bill_title": "Coffee Table",
      "sender_name": "John Smith",
      "sender_bank": "mandiri",
      "sender_bank_type": "virtual_account",
      "virtual_account_number": "8902290270097932",
      "amount": 900000,
      "status": "PENDING",
      "settlement_status": "Pending",
      "reference_id": "null",
      "payment_url": "https://flip.id/pwf/transaction/consolidated?redirected_from=internal&id=1236",
      "created_at": "2021-02-03 14:57:44",
      "completed_at": "null",
      "settlement_date": "null"
    }
  ]
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Get All Payment
An endpoint to get all existing payment transactions.
```bash
curl -L 'https://bigflip.id/big_sandbox_api/v2/pwf/payment' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

#### Request
Query Parameters

- start_date (string) Starting date of the data. Example "2020-01-01".
- end_date (string) Ending date of the data. Example "2020-12-12". End date must be greater than start_date.
- pagination (integer) Pagination of the data.
- page (integer) The desired page of the data pagination.
- sort_by (string) Sort the result by the attribute. You can sort by
  - Possible values: [id, bill_link, bill_title, sender_bank, amount, created_at]
- statsort_typeus (string) You can sort in
  - Possible values: [sort_desc, sort_asc]
- reference_id (string) Reference that is provided by merchant (currently only available on static VA payment)

Header Parameters
- Content-Type (string required) Request content type application/x-www-form-urlencoded


#### Responses
- 200
```json
{
  "link_id": 2502091430251230000,
  "total_data": 2,
  "data_per_page": 2,
  "total_page": 1,
  "page": 1,
  "data": [
    {
      "id": "PGPWF3453271107384587",
      "link_id": 2502091430251230000,
      "bill_link": "flip.id/$companyname/#coffeetable",
      "bill_title": "Coffee Table",
      "sender_name": "John Smith",
      "sender_bank": "mandiri",
      "sender_bank_type": "virtual_account",
      "virtual_account_number": "8902290270097932",
      "amount": 900000,
      "status": "PENDING",
      "settlement_status": "Pending",
      "reference_id": "null",
      "payment_url": "https://flip.id/pwf/transaction/consolidated?redirected_from=internal&id=1236",
      "created_at": "2021-02-03 14:57:44",
      "completed_at": "null",
      "settlement_date": "null"
    }
  ]
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "attribute": "id",
      "code": 1050,
      "message": "Product Bill Link ID Not Found"
    }
  ]
}
```

### Static Virtual Account

#### Generate Static VA
This API is used to generate Static Virtual Account number.
```bash
curl -L -X POST 'https://flip-staging-domain/payment-gateway/static-va' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Header Parameters
- Content-Type (string required) you need to set as application/x-www-form-urlencoded

Body required

- email (string) Email of the customer. Must be unique for each customer.
  - Example: budi@flip.id
- customer_name (string) Name of the customer (No special chars allowed)
  - Example: Budi
- payment_method_name (string) Payment channel for the VA. 
  - Possible values :
    - bca
    - bri
    - mandiri
    - bsm
    - cimb
    - permata
    - bni
  - Example: mandiri
- amount_type (string) Type of the VA, fixed will have a fixed amount while the custom will have a custom amount for the VA.
  - Example: fixed
- amount (integer) Amount of the VAN.
  - Example: 500000
- reference_id (string) Reference ID of the static VA transaction. Max length is 255 characters.
  - Example: ID6547834998
- type (string) 
  - Possible values :
    - single : VA can only be paid once. VA will be automatically disabled after it is paid.
    - multiple : VA remains active upon successful payment and can continue to receive payments.
  - Example: single
- expired_date (string) Static VA expiration date. VA can’t be inquired or receive payments any more beyond the expiration date. Format YYYY-MM-DD HH:mm.
  - Example: 2024-01-31 12:23
- customized_va_unique_numbers (string) Customized unique number to be appended at the end of generated VAN. The max length of the unique number can be seen here.
  - Example: 675874987

##### Responses
- 200
```json
{
  "email": "budi@flip.id",
  "customer_name": "Budi",
  "virtual_account_number": "8899123456789123",
  "payment_method_name": "mandiri",
  "amount_type": "fixed",
  "amount": 20000,
  "reference_id": "flip-123",
  "type": "single",
  "expired_date": "2024-01-31 12:23",
  "status": "active"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": {
    "attribute": "email",
    "code": 7159,
    "message": "Static Virtual Account has already been generated for this customer"
  }
}
```

#### Get Static Virtual Account
An API to retrieve the generated VA number details.
```bash
curl -L 'https://flip-staging-domain/payment-gateway/static-va' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Query Parameters
- email (string required) Email of the customer.
- payment_method_name (string required) Payment channel for the VA.
- amount_type (string) Type of the VA.

##### Responses
- 200
```json
{
  "email": "budi@flip.id",
  "customer_name": "Budi",
  "virtual_account_number": "8899123456789123",
  "payment_method_name": "mandiri",
  "amount_type": "fixed",
  "amount": 20000,
  "reference_id": "flip-123",
  "type": "single",
  "expired_date": "2024-01-31 12:23",
  "status": "active"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": {
    "attribute": "static_virtual_account",
    "code": 8521,
    "message": "Static Virtual Account not found"
  }
}
```

#### Update Static VA API
an API to update the value of the amount for the fixed amount type VA.
```bash
curl -L -X PUT 'https://flip-staging-domain/payment-gateway/static-va' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Header Parameters
- Content-Type (string required) Content Type of the request. application/x-www-form-urlencoded

Body required
- virtual_account_number (string) VAN that wants to be updated.
  - Example: 8899123456789123
- email (string) Email of the customer.
  - Example: budi@flip.id
- payment_method_name (string) Payment channel for the VA.
  - Example: mandiri
- amount (integer) Amount that wants to be updated for the fixed VA.
  - Example: 20000
- reference_id (string) Reference ID of the static VA transaction.
  - Example: flip-1234
- type (string) Type of the VA.
  - Example: single
- expired_date (string) Static VA expiration date.
  - Example: 2024-01-31 12:23

##### Responses
- 200
```json
{
  "email": "budi@flip.id",
  "customer_name": "Budi",
  "virtual_account_number": "8899123456789123",
  "payment_method_name": "mandiri",
  "amount_type": "fixed",
  "amount": 20000,
  "reference_id": "flip-1234"
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": {
    "attribute": "static_virtual_account",
    "code": 8521,
    "message": "Static Virtual Account not found"
  }
}
```

#### Update Static VA Status
an API to update the status of a particular VA number.
```bash
curl -L -X PUT 'https://flip-staging-domain/payment-gateway/static-va/status' \
-H 'Content-Type: application/x-www-form-urlencoded' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Header Parameters
- Content-Type (string required) Request content type application/x-www-form-urlencoded

Body required

- virtual_account_number (string) VAN that wants to be updated.
  - Example: 8899123456789123
- is_disabled (integer) Static VA status. 
  - Possible value :
    - 1 : inactive
    - 0 : active
  - Example: 1

##### Responses
- 200
```json
{
  "virtual_account_number": "8899123456789123",
  "is_disabled": 1
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
{
  "code": "VALIDATION_ERROR",
  "errors": {
    "attribute": "static_virtual_account",
    "code": 8246,
    "message": "Error: cannot update the expired va"
  }
}
```

#### Get Payment Status for Static Virtual Account
An API to get all existing payment transactions. You can filter the request using the reference_id parameter to get a list of payments with that reference_id.
```bash
curl -L 'https://flip-staging-domain/v2/pwf/payment' \
-H 'Accept: application/json' \
-H 'Authorization: Basic PHVzZXJuYW1lPjo8cGFzc3dvcmQ+'
```

##### Request
Query Parameters

- reference_id (string) Reference ID of the static VA transaction.
- start_date (string) Starting date of the data. Format YYYY-MM-DD.
- end_date (string) Ending date of the data. It must be greater than start_date. Format YYYY-MM-DD.
- pagination (integer) Number of data per page.
- page (integer) The desired page of the data pagination.
- sort_by (string) Sort the result by the attribute. 
  - Possible value :
    - id
    - bill_link
    - bill_title
    - sender_bank
    - amount
    - created_at
- sort_type (string) Sort the result in ascending or descending. 
  - Possible value :
    - sort_asc
    - sort_desc

Header Parameters

    Content-Type
    stringrequired

    Request content type application/x-www-form-urlencoded


##### Responses
- 200
```json
{
  "total_data": 25,
  "data_per_page": 20,
  "total_page": 2,
  "page": 1,
  "data": [
    {
      "id": "PGPWF3453271107384587",
      "bill_link": "flip.id/$company/#890229022334123-1234",
      "bill_title": "890229022334123-1234",
      "sender_name": "Budi",
      "sender_bank": "mandiri",
      "sender_bank_type": "virtual_account",
      "virtual_account_number": "8902290270097932",
      "amount": 900000,
      "status": "PENDING",
      "settlement_status": "Pending",
      "reference_id": "flip-1234",
      "payment_url": "https://flip.id/pwf/transaction/consolidated?redirected_from=internal&id=1236",
      "created_at": "2021-02-03 14:57:44",
      "completed_at": "2023-01-01 14:30:45",
      "settlement_date": "2023-01-01 14:35:45"
    }
  ]
}
```
- 401
```json
{
  "name": "Unauthorized",
  "message": "Your request was made with invalid credentials.",
  "status": 401
}
```
- 422
```json
```
