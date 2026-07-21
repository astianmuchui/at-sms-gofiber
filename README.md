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

## Testing

```bash
go test -v ./...
```

## License

No license specified yet.
