package message

import "testing"

func TestExtractVerificationPrefersCodeNearVerificationKeyword(t *testing.T) {
	t.Parallel()

	result := ExtractVerification(
		"Order 123456",
		"Your verification code is 847291. Reference number: 654321.",
	)

	if result.Code != "847291" {
		t.Fatalf("expected verification code 847291, got %q", result.Code)
	}
}

func TestExtractVerificationFindsVerificationURL(t *testing.T) {
	t.Parallel()

	result := ExtractVerification(
		"Confirm your account",
		"Open https://accounts.example.com/confirm?token=abc123 to continue.",
	)

	want := "https://accounts.example.com/confirm?token=abc123"
	if result.URL != want {
		t.Fatalf("expected verification URL %q, got %q", want, result.URL)
	}
}

func TestExtractVerificationLeavesUnrelatedNumbersEmpty(t *testing.T) {
	t.Parallel()

	result := ExtractVerification(
		"Invoice 123456",
		"Your invoice number is 654321 and the total is 420000.",
	)

	if result.Code != "" {
		t.Fatalf("expected no verification code, got %q", result.Code)
	}
}
