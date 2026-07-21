# at-sms-gofiber

[![Test SDK](https://github.com/astianmuchui/at-sms-gofiber/actions/workflows/go.yml/badge.svg)](https://github.com/astianmuchui/at-sms-gofiber/actions/workflows/go.yml)

A Go SDK for the [Africa's Talking](https://africastalking.com/) SMS API, built on top of [GoFiber](https://gofiber.io/) (`fiber/v3` and its HTTP client).

## Features

- Bulk SMS (current and legacy endpoints)
- Premium SMS and subscription requests
- Fetching received messages
- Parsing inbound webhook notifications (delivery reports, incoming messages, opt-outs, subscription updates)
- Sandbox and production modes
- Network operator and status code constants for supported African telcos

## Installation

```bash
go get github.com/astianmuchui/at-sms-gofiber
```

## Usage

```go
package main

import (
	"fmt"

	v1 "github.com/astianmuchui/at-sms-gofiber/v1"
)

func main() {
	v1.SetCredentials("your-username", "your-api-key")
	// v1.SetProductionMode() // uncomment to hit the live API instead of sandbox

	payload := &v1.BulkSMSRequestPayload{
		Username:     "your-username",
		PhoneNumbers: []string{"+254700000000"},
		Message:      "Hello from at-sms-gofiber!",
		SenderId:     "YourSenderId",
	}

	resp, err := payload.Send()
	if err != nil {
		fmt.Println("error sending SMS:", err)
		return
	}

	fmt.Printf("%+v\n", resp)
}
```

## Handling inbound webhooks

Africa's Talking posts delivery reports and incoming messages to your callback URLs as form-encoded data. Parse them from a Fiber handler with the `Parse*` helpers:

```go
app.Post("/sms/delivery-report", func(c fiber.Ctx) error {
	report, err := v1.ParseDeliveryReport(c)
	if err != nil {
		return err
	}
	fmt.Printf("%+v\n", report)
	return c.SendStatus(fiber.StatusOK)
})

app.Post("/sms/incoming", func(c fiber.Ctx) error {
	msg, err := v1.ParseIncomingMessage(c)
	if err != nil {
		return err
	}
	fmt.Printf("%+v\n", msg)
	return c.SendStatus(fiber.StatusOK)
})
```

`ParseBulkSMSOptOut` and `ParseSubscriptionNotification` follow the same pattern for opt-out and subscription-update callbacks.

## API reference

### Setup

| Function | Description |
| --- | --- |
| `SetCredentials(username, apiKey string)` | Sets the Africa's Talking username/API key used to authenticate every request. Call once at startup. |
| `SetProductionMode()` | Switches from the sandbox API (default) to the live API for all subsequent requests. |

### Sending messages

| Type | Method | Endpoint | Notes |
| --- | --- | --- | --- |
| `BulkSMSRequestPayload` | `Send() (*BulkSMSResponsePayload, error)` | Bulk SMS (current, JSON) | Preferred way to send to multiple `PhoneNumbers` in one call. |
| `BulkLegacySMSPayload` | `Send() (*BulkSMSResponsePayload, error)` | Bulk SMS (legacy, form-encoded) | Kept for backward compatibility with the older messaging endpoint. |
| `SMSPremiumSubscriptionPayload` | `Send() (*BulkSMSResponsePayload, error)` | Premium SMS | Sends a paid, keyword-based premium SMS. |
| `SMSPremiumSubscriptionPayload` | `SendSubscription() (*BulkSMSResponsePayload, error)` | Premium SMS subscription | Creates/updates a premium SMS subscription (e.g. Safaricom) for a phone number. |
| `FetchMessagesRequestPayload` | `Fetch() (*FetchMessagesResponsePayload, error)` | Fetch messages | Retrieves messages received since `LastReceivedID`. |

`HashedPhoneSMSPayload` models a send to a masked/hashed number where the recipient's network must be supplied explicitly via `Telco` (see network constants below), since it can't be inferred from the number itself.

### Webhook parsers

| Function | Parses into |
| --- | --- |
| `ParseDeliveryReport(c fiber.Ctx)` | `*DeliveryReportNotification` |
| `ParseIncomingMessage(c fiber.Ctx)` | `*IncomingMessageNotification` |
| `ParseBulkSMSOptOut(c fiber.Ctx)` | `*BulkSMSOptOutNotification` |
| `ParseSubscriptionNotification(c fiber.Ctx)` | `*SubscriptionNotification` |

## Constants

### Enqueue mode

Used for the `Enqueue`/`BulkSMSMode` field on send payloads to control whether a message is sent immediately or queued for later delivery.

| Constant | Value | Meaning |
| --- | --- | --- |
| `ENQUEUE_DISABLED` | `0` | Send immediately (default). |
| `ENQUEUE_ENABLED` | `1` | Queue the message for later delivery. |

### Network codes

`NETWORK_*` constants (e.g. `NETWORK_MTN_GHANA`, `NETWORK_SAFARICOM_KENYA`, `NETWORK_AIRTEL_UGANDA`) identify a mobile network operator. They're required by `HashedPhoneSMSPayload.Telco` when sending to a masked number. See [`v1/sdk.go`](v1/sdk.go) for the full list across Ghana, Nigeria, Rwanda, Ethiopia, Kenya, Tanzania, Uganda, Zambia, Malawi, and South Africa.

### Status codes

`STATUS_*` constants appear as `RecipientInfo.StatusCode` in a send response, one per recipient:

| Constant | Value | Meaning |
| --- | --- | --- |
| `STATUS_REQUEST_PROCESSED` | 100 | Processed successfully. |
| `STATUS_REQUEST_SENT` | 101 | Sent to the recipient. |
| `STATUS_REQUEST_QUEUED` | 102 | Queued for delivery. |
| `STATUS_RISK_HOLD` | 401 | Held for risk review. |
| `STATUS_INVALID_SENDER_ID` | 402 | Sender ID is invalid. |
| `STATUS_INVALID_PHONE_NUMBER` | 403 | Phone number is invalid. |
| `STATUS_UNSUPPORTED_NUMBER_TYPE` | 404 | Number type not supported. |
| `STATUS_INSUFFICIENT_BALANCE` | 405 | Account balance too low. |
| `STATUS_USER_IN_BLACKLIST` | 406 | Recipient has blacklisted the sender. |
| `STATUS_COULD_NOT_ROUTE` | 407 | Could not route the message. |
| `STATUS_DO_NOT_DISTURB_REJECTION` | 409 | Rejected by do-not-disturb rules. |
| `STATUS_INTERNAL_SERVER_ERROR` | 500 | Africa's Talking internal error. |
| `STATUS_GATEWAY_ERROR` | 501 | Gateway error. |
| `STATUS_REJECTED_BY_GATEWAY` | 502 | Rejected by the gateway. |

## Testing

```bash
go test -v ./...
```

## License

MIT — see [LICENSE](LICENSE).
