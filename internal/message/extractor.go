package message

import (
	"regexp"
	"strings"
)

var (
	verificationCodePattern = regexp.MustCompile(`(?i)(?:verification|security|one[- ]time|otp|code)[^0-9]{0,32}([0-9]{4,8})`)
	verificationURLPattern  = regexp.MustCompile(`https?://[^\s<>"']+`)
)

type Verification struct {
	Code string
	URL  string
}

func ExtractVerification(subject string, body string) Verification {
	content := subject + "\n" + body

	return Verification{
		Code: extractCode(content),
		URL:  extractURL(content),
	}
}

func extractCode(content string) string {
	match := verificationCodePattern.FindStringSubmatch(content)
	if len(match) < 2 {
		return ""
	}

	return match[1]
}

func extractURL(content string) string {
	for _, candidate := range verificationURLPattern.FindAllString(content, -1) {
		normalized := strings.TrimRight(candidate, ".,;:!?)]")
		lower := strings.ToLower(normalized)
		if strings.Contains(lower, "verify") || strings.Contains(lower, "confirm") || strings.Contains(lower, "activate") {
			return normalized
		}
	}

	return ""
}
