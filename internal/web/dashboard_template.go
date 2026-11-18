package web

import (
	"html/template"
	"strings"
	"time"
)

const (
	fallbackTimeLayout = "Jan 2, 15:04 UTC"
	fallbackDateLayout = "2006-01-02"
)

var dashboardTemplateFuncs = template.FuncMap{
	"isoTime":   func(value time.Time) string { return value.UTC().Format(time.RFC3339) },
	"shortTime": func(value time.Time) string { return value.UTC().Format(fallbackTimeLayout) },
	"shortDate": func(value time.Time) string { return value.UTC().Format(fallbackDateLayout) },
	"testForm":  newTestFormView,
	"address":   breakableAddress,
}

func breakableAddress(address string) template.HTML {
	localPart, domain, hasDomain := strings.Cut(address, "@")
	if !hasDomain {
		return template.HTML(template.HTMLEscapeString(address))
	}

	return template.HTML(template.HTMLEscapeString(localPart) + "<wbr>@" + template.HTMLEscapeString(domain))
}

const dashboardTemplate = `{{define "icon-mail"}}<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="3.5" y="5.5" width="17" height="13" rx="2"/><path d="m4 7 8 6 8-6"/></svg>{{end}}
{{define "icon-overview"}}<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="4" width="7" height="7" rx="1.5"/><rect x="13" y="4" width="7" height="7" rx="1.5"/><rect x="4" y="13" width="7" height="7" rx="1.5"/><rect x="13" y="13" width="7" height="7" rx="1.5"/></svg>{{end -}}
{{define "icon-alias"}}<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="3.5"/><path d="M15.5 12v1.5a2.5 2.5 0 0 0 5 0V12a8.5 8.5 0 1 0-3.4 6.8"/></svg>{{end -}}
{{define "icon-inbox"}}<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 13h4l1.5 2.5h5L16 13h4"/><path d="M6 5h12l2 8v5.5a1.5 1.5 0 0 1-1.5 1.5h-13A1.5 1.5 0 0 1 4 18.5V13z"/></svg>{{end -}}
{{define "icon-search"}}<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="6.5"/><path d="m20 20-4.2-4.2"/></svg>{{end -}}
{{define "icon-refresh"}}<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M19.5 12a7.5 7.5 0 1 1-2.2-5.3"/><path d="M19.5 4.5v4.5H15"/></svg>{{end -}}
{{define "icon-plus"}}<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg>{{end -}}
{{define "icon-attachment"}}<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m20 11.5-7.8 7.8a4.6 4.6 0 0 1-6.5-6.5l8.2-8.2a3.1 3.1 0 0 1 4.4 4.4l-8.2 8.2a1.5 1.5 0 0 1-2.2-2.2l7.5-7.5"/></svg>{{end -}}

{{define "status-pill"}}<span class="pill pill-{{.Status}}">{{.StatusLabel}}</span>{{end -}}

{{define "test-form"}}<form class="test" method="post" action="/dashboard/aliases/test" data-address="{{.Address}}">
  <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
  <input type="hidden" name="address" value="{{.Address}}">
  <button class="button ghost small" type="submit">Send test</button>
  <span class="test-status" role="status"></span>
</form>{{end}}

{{define "alias-pane"}}
<section class="pane alias-pane" aria-labelledby="aliases-heading">
  <header class="pane-header">
    <h2 id="aliases-heading">Aliases <span class="count">({{len .Aliases}})</span></h2>
    <button class="button primary small" type="button" popovertarget="create-alias">{{template "icon-plus"}}Create alias</button>
  </header>
  <div class="pane-tools">
    <label class="inline-search">{{template "icon-search"}}<span class="visually-hidden">Filter aliases</span><input id="alias-search" type="search" placeholder="Filter addresses…" autocomplete="off"></label>
  </div>
  {{if .AliasesErrorMessage}}
  <div class="state error" role="alert">{{.AliasesErrorMessage}}</div>
  {{else if not .Aliases}}
  <div class="state"><strong>No aliases yet</strong><span>Create a random alias or a numbered batch to start receiving mail.</span></div>
  {{else if .IsAliases}}
  <div class="pane-scroll">
    <table class="alias-table">
      <thead><tr><th scope="col">Alias address</th><th scope="col">Status</th><th scope="col">Created</th><th scope="col">Expires</th><th scope="col"><span class="visually-hidden">Actions</span></th></tr></thead>
      <tbody>
      {{range .Aliases}}
        <tr data-alias-row="{{.Alias.Address}}">
          <td class="address-cell">{{address .Alias.Address}}</td>
          <td>{{template "status-pill" .}}</td>
          <td><time datetime="{{isoTime .Alias.CreatedAt}}" data-local-time="date">{{shortDate .Alias.CreatedAt}}</time></td>
          <td><time datetime="{{isoTime .Alias.ExpiresAt}}" data-local-time="full">{{shortTime .Alias.ExpiresAt}}</time></td>
          <td>
            <div class="row-actions">
              <button class="button ghost small" type="button" data-copy="{{.Alias.Address}}">Copy</button>
              <a class="button ghost small" href="{{.FilterHref}}">View mail</a>
              {{template "test-form" (testForm $.CSRFToken .Alias.Address)}}
              <form method="post" action="/dashboard/aliases/delete">
                <input type="hidden" name="csrf_token" value="{{$.CSRFToken}}">
                <input type="hidden" name="view" value="{{$.View}}">
                <input type="hidden" name="address" value="{{.Alias.Address}}">
                <button class="button danger small" type="submit">Delete</button>
              </form>
            </div>
          </td>
        </tr>
      {{end}}
      </tbody>
    </table>
    <div class="state" id="alias-search-empty" hidden>No aliases match this filter.</div>
  </div>
  {{else}}
  <div class="alias-columns" aria-hidden="true"><span>Alias address</span><span>Status</span><span>Expiry</span></div>
  <div class="pane-scroll">
    <ul class="alias-list">
    {{range .Aliases}}
      <li data-alias-row="{{.Alias.Address}}">
        <a class="alias-row{{if .IsSelected}} is-selected{{end}}" href="{{.FilterHref}}"{{if .IsSelected}} aria-current="true"{{end}}>
          <span class="alias-address">{{address .Alias.Address}}</span>
          {{template "status-pill" .}}
          <time datetime="{{isoTime .Alias.ExpiresAt}}" data-local-time="date">{{shortDate .Alias.ExpiresAt}}</time>
        </a>
      </li>
    {{end}}
    </ul>
    <div class="state" id="alias-search-empty" hidden>No aliases match this filter.</div>
  </div>
  {{end}}
</section>
{{end -}}

{{define "message-list"}}
<ol class="message-list">
{{range .}}
  <li>
    <a class="message-row{{if .IsSelected}} is-selected{{end}}" href="{{.Href}}"{{if .IsSelected}} aria-current="true"{{end}}>
      <time class="cell-time" datetime="{{isoTime .Message.ReceivedAt}}" data-local-time="relative">{{shortTime .Message.ReceivedAt}}</time>
      <span class="cell-alias">{{address .Message.AliasAddress}}</span>
      <span class="cell-sender">{{.Message.Sender}}</span>
      <span class="cell-subject"><span class="subject-text">{{if .Message.Subject}}{{.Message.Subject}}{{else}}(no subject){{end}}</span>{{if .Message.VerificationCode}} <span class="code-chip">{{.Message.VerificationCode}}</span>{{end}}</span>
      <span class="cell-attachment">{{if .Message.AttachmentCount}}{{template "icon-attachment"}}<span class="visually-hidden">Has {{.Message.AttachmentCount}} attachment(s)</span>{{end}}</span>
    </a>
  </li>
{{end -}}
</ol>
{{end -}}

{{define "message-columns"}}<div class="message-columns" aria-hidden="true"><span>Received</span><span>Alias</span><span>Sender</span><span>Subject</span><span>{{template "icon-attachment"}}</span></div>{{end -}}

{{define "inbox-pane"}}
<section class="pane inbox-pane" aria-labelledby="inbox-heading">
  <header class="pane-header">
    <h2 id="inbox-heading">{{if .Filters.Alias}}Mail for {{address .Filters.Alias}}{{else}}All mail{{end}} <span class="count">({{.Inbox.Pagination.Total}})</span></h2>
  </header>
  {{if .Filters.Alias}}
  <div class="alias-toolbar">
    <button class="button ghost small" type="button" data-copy="{{.Filters.Alias}}">Copy address</button>
    {{template "test-form" (testForm .CSRFToken .Filters.Alias)}}
    <a class="button ghost small" href="{{.ClearAliasHref}}">Show all aliases</a>
  </div>
  {{end}}
  {{template "message-columns"}}
  <div class="pane-scroll">
    {{if .Inbox.ErrorMessage}}
    <div class="state error" role="alert"><strong>Mail unavailable</strong><span>{{.Inbox.ErrorMessage}}</span></div>
    {{else if .Inbox.Rows}}
    {{template "message-list" .Inbox.Rows}}
    {{else if .Inbox.HasFilters}}
    <div class="state"><strong>No messages match these filters</strong><span>Try a wider date range or a different search.</span><a class="button ghost small" href="/dashboard">Clear filters</a></div>
    {{else}}
    <div class="state"><strong>No mail yet</strong><span>Messages delivered to any alias on {{.Domain}} appear here.</span></div>
    {{end}}
  </div>
  {{with .Inbox.Pagination}}{{if .Total}}
  <footer class="pagination">
    <span>Showing {{.FirstItem}}–{{.LastItem}} of {{.Total}}</span>
    <nav aria-label="Pagination">
      {{if .PreviousHref}}<a class="page-link" href="{{.PreviousHref}}" aria-label="Previous page">‹</a>{{else}}<span class="page-link" aria-disabled="true">‹</span>{{end}}
      {{range .Links}}{{if .IsGap}}<span class="page-gap" aria-hidden="true">…</span>{{else}}<a class="page-link" href="{{.Href}}"{{if .IsCurrent}} aria-current="page"{{end}}>{{.Number}}</a>{{end}}{{end}}
      {{if .NextHref}}<a class="page-link" href="{{.NextHref}}" aria-label="Next page">›</a>{{else}}<span class="page-link" aria-disabled="true">›</span>{{end}}
    </nav>
  </footer>
  {{end}}{{end}}
</section>
{{end -}}

{{define "reader-pane"}}
<section class="pane reader-pane" aria-labelledby="reader-heading">
{{with .Reader}}
  {{if .IsOpen}}
  <header class="reader-header">
    <a class="back-link" href="{{.CloseHref}}">‹ Back to mail</a>
    <h2 id="reader-heading">{{if .Message.Subject}}{{.Message.Subject}}{{else}}(no subject){{end}}</h2>
    <div class="reader-actions">
      <button class="button ghost small" type="button" data-copy="{{.CopyText}}">Copy email</button>
      <a class="button ghost small reader-close" href="{{.CloseHref}}" aria-label="Close message">Close</a>
    </div>
  </header>
  <dl class="reader-meta">
    <dt>From</dt><dd>{{.Message.Sender}}</dd>
    <dt>To</dt><dd>{{address .Message.AliasAddress}}</dd>
    <dt>Received</dt><dd><time datetime="{{isoTime .Message.ReceivedAt}}" data-local-time="full">{{shortTime .Message.ReceivedAt}}</time></dd>
    {{if .Message.VerificationCode}}<dt>Code</dt><dd><span class="code-chip large">{{.Message.VerificationCode}}</span> <button class="button ghost small" type="button" data-copy="{{.Message.VerificationCode}}">Copy code</button></dd>{{end}}
    {{if .Message.VerificationURL}}<dt>Link</dt><dd><a class="verification-link" href="{{.Message.VerificationURL}}" target="_blank" rel="noopener noreferrer">Open verification link</a></dd>{{end}}
    {{if .Message.AttachmentCount}}<dt>Files</dt><dd>{{.Message.AttachmentCount}} attachment(s), not stored</dd>{{end}}
  </dl>
  <nav class="tabs" aria-label="Message body format">
    {{if .FormattedHref}}<a class="tab" href="{{.FormattedHref}}"{{if not .ShowsText}} aria-current="page"{{end}}>Formatted</a>{{else}}<span class="tab" aria-disabled="true" title="This message has no HTML body">Formatted</span>{{end}}
    <a class="tab" href="{{.TextHref}}"{{if .ShowsText}} aria-current="page"{{end}}>Text</a>
  </nav>
  <div class="reader-body">
    {{if .ShowsText}}
    <pre class="email-text">{{if .Message.PlainBody}}{{.Message.PlainBody}}{{else}}(This message has no text body.){{end}}</pre>
    {{else}}
    <iframe class="email-frame" title="Formatted email body" sandbox="" referrerpolicy="no-referrer" srcdoc="{{.FormattedDocument}}"></iframe>
    {{end}}
  </div>
  {{else if .IsMissing}}
  <div class="state"><a class="back-link" href="{{.CloseHref}}">‹ Back to mail</a><strong id="reader-heading">Message not available</strong><span>It may have expired, or its alias was deleted.</span><a class="button ghost small" href="{{.CloseHref}}">Close</a></div>
  {{else if .IsFailed}}
  <div class="state error" role="alert"><a class="back-link" href="{{.CloseHref}}">‹ Back to mail</a><strong id="reader-heading">Could not load this message</strong><span>Try Refresh.</span></div>
  {{else}}
  <div class="state"><strong id="reader-heading">No message selected</strong><span>Choose a message to read its metadata and body.</span></div>
  {{end}}
{{end -}}
</section>
{{end -}}

{{define "overview"}}
<div class="overview">
  <section class="stats" aria-label="Mailbox summary">
    <div class="stat"><span class="stat-label">Active aliases</span><strong>{{.Overview.ActiveAliases}}</strong></div>
    <div class="stat"><span class="stat-label">Expiring within 24h</span><strong>{{.Overview.ExpiringAliases}}</strong></div>
    <div class="stat"><span class="stat-label">Mail in last 24h</span><strong>{{.Overview.MessagesLastDay}}</strong></div>
    <div class="stat"><span class="stat-label">Recent mail indexed</span><strong>{{.Overview.IndexedMessages}}</strong></div>
  </section>
  <section class="pane" aria-labelledby="recent-heading">
    <header class="pane-header"><h2 id="recent-heading">Latest mail</h2><a class="button ghost small" href="{{.MailHref}}">Open all mail</a></header>
    {{template "message-columns"}}
    <div class="pane-scroll">
      {{if .Overview.ErrorMessage}}
      <div class="state error" role="alert">{{.Overview.ErrorMessage}}</div>
      {{else if .Overview.Recent}}
      {{template "message-list" .Overview.Recent}}
      {{else}}
      <div class="state"><strong>No mail yet</strong><span>Messages delivered to any alias on {{.Domain}} appear here.</span></div>
      {{end}}
    </div>
  </section>
</div>
{{end -}}

<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Mailbox Admin · {{.Domain}}</title>
  <style>
    :root {
      color-scheme: dark;
      --bg: #0c1018; --sidebar: #0a0e15; --panel: #111723; --panel-raised: #161e2c; --input: #0d131e;
      --border: #222c3e; --border-strong: #354158;
      --text: #f4f6fb; --text-soft: #d5deed; --muted: #91a0b7; --faint: #6c7a91;
      --accent: #83afff; --accent-strong: #a9c7ff; --accent-soft: rgba(131, 175, 255, .13); --accent-line: rgba(131, 175, 255, .45);
      --success: #9be2be; --success-soft: rgba(70, 170, 120, .16);
      --warning: #f1c97c; --warning-soft: rgba(210, 160, 60, .16);
      --danger: #ffb9bd; --danger-soft: rgba(150, 50, 60, .22);
      font: 14px/1.45 Inter, ui-sans-serif, system-ui, sans-serif;
    }
    * { box-sizing: border-box; }
    [hidden] { display: none !important; }
    html, body { height: 100%; }
    body { margin: 0; background: var(--bg); color: var(--text); }
    a { color: inherit; }
    :focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
    .visually-hidden { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; border: 0; }
    .mono { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: .92em; }
    .icon { width: 18px; height: 18px; flex: none; fill: none; stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; }

    .app { display: grid; grid-template-columns: 216px minmax(0, 1fr); height: 100dvh; }
    .sidebar { display: flex; flex-direction: column; gap: 22px; padding: 20px 12px; border-right: 1px solid var(--border); background: var(--sidebar); }
    .brand { display: flex; align-items: center; gap: 10px; padding: 0 8px; color: var(--accent); }
    .brand .icon { width: 28px; height: 28px; }
    .brand strong { display: block; color: var(--text); font-size: 1.02rem; }
    .brand span { display: block; color: var(--muted); font-size: .8rem; overflow-wrap: anywhere; }
    .nav { display: grid; gap: 4px; }
    .nav a { display: flex; align-items: center; gap: 10px; padding: 9px 10px; border-radius: 9px; color: var(--muted); text-decoration: none; font-weight: 600; }
    .nav a:hover { color: var(--text); background: var(--panel); }
    .nav a[aria-current="page"] { color: var(--text); background: var(--accent-soft); box-shadow: inset 2px 0 var(--accent); }
    .logout { margin: auto 0 0; padding: 0 8px; }

    .main { display: flex; flex-direction: column; gap: 14px; min-width: 0; min-height: 0; padding: 18px 20px 20px; }
    .page-header h1 { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; margin: 0; font-size: 1.35rem; letter-spacing: -.02em; overflow-wrap: anywhere; }
    .page-header p { margin: 4px 0 0; color: var(--muted); }
    .badge { padding: 2px 9px; border: 1px solid rgba(155, 226, 190, .35); border-radius: 999px; color: var(--success); background: var(--success-soft); font-size: .74rem; font-weight: 600; letter-spacing: 0; }
    .notice { margin: 0; padding: 9px 12px; border: 1px solid var(--accent-line); border-radius: 9px; background: var(--accent-soft); color: var(--accent-strong); }

    .filters { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
    .search-field { display: flex; flex: 1 1 280px; align-items: center; gap: 8px; min-width: 0; height: 38px; padding: 0 4px 0 12px; border: 1px solid var(--border-strong); border-radius: 9px; background: var(--input); color: var(--muted); }
    .search-field:focus-within { border-color: var(--accent); }
    .search-field input { flex: 1; min-width: 0; height: 100%; border: 0; outline: 0; color: var(--text); background: transparent; font: inherit; }
    .filter { display: flex; align-items: center; gap: 8px; color: var(--muted); }
    select { max-width: 260px; height: 38px; padding: 0 10px; border: 1px solid var(--border-strong); border-radius: 9px; color: var(--text); background: var(--input); font: inherit; text-overflow: ellipsis; }

    .button { display: inline-flex; align-items: center; justify-content: center; gap: 6px; height: 38px; padding: 0 14px; border: 1px solid transparent; border-radius: 9px; font: 600 .9rem Inter, ui-sans-serif, system-ui, sans-serif; text-decoration: none; white-space: nowrap; cursor: pointer; }
    .button.small { height: 30px; padding: 0 10px; font-size: .8rem; }
    .button.small .icon { width: 15px; height: 15px; }
    .button.primary { color: #07101e; background: var(--accent); }
    .button.primary:hover { background: var(--accent-strong); }
    .button.ghost { color: var(--text-soft); background: transparent; border-color: var(--border-strong); }
    .button.ghost:hover { border-color: var(--accent-line); color: var(--text); }
    .button.danger { color: var(--danger); background: transparent; border-color: #5c3036; }
    .button:disabled { cursor: wait; opacity: .7; }

    .workspace { display: grid; flex: 1; min-height: 0; gap: 12px; grid-template-columns: minmax(250px, 300px) minmax(0, 1.3fr) minmax(340px, 1fr); }
    .workspace.single { grid-template-columns: minmax(0, 1fr); }
    .pane { display: flex; flex-direction: column; min-width: 0; min-height: 0; overflow: hidden; border: 1px solid var(--border); border-radius: 12px; background: var(--panel); }
    .pane-header { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 12px 14px; border-bottom: 1px solid var(--border); }
    .pane-header h2 { margin: 0; font-size: 1.02rem; overflow-wrap: anywhere; }
    .count { color: var(--muted); font-weight: 500; }
    .pane-tools { padding: 10px 14px; border-bottom: 1px solid var(--border); }
    .inline-search { display: flex; align-items: center; gap: 8px; height: 32px; padding: 0 10px; border: 1px solid var(--border-strong); border-radius: 8px; background: var(--input); color: var(--muted); }
    .inline-search .icon { width: 15px; height: 15px; }
    .inline-search input { flex: 1; min-width: 0; border: 0; outline: 0; color: var(--text); background: transparent; font: inherit; }
    .pane-scroll { flex: 1; min-height: 0; overflow: auto; }

    .alias-columns, .alias-row { display: grid; grid-template-columns: minmax(0, 1fr) auto 78px; align-items: center; gap: 8px; padding: 8px 14px; }
    .alias-columns, .message-columns { color: var(--faint); font-size: .74rem; font-weight: 700; letter-spacing: .02em; text-transform: uppercase; border-bottom: 1px solid var(--border); }
    .alias-list, .message-list { margin: 0; padding: 0; list-style: none; }
    .alias-list li + li, .message-list li + li { border-top: 1px solid var(--border); }
    .alias-row { text-decoration: none; color: var(--text-soft); }
    .alias-row:hover, .message-row:hover { background: var(--panel-raised); }
    .alias-row.is-selected, .message-row.is-selected { background: var(--accent-soft); box-shadow: inset 2px 0 var(--accent); }
    .alias-address, .address-cell, .message-row > .cell-alias { overflow-wrap: break-word; }
    .alias-row time { color: var(--muted); font-size: .8rem; text-align: right; }
    .pill { display: inline-flex; align-items: center; gap: 5px; padding: 1px 8px; border-radius: 999px; font-size: .72rem; font-weight: 600; white-space: nowrap; }
    .pill::before { content: ""; width: 6px; height: 6px; border-radius: 50%; background: currentColor; }
    .pill-active { color: var(--success); background: var(--success-soft); }
    .pill-expiring { color: var(--warning); background: var(--warning-soft); }
    .pill-expired { color: var(--muted); background: rgba(145, 160, 183, .14); }

    .alias-table { width: 100%; border-collapse: collapse; }
    .alias-table th { position: sticky; top: 0; z-index: 1; padding: 9px 14px; color: var(--faint); background: var(--panel); font-size: .74rem; text-align: left; text-transform: uppercase; border-bottom: 1px solid var(--border); }
    .alias-table td { padding: 9px 14px; border-bottom: 1px solid var(--border); color: var(--text-soft); vertical-align: middle; }
    .alias-table td time { white-space: nowrap; }
    .row-actions { display: flex; justify-content: flex-end; gap: 6px; }
    .row-actions form { margin: 0; }
    .test { display: inline-flex; flex-wrap: wrap; align-items: center; gap: 6px; margin: 0; }
    .test-status { color: var(--muted); font-size: .76rem; }
    .test-status:empty { display: none; }
    .test-status.success { color: var(--success); }
    .test-status.error { color: var(--danger); }
    .alias-toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 8px 14px; border-bottom: 1px solid var(--border); background: var(--panel-raised); }

    .message-columns, .message-row { display: grid; grid-template-columns: 104px minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.35fr) 20px; align-items: start; gap: 12px; padding: 9px 14px; }
    .message-row { color: var(--text-soft); text-decoration: none; }
    .message-row > * { min-width: 0; overflow-wrap: anywhere; }
    .cell-time { color: var(--text); font-weight: 600; white-space: nowrap; }
    .cell-alias, .cell-sender { color: var(--muted); }
    .subject-text { display: -webkit-box; overflow: hidden; color: var(--text); -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
    .cell-attachment { color: var(--muted); }
    .cell-attachment .icon, .message-columns .icon { width: 15px; height: 15px; }
    .code-chip { display: inline-block; margin-top: 3px; padding: 0 6px; border: 1px solid var(--accent-line); border-radius: 6px; color: var(--accent-strong); font: 700 .78rem ui-monospace, SFMono-Regular, monospace; letter-spacing: .06em; }
    .code-chip.large { margin: 0; padding: 2px 8px; font-size: 1rem; }

    .pagination { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; padding: 10px 14px; border-top: 1px solid var(--border); color: var(--muted); }
    .pagination nav { display: flex; flex-wrap: wrap; gap: 4px; }
    .page-link { display: inline-grid; place-items: center; min-width: 30px; height: 30px; padding: 0 8px; border: 1px solid var(--border-strong); border-radius: 7px; color: var(--text-soft); text-decoration: none; }
    .page-link[aria-current="page"] { color: #07101e; background: var(--accent); border-color: var(--accent); font-weight: 700; }
    .page-link[aria-disabled="true"] { opacity: .4; }
    .page-gap { align-self: center; padding: 0 4px; color: var(--faint); }

    .reader-header { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: start; gap: 10px; padding: 12px 14px 8px; }
    .reader-header h2 { margin: 0; font-size: 1.12rem; overflow-wrap: anywhere; }
    .reader-actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 6px; }
    .back-link { display: none; color: var(--accent); font-weight: 600; text-decoration: none; }
    .reader-meta { display: grid; grid-template-columns: max-content minmax(0, 1fr); gap: 4px 16px; margin: 0; padding: 0 14px 10px; }
    .reader-meta dt { color: var(--muted); }
    .reader-meta dd { margin: 0; color: var(--text-soft); overflow-wrap: anywhere; }
    .verification-link { color: var(--accent); }
    .tabs { display: flex; gap: 4px; padding: 0 14px; border-bottom: 1px solid var(--border); }
    .tab { padding: 8px 14px; border-bottom: 2px solid transparent; color: var(--muted); text-decoration: none; font-weight: 600; }
    .tab[aria-current="page"] { color: var(--text); border-bottom-color: var(--accent); }
    .tab[aria-disabled="true"] { opacity: .45; cursor: not-allowed; }
    .reader-body { display: flex; flex: 1; min-height: 0; padding: 12px; }
    .email-frame { flex: 1; width: 100%; min-height: 360px; border: 0; border-radius: 8px; background: #fff; }
    .email-text { flex: 1; margin: 0; padding: 4px 2px; overflow: auto; color: var(--text-soft); white-space: pre-wrap; overflow-wrap: anywhere; font: .85rem/1.6 ui-monospace, SFMono-Regular, monospace; }

    .state { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; min-height: 160px; padding: 32px 20px; color: var(--muted); text-align: center; }
    .state strong { color: var(--text-soft); }
    .state .back-link { align-self: flex-start; }
    .state.error { color: var(--danger); }

    .overview { display: flex; flex: 1; flex-direction: column; gap: 12px; min-height: 0; }
    .overview .pane { flex: 1; }
    .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 12px; }
    .stat { padding: 14px 16px; border: 1px solid var(--border); border-radius: 12px; background: var(--panel); }
    .stat-label { color: var(--muted); font-size: .8rem; }
    .stat strong { display: block; margin-top: 4px; font-size: 1.6rem; letter-spacing: -.02em; }

    .create-popover { width: min(440px, calc(100% - 32px)); padding: 0; border: 1px solid var(--border-strong); border-radius: 14px; color: var(--text); background: var(--panel); box-shadow: 0 30px 90px rgba(0, 0, 0, .55); }
    .create-popover::backdrop { background: rgba(3, 6, 12, .7); }
    .create-popover header { display: flex; align-items: center; justify-content: space-between; padding: 12px 16px; border-bottom: 1px solid var(--border); }
    .create-popover h2 { margin: 0; font-size: 1rem; }
    .create-popover form { display: grid; gap: 10px; padding: 14px 16px; }
    .create-popover form + form { border-top: 1px solid var(--border); }
    .create-popover h3 { margin: 0; color: var(--text-soft); font-size: .86rem; }
    .create-popover p { margin: 0; color: var(--muted); font-size: .8rem; }
    .field-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(90px, 1fr)); gap: 8px; }
    .field-row label { display: grid; gap: 4px; color: var(--muted); font-size: .76rem; }
    .create-popover input { min-width: 0; height: 36px; padding: 0 10px; border: 1px solid var(--border-strong); border-radius: 8px; color: var(--text); background: var(--input); font: inherit; }

    @media (max-width: 1360px) {
      .workspace { grid-template-columns: minmax(0, 1.25fr) minmax(320px, 1fr); }
      .workspace .alias-pane { display: none; }
      .workspace.single .alias-pane { display: flex; }
    }
    @media (max-width: 1100px) {
      .message-columns { display: none; }
      .message-row { grid-template-columns: minmax(0, 1fr) auto; grid-template-areas: "subject time" "sender attachment" "alias alias"; gap: 2px 10px; }
      .cell-subject { grid-area: subject; }
      .cell-time { grid-area: time; color: var(--muted); font-weight: 500; font-size: .8rem; }
      .cell-sender { grid-area: sender; }
      .cell-alias { grid-area: alias; font-size: .8rem; }
      .cell-attachment { grid-area: attachment; justify-self: end; }
      .alias-table thead { display: none; }
      .alias-table tr { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 4px 10px; padding: 10px 14px; border-bottom: 1px solid var(--border); }
      .alias-table td { padding: 0; border: 0; }
      .alias-table td:last-child { grid-column: 1 / -1; }
      .row-actions { flex-wrap: wrap; justify-content: flex-start; }
    }
    @media (max-width: 860px) {
      html, body { height: auto; }
      .app { display: block; height: auto; }
      .sidebar { flex-direction: row; flex-wrap: wrap; align-items: center; gap: 10px; padding: 10px 12px; border-right: 0; border-bottom: 1px solid var(--border); }
      .brand span { display: none; }
      .brand { flex: 1; }
      .nav { display: flex; flex-basis: 100%; order: 3; gap: 4px; overflow-x: auto; }
      .nav a { padding: 7px 9px; }
      .logout { margin: 0; padding: 0; }
      .main { padding: 14px 12px 20px; }
      .filters .filter { flex: 1 1 160px; min-width: 0; }
      .filters select { flex: 1; width: 100%; min-width: 0; max-width: none; }
      .reader-close { display: none; }
      .workspace { display: block; }
      .workspace .pane { min-height: 60dvh; }
      .workspace .reader-pane { display: none; }
      .has-reader .workspace .inbox-pane { display: none; }
      .has-reader .workspace .reader-pane { display: flex; }
      .back-link { display: inline-block; }
      .reader-header { grid-template-columns: minmax(0, 1fr); }
      .reader-actions { justify-content: flex-start; }
      .email-frame { min-height: 70dvh; }
      .overview .pane { min-height: 50dvh; }
    }
  </style>
</head>
<body{{if .Reader.HasSelection}} class="has-reader"{{end}}>
<div class="app">
  <aside class="sidebar">
    <div class="brand">{{template "icon-mail"}}<div><strong>Mailbox Admin</strong><span>{{.Domain}}</span></div></div>
    <nav class="nav" aria-label="Sections">
      <a href="{{.OverviewHref}}"{{if .IsOverview}} aria-current="page"{{end}}>{{template "icon-overview"}}Overview</a>
      <a href="{{.AliasesHref}}"{{if .IsAliases}} aria-current="page"{{end}}>{{template "icon-alias"}}Aliases</a>
      <a href="{{.MailHref}}"{{if .IsMail}} aria-current="page"{{end}}>{{template "icon-inbox"}}All mail</a>
    </nav>
    <form class="logout" method="post" action="/logout">
      <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
      <button class="button ghost small" type="submit">Sign out</button>
    </form>
  </aside>

  <main class="main">
    <header class="page-header">
      <h1>{{.Domain}} <span class="badge">Domain (owned)</span></h1>
      <p>Operator console for managing aliases and reviewing all inbound mail.</p>
    </header>
    {{if .Notice}}<p class="notice" role="status">{{.Notice}}</p>{{end}}

    <form class="filters" method="get" action="/dashboard" role="search" id="mail-filters">
      <div class="search-field">{{template "icon-search"}}
        <input type="search" name="q" value="{{.Filters.Search}}" maxlength="200" aria-label="Search all mail" placeholder="Search all mail… try from:, to:, subject:, code:">
        <button class="button primary small" type="submit" name="view" value="mail" id="apply-filters">Search</button>
      </div>
      <label class="filter"><span>Alias</span>
        <select name="alias" data-auto-submit>{{range .AliasOptions}}<option value="{{.Value}}"{{if .IsSelected}} selected{{end}}>{{.Label}}</option>{{end}}</select>
      </label>
      <label class="filter"><span>Date</span>
        <select name="received" data-auto-submit>{{range .ReceivedOptions}}<option value="{{.Value}}"{{if .IsSelected}} selected{{end}}>{{.Label}}</option>{{end}}</select>
      </label>
      {{if .Filters.OpenMessageID}}
      <input type="hidden" name="open" value="{{.Filters.OpenAlias}}">
      <input type="hidden" name="id" value="{{.Filters.OpenMessageID}}">
      <input type="hidden" name="body" value="{{.Filters.Body}}">
      {{end}}
      <a class="button primary" href="{{.RefreshHref}}">{{template "icon-refresh"}}Refresh</a>
    </form>

    {{if .IsOverview}}
      {{template "overview" .}}
    {{else if .IsAliases}}
      <div class="workspace single">{{template "alias-pane" .}}</div>
    {{else}}
      <div class="workspace">
        {{template "alias-pane" .}}
        {{template "inbox-pane" .}}
        {{template "reader-pane" .}}
      </div>
    {{end}}
  </main>
</div>

<div class="create-popover" id="create-alias" popover>
  <header><h2>Create aliases</h2><button class="button ghost small" type="button" popovertarget="create-alias" popovertargetaction="hide">Close</button></header>
  <form method="post" action="/dashboard/aliases">
    <h3>Random alias</h3>
    <p>Creates <span class="mono">label-&lt;random&gt;@{{.Domain}}</span>.</p>
    <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
    <input type="hidden" name="view" value="{{.View}}">
    <div class="field-row"><label>Label<input name="label" maxlength="32" pattern="[a-zA-Z0-9-]+" placeholder="github"></label></div>
    <button class="button primary small" type="submit">Create random</button>
  </form>
  <form method="post" action="/dashboard/aliases/batch">
    <h3>Numbered batch</h3>
    <p>Creates <span class="mono">prefix1@{{.Domain}}</span>, <span class="mono">prefix2@…</span></p>
    <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
    <input type="hidden" name="view" value="{{.View}}">
    <div class="field-row">
      <label>Prefix<input name="prefix" maxlength="32" pattern="[a-zA-Z0-9-]+" placeholder="test" required></label>
      <label>Start<input name="start" type="number" min="0" value="1" required></label>
      <label>Count<input name="count" type="number" min="1" max="500" value="10" required></label>
    </div>
    <button class="button primary small" type="submit">Create batch</button>
  </form>
</div>

<script>
  const DAY_MS = 24 * 60 * 60 * 1000;
  const COPY_FEEDBACK_MS = 1200;
  const POLL_INTERVAL_MS = 1500;
  const MAX_POLL_ATTEMPTS = 80;

  const clockFormatter = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit" });
  const dayFormatter = new Intl.DateTimeFormat(undefined, { month: "short", day: "numeric" });
  const dateFormatter = new Intl.DateTimeFormat(undefined, { year: "numeric", month: "2-digit", day: "2-digit" });
  const fullFormatter = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

  function startOfLocalDay(date) {
    return new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
  }

  function formatRelativeTime(date) {
    const dayDifference = Math.round((startOfLocalDay(new Date()) - startOfLocalDay(date)) / DAY_MS);
    const clock = clockFormatter.format(date);
    if (dayDifference === 0) return "Today " + clock;
    if (dayDifference === 1) return "Yesterday " + clock;
    return dayFormatter.format(date) + ", " + clock;
  }

  const localTimeFormatters = {
    relative: formatRelativeTime,
    date: (date) => dateFormatter.format(date),
    full: (date) => fullFormatter.format(date),
  };

  document.querySelectorAll("time[data-local-time]").forEach((element) => {
    const date = new Date(element.dateTime);
    const format = localTimeFormatters[element.dataset.localTime];
    if (Number.isNaN(date.getTime()) || !format) return;
    element.textContent = format(date);
    element.title = fullFormatter.format(date);
  });

  const aliasSearch = document.querySelector("#alias-search");
  const aliasRows = Array.from(document.querySelectorAll("[data-alias-row]"));
  const aliasSearchEmpty = document.querySelector("#alias-search-empty");
  aliasSearch?.addEventListener("input", () => {
    const query = aliasSearch.value.trim().toLowerCase();
    let visibleCount = 0;
    for (const row of aliasRows) {
      const isMatch = row.dataset.aliasRow.includes(query);
      row.hidden = !isMatch;
      if (isMatch) visibleCount += 1;
    }
    if (aliasSearchEmpty) aliasSearchEmpty.hidden = visibleCount > 0 || aliasRows.length === 0;
  });

  const applyFiltersButton = document.querySelector("#apply-filters");
  document.querySelectorAll("[data-auto-submit]").forEach((select) => {
    select.addEventListener("change", () => select.form.requestSubmit(applyFiltersButton));
  });

  document.querySelectorAll("[data-copy]").forEach((button) => {
    const originalLabel = button.textContent;
    button.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(button.dataset.copy);
        button.textContent = "Copied";
      } catch {
        button.textContent = "Copy unavailable";
      }
      window.setTimeout(() => { button.textContent = originalLabel; }, COPY_FEEDBACK_MS);
    });
  });

  document.querySelector(".message-row.is-selected, .alias-row.is-selected")?.scrollIntoView({ block: "nearest" });

  async function waitForTestEmail(address, code) {
    const query = new URLSearchParams({ address, code });
    for (let attempt = 0; attempt < MAX_POLL_ATTEMPTS; attempt += 1) {
      await new Promise((resolve) => window.setTimeout(resolve, POLL_INTERVAL_MS));
      const response = await fetch("/dashboard/aliases/test/status?" + query.toString(), { cache: "no-store" });
      if (!response.ok) throw new Error("Could not check the test email.");
      const result = await response.json();
      if (result.delivered) return;
    }
    throw new Error("Email has not arrived yet. Try again later.");
  }

  document.querySelectorAll("form.test").forEach((form) => {
    form.addEventListener("submit", async (event) => {
      event.preventDefault();
      const button = form.querySelector("button");
      const status = form.querySelector(".test-status");
      const originalLabel = button.textContent;
      button.disabled = true;
      button.textContent = "Sending…";
      status.className = "test-status";
      status.textContent = "Sending test email…";
      try {
        const response = await fetch(form.action, { method: "POST", body: new URLSearchParams(new FormData(form)) });
        const result = await response.json();
        if (!response.ok) {
          throw new Error(result.status === "limited" ? "Wait one minute before trying again." : "Could not send test email.");
        }
        button.textContent = "Waiting…";
        status.textContent = "Waiting for the test email to arrive…";
        await waitForTestEmail(form.dataset.address, result.code);
        status.className = "test-status success";
        status.textContent = "Test email received. Refresh to see it.";
      } catch (error) {
        status.className = "test-status error";
        status.textContent = error instanceof Error ? error.message : "Test email check failed.";
      } finally {
        button.disabled = false;
        button.textContent = originalLabel;
      }
    });
  });
</script>
</body>
</html>`
