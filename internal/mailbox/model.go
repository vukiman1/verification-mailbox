package mailbox

import "time"

type Alias struct {
	Address   string    `json:"address"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type Message struct {
	ID               string    `json:"id"`
	AliasAddress     string    `json:"aliasAddress"`
	Sender           string    `json:"sender"`
	Subject          string    `json:"subject"`
	PlainBody        string    `json:"plainBody"`
	HTMLBody         string    `json:"htmlBody"`
	VerificationCode string    `json:"verificationCode"`
	VerificationURL  string    `json:"verificationUrl"`
	AttachmentCount  int       `json:"attachmentCount"`
	ReceivedAt       time.Time `json:"receivedAt"`
}

type MessageQuery struct {
	AliasAddress  string
	ReceivedAfter time.Time
	Search        string
	Offset        int
	Limit         int
}

type MessagePage struct {
	Messages []Message
	Total    int
}
