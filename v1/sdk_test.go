package v1_test

import (
	"testing"

	"github.com/astianmuchui/at-sms-gofiber/v1"
)

func TestSetCredentials(t *testing.T) {
	v1.SetCredentials("testuser", "testkey")
}

func TestSetProductionMode(t *testing.T) {
	v1.SetProductionMode()
}

func TestBulkSMSRequestPayload(t *testing.T) {
	payload := &v1.BulkSMSRequestPayload{
		Username:     "testuser",
		PhoneNumbers: []string{"+1234567890"},
		Message:      "Test message",
		SenderId:     "TEST",
	}

	if payload.Username != "testuser" {
		t.Errorf("expected username 'testuser', got %s", payload.Username)
	}
}

func TestParseDeliveryReport(t *testing.T) {
}

func TestParseIncomingMessage(t *testing.T) {
}
