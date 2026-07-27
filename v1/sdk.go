package v1

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"
	"github.com/gofiber/fiber/v3/log"
)

const (
	ENQUEUE_ENABLED = 1

	ENQUEUE_DISABLED = 0

	NETWORK_AIRTEL_TIGO_GHANA     = "62006"
	NETWORK_VODAFONE_GHANA        = "62002"
	NETWORK_MTN_GHANA             = "62001"
	NETWORK_AIRTEL_NIGERIA        = "62120"
	NETWORK_MTN_NIGERIA           = "62130"
	NETWORK_GLO_NIGERIA           = "62150"
	NETWORK_ETISALAT_NIGERIA      = "62160"
	NETWORK_MTN_RWANDA            = "63510"
	NETWORK_TIGO_RWANDA           = "63513"
	NETWORK_AIRTEL_RWANDA         = "63514"
	NETWORK_ETHIOTELECOM_ETHIOPIA = "63601"
	NETWORK_SAFARICOM_KENYA       = "63902"
	NETWORK_AIRTEL_KENYA          = "63903"
	NETWORK_ORANGE_KENYA          = "63907"
	NETWORK_EQUITEL_KENYA         = "63999"
	NETWORK_TIGO_TANZANIA         = "64002"
	NETWORK_VODACOM_TANZANIA      = "64004"
	NETWORK_AIRTEL_TANZANIA       = "64005"
	NETWORK_AIRTEL_UGANDA         = "64101"
	NETWORK_MTN_UGANDA            = "64110"
	NETWORK_AFRICELL_UGANDA       = "64114"
	NETWORK_AIRTEL_ZAMBIA         = "64501"
	NETWORK_MTN_ZAMBIA            = "64502"
	NETWORK_TNM_MALAWI            = "65001"
	NETWORK_AIRTEL_MALAWI         = "65010"
	NETWORK_VODACOM_SOUTH_AFRICA  = "65501"
	NETWORK_TELKOM_SOUTH_AFRICA   = "65502"
	NETWORK_CELLC_SOUTH_AFRICA    = "65507"
	NETWORK_MTN_SOUTH_AFRICA      = "65510"
	NETWORK_ATHENA                = "99999"

	STATUS_REQUEST_PROCESSED        = 100
	STATUS_REQUEST_SENT             = 101
	STATUS_REQUEST_QUEUED           = 102
	STATUS_RISK_HOLD                = 401
	STATUS_INVALID_SENDER_ID        = 402
	STATUS_INVALID_PHONE_NUMBER     = 403
	STATUS_UNSUPPORTED_NUMBER_TYPE  = 404
	STATUS_INSUFFICIENT_BALANCE     = 405
	STATUS_USER_IN_BLACKLIST        = 406
	STATUS_COULD_NOT_ROUTE          = 407
	STATUS_DO_NOT_DISTURB_REJECTION = 409
	STATUS_INTERNAL_SERVER_ERROR    = 500
	STATUS_GATEWAY_ERROR            = 501
	STATUS_REJECTED_BY_GATEWAY      = 502

	BULK_SMS_LIVE_URL    = "https://api.africastalking.com/version1/messaging/bulk"
	BULK_SMS_SANDBOX_URL = "https://api.sandbox.africastalking.com/version1/messaging/bulk"

	BULK_SMS_LEGACY_LIVE_URL    = "https://api.africastalking.com/version1/messaging"
	BULK_SMS_LEGACY_SANDBOX_URL = "https://api.sandbox.africastalking.com/version1/messaging"

	PREMIUM_SMS_LIVE_URL    = "https://content.africastalking.com/version1/messaging"
	PREMIUM_SMS_SANDBOX_URL = "https://api.sandbox.africastalking.com/version1/messaging"

	PREMIUM_SMS_SUBSCRIBE_URL         = "https://content.africastalking.com/version1/subscription/safaricom"
	PREMIUM_SMS_SUBSCRIBE_SANDBOX_URL = "https://api.sandbox.africastalking.com/version1/subscription/safaricom"
)

var (
	AT_API_USERNAME string

	AT_API_KEY string

	PRODUCTION_MODE = false
)

func SetProductionMode() {
	PRODUCTION_MODE = true
}

func SetCredentials(Username string, ApiKey string) {
	AT_API_KEY = ApiKey
	AT_API_USERNAME = Username
}

type BulkSMSRequestPayload struct {
	Username     string   `json:"username" validate:"required"`
	PhoneNumbers []string `json:"phoneNumbers" validate:"required,min=1"`
	Message      string   `json:"message" validate:"required"`
	SenderId     string   `json:"senderId" validate:"required"`
	Enqueue      int      `json:"enqueue" validate:"omitempty,oneof=0 1"`
}

type BulkSMSResponsePayload struct {
	SMSMessageData SMSMessageData `json:"SMSMessageData"`
}

type SMSMessageData struct {
	Message    string          `json:"Message"`
	Recipients []RecipientInfo `json:"Recipients"`
}

type RecipientInfo struct {
	StatusCode int    `json:"statusCode"`
	Number     string `json:"number"`
	Status     string `json:"status"`
	Cost       string `json:"cost"`
	MessageId  string `json:"messageId"`
}

type BulkLegacySMSPayload struct {
	Username             string `json:"username" validate:"required"`
	To                   string `json:"to" validate:"required"`
	Message              string `json:"message" validate:"required"`
	BulkSMSMode          int    `json:"bulkSMSMode"`
	Enqueue              int    `json:"enqueue"`
	Keyword              string `json:"keyword"`
	LinkId               string `json:"linkId"`
	RetryDurationInHours int    `json:"retryDurationInHours"`
}

type BulkPremiumSMSPayload struct {
	Username             string `json:"username" validate:"required"`
	To                   string `json:"to" validate:"required"`
	Message              string `json:"message" validate:"required"`
	From                 string `json:"from" validate:"required"`
	Enqueue              int    `json:"enqueue"`
	Keyword              string `json:"keyword"`
	LinkId               string `json:"linkId"`
	RetryDurationInHours int    `json:"retryDurationInHours"`
}

type HashedPhoneSMSPayload struct {
	Username     string   `json:"username" validate:"required"`
	Message      string   `json:"message" validate:"required"`
	MaskedNumber string   `json:"maskedNumber" validate:"required"`
	Telco        string   `json:"telco" validate:"required"`
	SenderId     string   `json:"senderId"`
	PhoneNumbers []string `json:"phoneNumbers"`
}

type SMSPremiumSubscriptionPayload struct {
	Username    string `json:"username" validate:"required"`
	Shortcode   string `json:"shortCode" validate:"required"`
	Keyword     string `json:"keyword"`
	RequestId   string `json:"requestId"`
	PhoneNumber string `json:"phoneNumber"`
	SourceIP    string `json:"sourceIP"`
	UserAgent   string `json:"userAgent"`
	RedirectUrl string `json:"redirectUrl"`
}

type FetchMessagesRequestPayload struct {
	Username       string `json:"username" validate:"required"`
	LastReceivedID string `json:"lastReceivedId"`
}

type FetchMessagesResponsePayload struct {
	SMSMessageData struct {
		Messages []struct {
			LinkId string `json:"linkId"`
			Text   string `json:"text"`
			To     string `json:"to"`
			ID     int    `json:"id"`
			Date   string `json:"date"`
			From   string `json:"from"`
		} `json:"Messages"`
	} `json:"SMSMessageData"`
}

type DeliveryReportNotification struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	PhoneNumber   string `json:"phoneNumber"`
	NetworkCode   string `json:"networkCode"`
	FailureReason string `json:"failureReason"`
	RetryCount    int    `json:"retryCount"`
}

type IncomingMessageNotification struct {
	Date        string `json:"date"`
	From        string `json:"from"`
	ID          string `json:"id"`
	LinkId      string `json:"linkId"`
	Text        string `json:"text"`
	To          string `json:"to"`
	Cost        string `json:"cost"`
	NetworkCode string `json:"networkCode"`
}

type BulkSMSOptOutNotification struct {
	SenderId    string `json:"senderId"`
	PhoneNumber string `json:"phoneNumber"`
}

type SubscriptionNotification struct {
	PhoneNumber string `json:"phoneNumber"`
	ShortCode   string `json:"shortCode"`
	Keyword     string `json:"keyword"`
	UpdateType  string `json:"updateType"`
}

func (b *BulkSMSRequestPayload) Send() (*BulkSMSResponsePayload, error) {
	bjson, err := json.Marshal(b)
	if err != nil {
		return &BulkSMSResponsePayload{}, err
	}

	var cli = client.New()
	var url string

	if PRODUCTION_MODE {
		url = BULK_SMS_LIVE_URL
	} else {
		url = BULK_SMS_SANDBOX_URL
	}

	res, err := cli.Post(url, client.Config{
		Header: map[string]string{
			"apiKey":                AT_API_KEY,
			fiber.HeaderAccept:      fiber.MIMEApplicationJSON,
			fiber.HeaderContentType: fiber.MIMEApplicationJSON,
		},
		Param: map[string]string{
			"username": AT_API_USERNAME,
		},
		Body: string(bjson),
	})
	if err != nil {
		return &BulkSMSResponsePayload{}, err
	}

	if res.StatusCode() >= 300 {
		return &BulkSMSResponsePayload{}, fmt.Errorf("africastalking: unexpected status %d: %s", res.StatusCode(), res.String())
	}

	log.Info(res)

	var resp BulkSMSResponsePayload
	if err := json.Unmarshal(res.Body(), &resp); err != nil {
		return &BulkSMSResponsePayload{}, fmt.Errorf("africastalking: failed to parse response (status %d): %s", res.StatusCode(), res.String())
	}

	return &resp, nil
}

func (b *BulkLegacySMSPayload) Send() (*BulkSMSResponsePayload, error) {
	var cli = client.New()
	var uri string

	if PRODUCTION_MODE {
		uri = BULK_SMS_LEGACY_LIVE_URL
	} else {
		uri = BULK_SMS_LEGACY_SANDBOX_URL
	}

	res, err := cli.Post(uri, client.Config{
		Header: map[string]string{
			"apiKey":                AT_API_KEY,
			fiber.HeaderAccept:      fiber.MIMEApplicationJSON,
			fiber.HeaderContentType: fiber.MIMEApplicationForm,
		},
		Param: map[string]string{
			"username": AT_API_USERNAME,
		},
		Body: fmt.Sprintf("username=%s&to=%s&message=%s&from=%s",
			url.QueryEscape(b.Username),
			url.QueryEscape(b.To),
			url.QueryEscape(b.Message),
			url.QueryEscape(b.Keyword)),
	})
	if err != nil {
		return &BulkSMSResponsePayload{}, err
	}

	if res.StatusCode() >= 300 {
		return &BulkSMSResponsePayload{}, fmt.Errorf("africastalking: unexpected status %d: %s", res.StatusCode(), res.String())
	}

	var resp BulkSMSResponsePayload
	if err := json.Unmarshal(res.Body(), &resp); err != nil {
		return &BulkSMSResponsePayload{}, fmt.Errorf("africastalking: failed to parse response (status %d): %s", res.StatusCode(), res.String())
	}

	return &resp, nil
}

func (p *SMSPremiumSubscriptionPayload) Send() (*BulkSMSResponsePayload, error) {
	var cli = client.New()
	var uri string

	if PRODUCTION_MODE {
		uri = PREMIUM_SMS_LIVE_URL
	} else {
		uri = PREMIUM_SMS_SANDBOX_URL
	}

	res, err := cli.Post(uri, client.Config{
		Header: map[string]string{
			"apiKey":                AT_API_KEY,
			fiber.HeaderAccept:      fiber.MIMEApplicationJSON,
			fiber.HeaderContentType: fiber.MIMEApplicationForm,
		},
		Param: map[string]string{
			"username": AT_API_USERNAME,
		},
		Body: fmt.Sprintf("username=%s&shortCode=%s&keyword=%s&phoneNumber=%s&requestId=%s",
			url.QueryEscape(p.Username),
			url.QueryEscape(p.Shortcode),
			url.QueryEscape(p.Keyword),
			url.QueryEscape(p.PhoneNumber),
			url.QueryEscape(p.RequestId)),
	})

	if err != nil {
		return &BulkSMSResponsePayload{}, err
	}

	if res.StatusCode() >= 300 {
		return &BulkSMSResponsePayload{}, fmt.Errorf("africastalking: unexpected status %d: %s", res.StatusCode(), res.String())
	}

	var resp BulkSMSResponsePayload
	if err := json.Unmarshal(res.Body(), &resp); err != nil {
		return &BulkSMSResponsePayload{}, fmt.Errorf("africastalking: failed to parse response (status %d): %s", res.StatusCode(), res.String())
	}

	return &resp, nil
}

func (p *SMSPremiumSubscriptionPayload) SendSubscription() (*BulkSMSResponsePayload, error) {
	var cli = client.New()
	var uri string

	if PRODUCTION_MODE {
		uri = PREMIUM_SMS_SUBSCRIBE_URL
	} else {
		uri = PREMIUM_SMS_SUBSCRIBE_SANDBOX_URL
	}

	res, err := cli.Post(uri, client.Config{
		Header: map[string]string{
			"apiKey":                AT_API_KEY,
			fiber.HeaderAccept:      fiber.MIMEApplicationJSON,
			fiber.HeaderContentType: fiber.MIMEApplicationForm,
		},
		Param: map[string]string{
			"username": AT_API_USERNAME,
		},
		Body: fmt.Sprintf("username=%s&shortCode=%s&keyword=%s&phoneNumber=%s&requestId=%s&redirectUrl=%s&sourceIP=%s&userAgent=%s",
			url.QueryEscape(p.Username),
			url.QueryEscape(p.Shortcode),
			url.QueryEscape(p.Keyword),
			url.QueryEscape(p.PhoneNumber),
			url.QueryEscape(p.RequestId),
			url.QueryEscape(p.RedirectUrl),
			url.QueryEscape(p.SourceIP),
			url.QueryEscape(p.UserAgent)),
	})

	if err != nil {
		return &BulkSMSResponsePayload{}, err
	}

	if res.StatusCode() >= 300 {
		return &BulkSMSResponsePayload{}, fmt.Errorf("africastalking: unexpected status %d: %s", res.StatusCode(), res.String())
	}

	var resp BulkSMSResponsePayload
	if err := json.Unmarshal(res.Body(), &resp); err != nil {
		return &BulkSMSResponsePayload{}, fmt.Errorf("africastalking: failed to parse response (status %d): %s", res.StatusCode(), res.String())
	}

	return &resp, nil
}

func (f *FetchMessagesRequestPayload) Fetch() (*FetchMessagesResponsePayload, error) {
	var cli = client.New()
	var uri string

	if PRODUCTION_MODE {
		uri = BULK_SMS_LEGACY_LIVE_URL
	} else {
		uri = BULK_SMS_LEGACY_SANDBOX_URL
	}

	res, err := cli.Get(uri, client.Config{
		Header: map[string]string{
			"apiKey":                AT_API_KEY,
			fiber.HeaderAccept:      fiber.MIMEApplicationJSON,
			fiber.HeaderContentType: fiber.MIMEApplicationJSON,
		},
		Param: map[string]string{
			"username":       f.Username,
			"lastReceivedId": f.LastReceivedID,
		},
	})
	if err != nil {
		return &FetchMessagesResponsePayload{}, err
	}

	if res.StatusCode() >= 300 {
		return &FetchMessagesResponsePayload{}, fmt.Errorf("africastalking: unexpected status %d: %s", res.StatusCode(), res.String())
	}

	var resp FetchMessagesResponsePayload
	if err := json.Unmarshal(res.Body(), &resp); err != nil {
		return &FetchMessagesResponsePayload{}, fmt.Errorf("africastalking: failed to parse response (status %d): %s", res.StatusCode(), res.String())
	}

	return &resp, nil
}

func ParseDeliveryReport(c fiber.Ctx) (*DeliveryReportNotification, error) {
	notification := &DeliveryReportNotification{
		ID:            c.FormValue("id"),
		Status:        c.FormValue("status"),
		PhoneNumber:   c.FormValue("phoneNumber"),
		NetworkCode:   c.FormValue("networkCode"),
		FailureReason: c.FormValue("failureReason"),
	}

	retryCount := c.FormValue("retryCount")
	if retryCount != "" {
		fmt.Sscanf(retryCount, "%d", &notification.RetryCount)
	}

	return notification, nil
}

func ParseIncomingMessage(c fiber.Ctx) (*IncomingMessageNotification, error) {
	return &IncomingMessageNotification{
		Date:        c.FormValue("date"),
		From:        c.FormValue("from"),
		ID:          c.FormValue("id"),
		LinkId:      c.FormValue("linkId"),
		Text:        c.FormValue("text"),
		To:          c.FormValue("to"),
		Cost:        c.FormValue("cost"),
		NetworkCode: c.FormValue("networkCode"),
	}, nil
}

func ParseBulkSMSOptOut(c fiber.Ctx) (*BulkSMSOptOutNotification, error) {
	return &BulkSMSOptOutNotification{
		SenderId:    c.FormValue("senderId"),
		PhoneNumber: c.FormValue("phoneNumber"),
	}, nil
}

func ParseSubscriptionNotification(c fiber.Ctx) (*SubscriptionNotification, error) {
	return &SubscriptionNotification{
		PhoneNumber: c.FormValue("phoneNumber"),
		ShortCode:   c.FormValue("shortCode"),
		Keyword:     c.FormValue("keyword"),
		UpdateType:  c.FormValue("updateType"),
	}, nil
}
