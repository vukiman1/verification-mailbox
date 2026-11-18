package mailbox

import (
	"regexp"
	"strings"
)

var searchTermPattern = regexp.MustCompile(`(?:\w+:)?"[^"]+"|\S+`)

var searchFields = map[string]func(Message) string{
	"from":    func(message Message) string { return message.Sender },
	"to":      func(message Message) string { return message.AliasAddress },
	"subject": func(message Message) string { return message.Subject },
	"code":    func(message Message) string { return message.VerificationCode },
}

func MatchesSearch(message Message, search string) bool {
	for _, term := range searchTermPattern.FindAllString(search, -1) {
		if !matchesSearchTerm(message, term) {
			return false
		}
	}

	return true
}

func matchesSearchTerm(message Message, term string) bool {
	fieldName, value, hasField := strings.Cut(term, ":")
	field, isKnownField := searchFields[strings.ToLower(fieldName)]
	if !hasField || !isKnownField {
		field = anySearchField
		value = term
	}
	needle := strings.ToLower(strings.Trim(value, `"`))

	return strings.Contains(strings.ToLower(field(message)), needle)
}

func anySearchField(message Message) string {
	return strings.Join([]string{
		message.Sender,
		message.AliasAddress,
		message.Subject,
		message.VerificationCode,
		message.PlainBody,
	}, "\n")
}
