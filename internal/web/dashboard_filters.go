package web

import (
	"net/url"
	"strconv"
	"strings"
	"time"
)

type dashboardView string

const (
	dashboardViewOverview dashboardView = "overview"
	dashboardViewAliases  dashboardView = "aliases"
	dashboardViewMail     dashboardView = "mail"
)

type receivedWithin string

const (
	receivedWithinDay   receivedWithin = "24h"
	receivedWithinWeek  receivedWithin = "7d"
	receivedWithinMonth receivedWithin = "30d"
	receivedWithinAny   receivedWithin = "all"
)

type bodyFormat string

const (
	bodyFormatFormatted bodyFormat = "formatted"
	bodyFormatText      bodyFormat = "text"
)

const (
	dashboardPath      = "/dashboard"
	queryView          = "view"
	querySearch        = "q"
	queryAlias         = "alias"
	queryReceived      = "received"
	queryPage          = "page"
	queryOpenAlias     = "open"
	queryOpenMessageID = "id"
	queryBody          = "body"
	maxSearchRunes     = 200
	maxPageNumber      = 10000
	firstPage          = 1
)

var receivedWithinDurations = map[receivedWithin]time.Duration{
	receivedWithinDay:   24 * time.Hour,
	receivedWithinWeek:  7 * 24 * time.Hour,
	receivedWithinMonth: 30 * 24 * time.Hour,
}

type dashboardFilters struct {
	View          dashboardView
	Search        string
	Alias         string
	Received      receivedWithin
	Page          int
	OpenAlias     string
	OpenMessageID string
	Body          bodyFormat
}

func parseDashboardFilters(values url.Values) dashboardFilters {
	return dashboardFilters{
		View:          parseDashboardView(values.Get(queryView)),
		Search:        truncateRunes(strings.TrimSpace(values.Get(querySearch)), maxSearchRunes),
		Alias:         strings.ToLower(strings.TrimSpace(values.Get(queryAlias))),
		Received:      parseReceivedWithin(values.Get(queryReceived)),
		Page:          parsePageNumber(values.Get(queryPage)),
		OpenAlias:     strings.ToLower(strings.TrimSpace(values.Get(queryOpenAlias))),
		OpenMessageID: strings.TrimSpace(values.Get(queryOpenMessageID)),
		Body:          parseBodyFormat(values.Get(queryBody)),
	}
}

func parseDashboardView(value string) dashboardView {
	switch view := dashboardView(value); view {
	case dashboardViewOverview, dashboardViewAliases, dashboardViewMail:
		return view
	default:
		return dashboardViewMail
	}
}

func parseReceivedWithin(value string) receivedWithin {
	switch received := receivedWithin(value); received {
	case receivedWithinDay, receivedWithinWeek, receivedWithinMonth, receivedWithinAny:
		return received
	default:
		return receivedWithinAny
	}
}

func parseBodyFormat(value string) bodyFormat {
	if bodyFormat(value) == bodyFormatText {
		return bodyFormatText
	}

	return bodyFormatFormatted
}

func parsePageNumber(value string) int {
	page, err := strconv.Atoi(value)
	if err != nil || page < firstPage {
		return firstPage
	}

	return min(page, maxPageNumber)
}

func truncateRunes(value string, maxRunes int) string {
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}

	return string(runes[:maxRunes])
}

func (f dashboardFilters) receivedAfter(now time.Time) time.Time {
	duration, isBounded := receivedWithinDurations[f.Received]
	if !isBounded {
		return time.Time{}
	}

	return now.Add(-duration)
}

func (f dashboardFilters) hasMessageFilters() bool {
	return f.Search != "" || f.Alias != "" || f.Received != receivedWithinAny
}

func (f dashboardFilters) hasOpenMessage() bool {
	return f.OpenAlias != "" && f.OpenMessageID != ""
}

func (f dashboardFilters) href() string {
	values := url.Values{}
	setQueryValue(values, queryView, string(f.View), string(dashboardViewMail))
	setQueryValue(values, querySearch, f.Search, "")
	setQueryValue(values, queryAlias, f.Alias, "")
	setQueryValue(values, queryReceived, string(f.Received), string(receivedWithinAny))
	setQueryValue(values, queryPage, strconv.Itoa(f.Page), strconv.Itoa(firstPage))
	if f.hasOpenMessage() {
		values.Set(queryOpenAlias, f.OpenAlias)
		values.Set(queryOpenMessageID, f.OpenMessageID)
		setQueryValue(values, queryBody, string(f.Body), string(bodyFormatFormatted))
	}

	encoded := values.Encode()
	if encoded == "" {
		return dashboardPath
	}

	return dashboardPath + "?" + encoded
}

func setQueryValue(values url.Values, key string, value string, defaultValue string) {
	if value != defaultValue {
		values.Set(key, value)
	}
}

func (f dashboardFilters) withView(view dashboardView) dashboardFilters {
	f.View = view
	return f
}

func (f dashboardFilters) withPage(page int) dashboardFilters {
	f.Page = page
	return f
}

func (f dashboardFilters) withAlias(address string) dashboardFilters {
	f.View = dashboardViewMail
	f.Alias = address
	f.Page = firstPage
	return f
}

func (f dashboardFilters) withOpenMessage(address string, messageID string) dashboardFilters {
	f.View = dashboardViewMail
	f.OpenAlias = address
	f.OpenMessageID = messageID
	return f
}

func (f dashboardFilters) withoutOpenMessage() dashboardFilters {
	f.OpenAlias = ""
	f.OpenMessageID = ""
	f.Body = bodyFormatFormatted
	return f
}

func (f dashboardFilters) withBody(format bodyFormat) dashboardFilters {
	f.Body = format
	return f
}
