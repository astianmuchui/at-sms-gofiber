package v1_test

import (
	"testing"

	"github.com/astianmuchui/at-sms-gofiber/v1"
)

func TestSetCredentials(t *testing.T) {
	v1.SetCredentials("testuser", "testkey")
	// Add assertions as needed
}

func TestSetProductionMode(t *testing.T) {
	v1.SetProductionMode()
	// Add assertions as needed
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
	// Mock fiber.Ctx and test ParseDeliveryReport
}

func TestParseIncomingMessage(t *testing.T) {
	// Mock fiber.Ctx and test ParseIncomingMessage
}
