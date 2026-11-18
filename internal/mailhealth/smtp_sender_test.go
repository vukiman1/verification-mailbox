package mailhealth

import (
	"strings"
	"testing"
)

func TestBuildTestMessageContainsRecipientAndVerificationCode(t *testing.T) {
	t.Parallel()

	message := string(buildTestMessage("kimandev.site", "healthcheck@kimandev.site", "test1@kimandev.site", "593184", "message-id"))

	for _, expected := range []string{
		"From: Mailbox Health Check <healthcheck@kimandev.site>",
		"To: test1@kimandev.site",
		"Subject: Verification Mailbox health check 593184",
		"Message-ID: <message-id@kimandev.site>",
		"Your verification code is 593184.",
	} {
		if !strings.Contains(message, expected) {
			t.Fatalf("expected message to contain %q, got %q", expected, message)
		}
	}
}
