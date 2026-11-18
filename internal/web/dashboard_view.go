package web

import (
	"fmt"
	"time"

	"verification-mailbox/internal/mailbox"
)

const (
	messagePageSize         = 25
	overviewRecentLimit     = 8
	messageCountProbeLimit  = 1
	aliasExpiringSoonWindow = 24 * time.Hour
	paginationNeighborPages = 1
	emailCopyDateLayout     = "2006-01-02 15:04:05 MST"
)

const emailFramePreamble = `<!doctype html><meta charset="utf-8">` +
	`<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data: https:; style-src 'unsafe-inline' https:; font-src data: https:; base-uri 'none'; form-action 'none'; connect-src 'none'">` +
	`<meta name="viewport" content="width=device-width, initial-scale=1">`

type aliasStatus string

const (
	aliasStatusActive   aliasStatus = "active"
	aliasStatusExpiring aliasStatus = "expiring"
	aliasStatusExpired  aliasStatus = "expired"
)

var aliasStatusLabels = map[aliasStatus]string{
	aliasStatusActive:   "Active",
	aliasStatusExpiring: "Expiring",
	aliasStatusExpired:  "Expired",
}

type readerState string

const (
	readerStateEmpty   readerState = "empty"
	readerStateOpen    readerState = "open"
	readerStateMissing readerState = "missing"
	readerStateFailed  readerState = "failed"
)

type aliasRow struct {
	Alias       mailbox.Alias
	Status      aliasStatus
	StatusLabel string
	FilterHref  string
	IsSelected  bool
}

type messageRow struct {
	Message    mailbox.Message
	Href       string
	IsSelected bool
}

type pageLink struct {
	Number    int
	Href      string
	IsCurrent bool
	IsGap     bool
}

type pagination struct {
	FirstItem    int
	LastItem     int
	Total        int
	PreviousHref string
	NextHref     string
	Links        []pageLink
}

type inboxPanel struct {
	Rows         []messageRow
	Pagination   pagination
	ErrorMessage string
	HasFilters   bool
}

type readerPanel struct {
	State             readerState
	Message           mailbox.Message
	FormattedDocument string
	Body              bodyFormat
	FormattedHref     string
	TextHref          string
	CloseHref         string
	CopyText          string
}

type overviewPanel struct {
	ActiveAliases   int
	ExpiringAliases int
	MessagesLastDay int
	IndexedMessages int
	Recent          []messageRow
	ErrorMessage    string
}

type selectOption struct {
	Value      string
	Label      string
	IsSelected bool
}

type testFormView struct {
	CSRFToken string
	Address   string
}

func newTestFormView(csrfToken string, address string) testFormView {
	return testFormView{CSRFToken: csrfToken, Address: address}
}

type dashboardData struct {
	CSRFToken           string
	Domain              string
	View                dashboardView
	Filters             dashboardFilters
	OverviewHref        string
	AliasesHref         string
	MailHref            string
	RefreshHref         string
	ClearAliasHref      string
	ReceivedOptions     []selectOption
	AliasOptions        []selectOption
	Aliases             []aliasRow
	AliasesErrorMessage string
	Inbox               inboxPanel
	Reader              readerPanel
	Overview            overviewPanel
	Notice              string
}

func (d dashboardData) IsOverview() bool { return d.View == dashboardViewOverview }
func (d dashboardData) IsAliases() bool  { return d.View == dashboardViewAliases }
func (d dashboardData) IsMail() bool     { return d.View == dashboardViewMail }

func (r readerPanel) IsOpen() bool       { return r.State == readerStateOpen }
func (r readerPanel) IsMissing() bool    { return r.State == readerStateMissing }
func (r readerPanel) IsFailed() bool     { return r.State == readerStateFailed }
func (r readerPanel) HasSelection() bool { return r.State != readerStateEmpty }
func (r readerPanel) ShowsText() bool    { return r.Body == bodyFormatText }

var receivedOptionLabels = []selectOption{
	{Value: string(receivedWithinAny), Label: "Any time"},
	{Value: string(receivedWithinDay), Label: "Last 24 hours"},
	{Value: string(receivedWithinWeek), Label: "Last 7 days"},
	{Value: string(receivedWithinMonth), Label: "Last 30 days"},
}

func buildReceivedOptions(selected receivedWithin) []selectOption {
	options := make([]selectOption, len(receivedOptionLabels))
	for index, option := range receivedOptionLabels {
		option.IsSelected = option.Value == string(selected)
		options[index] = option
	}

	return options
}

func buildAliasOptions(domain string, aliases []mailbox.Alias, selected string) []selectOption {
	options := []selectOption{{Value: "", Label: "All aliases @" + domain, IsSelected: selected == ""}}
	hasSelected := selected == ""
	for _, alias := range aliases {
		isSelected := alias.Address == selected
		hasSelected = hasSelected || isSelected
		options = append(options, selectOption{Value: alias.Address, Label: alias.Address, IsSelected: isSelected})
	}
	if !hasSelected {
		options = append(options, selectOption{Value: selected, Label: selected + " (not found)", IsSelected: true})
	}

	return options
}

func buildAliasRows(aliases []mailbox.Alias, filters dashboardFilters, now time.Time) []aliasRow {
	rows := make([]aliasRow, 0, len(aliases))
	for _, alias := range aliases {
		status := classifyAlias(alias, now)
		rows = append(rows, aliasRow{
			Alias:       alias,
			Status:      status,
			StatusLabel: aliasStatusLabels[status],
			FilterHref:  filters.withAlias(alias.Address).href(),
			IsSelected:  alias.Address == filters.Alias,
		})
	}

	return rows
}

func classifyAlias(alias mailbox.Alias, now time.Time) aliasStatus {
	if !alias.ExpiresAt.After(now) {
		return aliasStatusExpired
	}
	if alias.ExpiresAt.Sub(now) <= aliasExpiringSoonWindow {
		return aliasStatusExpiring
	}

	return aliasStatusActive
}

func countAliasesByStatus(rows []aliasRow, status aliasStatus) int {
	count := 0
	for _, row := range rows {
		if row.Status == status {
			count++
		}
	}

	return count
}

func buildMessageRows(messages []mailbox.Message, filters dashboardFilters) []messageRow {
	rows := make([]messageRow, 0, len(messages))
	for _, message := range messages {
		rows = append(rows, messageRow{
			Message:    message,
			Href:       filters.withOpenMessage(message.AliasAddress, message.ID).href(),
			IsSelected: message.AliasAddress == filters.OpenAlias && message.ID == filters.OpenMessageID,
		})
	}

	return rows
}

func buildPagination(filters dashboardFilters, total int) pagination {
	if total == 0 {
		return pagination{}
	}

	lastPage := pageCount(total)
	current := min(filters.Page, lastPage)
	result := pagination{
		FirstItem: (current-1)*messagePageSize + 1,
		LastItem:  min(current*messagePageSize, total),
		Total:     total,
		Links:     buildPageLinks(filters, current, lastPage),
	}
	if current > firstPage {
		result.PreviousHref = filters.withPage(current - 1).href()
	}
	if current < lastPage {
		result.NextHref = filters.withPage(current + 1).href()
	}

	return result
}

func buildPageLinks(filters dashboardFilters, current int, lastPage int) []pageLink {
	links := make([]pageLink, 0)
	previousNumber := 0
	for number := firstPage; number <= lastPage; number++ {
		isEdge := number == firstPage || number == lastPage
		isNearCurrent := number >= current-paginationNeighborPages && number <= current+paginationNeighborPages
		if !isEdge && !isNearCurrent {
			continue
		}
		if number > previousNumber+1 {
			links = append(links, pageLink{IsGap: true})
		}
		links = append(links, pageLink{Number: number, Href: filters.withPage(number).href(), IsCurrent: number == current})
		previousNumber = number
	}

	return links
}

func pageCount(total int) int {
	return max((total+messagePageSize-1)/messagePageSize, firstPage)
}

func buildReader(message mailbox.Message, filters dashboardFilters) readerPanel {
	body := filters.Body
	if message.HTMLBody == "" {
		body = bodyFormatText
	}
	reader := readerPanel{
		State:     readerStateOpen,
		Message:   message,
		Body:      body,
		TextHref:  filters.withBody(bodyFormatText).href(),
		CloseHref: filters.withoutOpenMessage().href(),
		CopyText:  emailCopyText(message),
	}
	if message.HTMLBody != "" {
		reader.FormattedDocument = emailFramePreamble + message.HTMLBody
		reader.FormattedHref = filters.withBody(bodyFormatFormatted).href()
	}

	return reader
}

func emailCopyText(message mailbox.Message) string {
	return fmt.Sprintf(
		"From: %s\nTo: %s\nSubject: %s\nDate: %s\nMessage-ID: %s\n\n%s",
		message.Sender,
		message.AliasAddress,
		message.Subject,
		message.ReceivedAt.Format(emailCopyDateLayout),
		message.ID,
		message.PlainBody,
	)
}
