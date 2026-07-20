package v1

const (
	ENQUEUE_ENABLED  = 1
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

type HashedPhoneSMSPayload struct {
	Username     string   `json:"username" validate:"required"`
	Message      string   `json:"message" validate:"required"`
	MaskedNumber string   `json:"maskedNumber" validate:"required"`
	Telco        string   `json:"telco" validate:"required"`
	SenderId     string   `json:"senderId"`
	PhoneNumbers []string `json:"phoneNumbers"`
}


type SMSPremiumSubscriptionPayload struct {
	Username string `json:"username" validate:"required"`
	Shortcode string `json:"shortCode" validate:"required"`
	Keyword string `json:""`
}