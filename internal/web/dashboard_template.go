package web

const dashboardTemplate = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Verification Mailbox</title>
  <style>
    :root { color-scheme: dark; font-family: Inter, ui-sans-serif, system-ui, sans-serif; background: #0c1018; color: #f4f6fb; }
    * { box-sizing: border-box; }
    body { margin: 0; min-height: 100vh; background: radial-gradient(circle at top left, #263c69 0, transparent 32rem), #0c1018; }
    main { width: min(1100px, calc(100% - 32px)); margin: 0 auto; padding: 48px 0 80px; }
    header { display: flex; align-items: end; justify-content: space-between; gap: 24px; margin-bottom: 32px; }
    h1 { margin: 0; font-size: clamp(2rem, 5vw, 3.75rem); letter-spacing: -.055em; }
    header p { margin: 8px 0 0; color: #9aa7bd; }
    .forms { display: grid; gap: 10px; }
    .account { display: flex; justify-content: flex-end; }
    .logout { margin: 0; }
    .logout button { padding: 7px 11px; color: #aab8ce; background: transparent; border: 1px solid #354158; font-size: .78rem; }
    form.create { display: flex; gap: 10px; padding: 8px; border: 1px solid #2b3547; background: rgba(16, 22, 34, .82); border-radius: 14px; }
    input { min-width: 180px; border: 0; outline: 0; padding: 10px 12px; border-radius: 9px; color: #f4f6fb; background: #171e2b; }
    button, .link { border: 0; border-radius: 9px; padding: 10px 14px; font-weight: 700; color: #08111f; background: #83afff; cursor: pointer; text-decoration: none; }
    .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(310px, 1fr)); gap: 16px; }
    .view-controls { display: flex; justify-content: flex-end; gap: 8px; margin-bottom: 12px; }
    .search-bar { display: grid; grid-template-columns: 1fr auto; align-items: center; gap: 12px; margin: 0 0 14px; }
    .search-bar input { width: 100%; min-width: 0; height: 46px; border: 1px solid #354158; }
    .search-hint, .result-count { color: #8290a7; font-size: .78rem; }
    .view-controls button, .copy-button { padding: 7px 10px; color: #bdc9dd; background: transparent; border: 1px solid #354158; font-size: .78rem; }
    body.list-view .grid { display: flex; flex-direction: column; }
    body.list-view article { border-radius: 12px; padding: 16px 20px; }
    article { border: 1px solid #293449; background: rgba(17, 23, 35, .88); border-radius: 18px; padding: 20px; box-shadow: 0 20px 60px rgba(0,0,0,.18); }
    article, .message { min-width: 0; }
    .alias { overflow-wrap: anywhere; font-weight: 750; color: #dbe7ff; }
    .alias-row { display: flex; align-items: center; gap: 10px; }
    .meta { margin: 8px 0 20px; font-size: .84rem; color: #8290a7; }
    .message { padding: 16px; border-radius: 12px; background: #0d1420; }
    .message { overflow: hidden; }
    .message + .message { margin-top: 10px; }
    .email-body { margin: 14px 0 0; white-space: pre-wrap; overflow-wrap: anywhere; color: #d5deed; font: .84rem/1.55 ui-monospace, SFMono-Regular, monospace; }
    .code { margin: 8px 0; font: 800 2rem ui-monospace, SFMono-Regular, monospace; letter-spacing: .08em; color: #9dc0ff; }
    .subject { margin: 0; font-weight: 700; }
    .sender { margin: 4px 0 0; color: #91a0b7; font-size: .88rem; overflow-wrap: anywhere; word-break: break-word; }
    .email-preview { display: -webkit-box; margin: 10px 0; overflow: hidden; color: #aebbd0; overflow-wrap: anywhere; white-space: pre-wrap; word-break: break-word; font-size: .82rem; line-height: 1.45; -webkit-box-orient: vertical; -webkit-line-clamp: 3; }
    .message a { display: inline-block; max-width: 100%; overflow-wrap: anywhere; word-break: break-all; }
    dialog.email-dialog { width: min(900px, calc(100% - 28px)); max-width: none; max-height: min(88dvh, 900px); padding: 0; overflow: hidden; border: 1px solid #354158; border-radius: 18px; color: #f4f6fb; background: #111723; box-shadow: 0 30px 100px rgba(0,0,0,.6); }
    dialog.email-dialog::backdrop { background: rgba(3, 6, 12, .78); backdrop-filter: blur(5px); }
    .dialog-header { display: flex; align-items: start; justify-content: space-between; gap: 16px; padding: 20px 24px; border-bottom: 1px solid #293449; }
    .dialog-header h2 { margin: 0; font-size: 1.1rem; overflow-wrap: anywhere; }
    .dialog-meta { margin: 6px 0 0; color: #91a0b7; font-size: .82rem; overflow-wrap: anywhere; }
    .dialog-actions { display: flex; gap: 8px; }
    .dialog-body { max-height: calc(min(88dvh, 900px) - 100px); padding: 22px 24px; overflow: auto; }
    .email-renderer { display: block; width: 100%; height: min(62dvh, 620px); border: 0; border-radius: 8px; background: white; }
    .email-renderer[hidden] { display: none; }
    .email-text-view { display: none; }
    .dialog-body pre { max-height: none; margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; word-break: break-word; color: #d5deed; font: .85rem/1.6 ui-monospace, SFMono-Regular, monospace; }
    .dialog-close { color: #bdc9dd; background: transparent; border: 1px solid #354158; }
    .empty { color: #75839a; }
    .actions { display: flex; justify-content: space-between; align-items: center; margin-top: 16px; }
    .card-buttons { display: flex; gap: 8px; }
    .test button { color: #bdd3ff; background: transparent; border: 1px solid #39547f; }
    .test button:disabled { color: #9aa7bd; cursor: wait; opacity: .8; }
    .test-status { min-height: 1em; margin: 5px 0 0; color: #91a0b7; font-size: .78rem; }
    .test-status.success { color: #9be2be; }
    .test-status.error { color: #ffb9bd; }
    .delete button { color: #ffb9bd; background: transparent; border: 1px solid #5c3036; }
    .blank { grid-column: 1 / -1; padding: 64px 24px; text-align: center; border: 1px dashed #33405a; border-radius: 18px; color: #8997ad; }
    @media (max-width: 720px) { header { align-items: stretch; flex-direction: column; } form.create { width: 100%; } input { min-width: 0; flex: 1; } }
  </style>
</head>
<body>
<main>
  <header>
    <div><h1>Verification Mailbox</h1><p>Recent messages for your email aliases.</p></div>
    <div class="forms">
      <div class="account">
        <form class="logout" method="post" action="/logout">
          <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
          <button type="submit">Sign out</button>
        </form>
      </div>
      <form class="create" method="post" action="/dashboard/aliases">
        <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
        <input name="label" maxlength="32" pattern="[a-zA-Z0-9-]+" placeholder="github" aria-label="Alias label">
        <button type="submit">Create random</button>
      </form>
      <form class="create" method="post" action="/dashboard/aliases/batch">
        <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
        <input name="prefix" maxlength="32" pattern="[a-zA-Z0-9-]+" placeholder="test" aria-label="Alias prefix" required>
        <input name="start" type="number" min="0" value="1" aria-label="Starting number" required>
        <input name="count" type="number" min="1" max="500" value="10" aria-label="Alias count" required>
        <button type="submit">Create batch</button>
      </form>
    </div>
  </header>
  <div class="view-controls" aria-label="Mailbox layout">
    <button type="button" id="refresh-dashboard">Refresh</button>
    <button type="button" data-view="list">List</button>
    <button type="button" data-view="grid">Cards</button>
  </div>
  <div class="search-bar">
    <input id="mail-search" type="search" placeholder="Search email, sender, subject, code…" aria-label="Search emails">
    <span id="result-count" class="result-count" aria-live="polite"></span>
    <span class="search-hint">Try <code>from:github</code>, <code>subject:verify</code>, or <code>code:123456</code></span>
  </div>
  <section class="grid">
  {{range .Aliases}}
    <article class="mailbox-item">
      <div class="alias-row"><div class="alias">{{.Alias.Address}}</div><button class="copy-button" type="button" data-copy="{{.Alias.Address}}">Copy address</button></div>
      <div class="meta">Expires {{.Alias.ExpiresAt.Format "2006-01-02 15:04:05 MST"}}</div>
      {{range .Messages}}
      <div class="message">
        <p class="subject">{{.Subject}}</p>
        <p class="sender">{{.Sender}} · {{.ReceivedAt.Format "2006-01-02 15:04:05 MST"}}</p>
        {{if .VerificationCode}}<div class="code">{{.VerificationCode}}</div>{{end}}
        {{if .VerificationURL}}<a class="link" href="{{.VerificationURL}}" target="_blank" rel="noreferrer">Open verification link</a>{{end}}
        {{$emailContent := printf "From: %s\nTo: %s\nSubject: %s\nDate: %s\nMessage-ID: %s\n\n%s" .Sender .AliasAddress .Subject (.ReceivedAt.Format "2006-01-02 15:04:05 MST") .ID .PlainBody}}
        <p class="email-preview">{{.PlainBody}}</p>
        <button class="copy-button" type="button" data-copy="{{$emailContent}}">Copy email</button>
        <button class="copy-button" type="button" data-open-email data-subject="{{.Subject}}" data-sender="{{.Sender}}" data-date="{{.ReceivedAt.Format "2006-01-02 15:04:05 MST"}}" data-email="{{$emailContent}}" data-html="{{.HTMLBody}}">View details</button>
      </div>
      {{else}}<div class="message empty">Waiting for a message…</div>{{end}}
      <div class="actions">
        <span class="meta">{{.Alias.Label}}</span>
        <div class="card-buttons">
          <form class="test" method="post" action="/dashboard/aliases/test" data-address="{{.Alias.Address}}">
            <input type="hidden" name="csrf_token" value="{{$.CSRFToken}}">
            <input type="hidden" name="address" value="{{.Alias.Address}}">
            <button type="submit">Send test</button>
            <p class="test-status" aria-live="polite"></p>
          </form>
          <form class="delete" method="post" action="/dashboard/aliases/delete">
            <input type="hidden" name="csrf_token" value="{{$.CSRFToken}}">
            <input type="hidden" name="address" value="{{.Alias.Address}}">
            <button type="submit">Delete</button>
          </form>
        </div>
      </div>
    </article>
  {{else}}<div class="blank">Create an alias to start receiving verification emails.</div>{{end}}
  </section>
</main>
<dialog class="email-dialog" aria-labelledby="email-dialog-subject">
  <div class="dialog-header">
    <div><h2 id="email-dialog-subject"></h2><p class="dialog-meta" id="email-dialog-meta"></p></div>
    <div class="dialog-actions"><button class="copy-button" id="email-view-toggle" type="button">View text</button><button class="copy-button" id="copy-dialog-email" type="button">Copy email</button><button class="dialog-close" id="close-email-dialog" type="button" aria-label="Close">Close</button></div>
  </div>
  <div class="dialog-body"><iframe class="email-renderer" id="email-dialog-html" title="Formatted email" sandbox="" referrerpolicy="no-referrer" hidden></iframe><pre class="email-text-view" id="email-dialog-body"></pre></div>
</dialog>
<script>
  const POLL_INTERVAL_MS = 1500;
  const MAX_POLL_ATTEMPTS = 80;

  const searchInput = document.querySelector("#mail-search");
  const resultCount = document.querySelector("#result-count");
  const mailboxItems = Array.from(document.querySelectorAll(".mailbox-item"));
  const emptySearch = document.createElement("div");
  emptySearch.className = "blank";
  emptySearch.textContent = "No matching emails.";
  emptySearch.hidden = true;
  document.querySelector(".grid").append(emptySearch);

  searchInput.addEventListener("input", () => {
    const tokens = searchInput.value.match(/(?:\w+:)?"[^"]+"|\S+/g) ?? [];
    let visibleCount = 0;
    for (const item of mailboxItems) {
      const fields = {
        from: Array.from(item.querySelectorAll(".sender"), (element) => element.textContent.toLowerCase()).join(" "),
        to: item.querySelector(".alias").textContent.toLowerCase(),
        subject: Array.from(item.querySelectorAll(".subject"), (element) => element.textContent.toLowerCase()).join(" "),
        code: Array.from(item.querySelectorAll(".code"), (element) => element.textContent.toLowerCase()).join(" "),
        text: item.textContent.toLowerCase(),
      };
      const matches = tokens.every((token) => {
        const separator = token.indexOf(":");
        const field = separator < 0 ? "text" : token.slice(0, separator).toLowerCase();
        const query = (separator < 0 ? token : token.slice(separator + 1)).replace(/^"|"$/g, "").toLowerCase();
        return (fields[field] ?? fields.text).includes(query);
      });
      item.hidden = !matches;
      if (matches) visibleCount += 1;
    }
    resultCount.textContent = visibleCount + " / " + mailboxItems.length + " aliases";
    emptySearch.hidden = visibleCount > 0;
  });
  searchInput.dispatchEvent(new Event("input"));

  const savedView = window.localStorage.getItem("mailbox-view");
  if (savedView === "list") {
    document.body.classList.add("list-view");
  }
  document.querySelectorAll("[data-view]").forEach((button) => {
    button.addEventListener("click", () => {
      const isListView = button.dataset.view === "list";
      document.body.classList.toggle("list-view", isListView);
      window.localStorage.setItem("mailbox-view", isListView ? "list" : "grid");
    });
  });

  document.querySelectorAll("[data-copy]").forEach((button) => {
    button.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(button.dataset.copy);
        const previousLabel = button.textContent;
        button.textContent = "Copied";
        window.setTimeout(() => { button.textContent = previousLabel; }, 1200);
      } catch {
        button.textContent = "Copy unavailable";
      }
    });
  });

  const emailDialog = document.querySelector(".email-dialog");
  const emailDialogSubject = document.querySelector("#email-dialog-subject");
  const emailDialogMeta = document.querySelector("#email-dialog-meta");
  const emailDialogBody = document.querySelector("#email-dialog-body");
  const copyDialogEmail = document.querySelector("#copy-dialog-email");
  const emailViewToggle = document.querySelector("#email-view-toggle");
  const emailDialogHtml = document.querySelector("#email-dialog-html");
  let selectedEmail = "";
  let selectedHtml = "";
  document.querySelectorAll("[data-open-email]").forEach((button) => {
    button.addEventListener("click", () => {
      selectedEmail = button.dataset.email;
      selectedHtml = button.dataset.html;
      emailDialogSubject.textContent = button.dataset.subject;
      emailDialogMeta.textContent = button.dataset.sender + " · " + button.dataset.date;
      emailDialogBody.textContent = selectedEmail;
      emailDialogHtml.hidden = !selectedHtml;
      emailDialogHtml.srcdoc = selectedHtml ? '<meta http-equiv="Content-Security-Policy" content="default-src \'none\'; img-src data: https:; style-src \'unsafe-inline\' https:; font-src data: https:; base-uri \'none\'; form-action \'none\'; connect-src \'none\';"><meta name="viewport" content="width=device-width, initial-scale=1">' + selectedHtml : "";
      emailDialogBody.classList.toggle("email-text-view", Boolean(selectedHtml));
      emailDialogBody.style.display = selectedHtml ? "none" : "block";
      emailViewToggle.hidden = !selectedHtml;
      emailViewToggle.textContent = "View text";
      emailDialog.showModal();
    });
  });
  emailViewToggle.addEventListener("click", () => {
    const isShowingText = emailDialogBody.style.display !== "none";
    emailDialogBody.style.display = isShowingText ? "none" : "block";
    emailDialogHtml.hidden = isShowingText;
    emailViewToggle.textContent = isShowingText ? "View text" : "View formatted";
  });
  document.querySelector("#close-email-dialog").addEventListener("click", () => emailDialog.close());
  emailDialog.addEventListener("close", () => { emailDialogHtml.srcdoc = ""; });
  document.querySelector("#refresh-dashboard").addEventListener("click", () => window.location.reload());
  copyDialogEmail.addEventListener("click", async () => {
    await navigator.clipboard.writeText(selectedEmail);
    copyDialogEmail.textContent = "Copied";
    window.setTimeout(() => { copyDialogEmail.textContent = "Copy email"; }, 1200);
  });

  document.querySelectorAll("form.test").forEach((form) => {
    form.addEventListener("submit", async (event) => {
      event.preventDefault();
      const button = form.querySelector("button");
      const status = form.querySelector(".test-status");
      const originalLabel = button.textContent;
      let didReceiveEmail = false;
      button.disabled = true;
      button.textContent = "Sending…";
      status.textContent = "Sending test email…";
      status.className = "test-status";

      try {
        const response = await fetch(form.action, { method: "POST", body: new URLSearchParams(new FormData(form)) });
        const result = await response.json();
        if (!response.ok) {
          throw new Error(result.status === "limited" ? "Wait one minute before trying again." : "Could not send test email.");
        }

        button.textContent = "Waiting…";
        status.textContent = "Waiting for the test email to arrive…";
        const query = new URLSearchParams({ address: form.dataset.address, code: result.code });
        for (let attempt = 0; attempt < MAX_POLL_ATTEMPTS; attempt += 1) {
          await new Promise((resolve) => window.setTimeout(resolve, POLL_INTERVAL_MS));
          const statusResponse = await fetch("/dashboard/aliases/test/status?" + query.toString(), { cache: "no-store" });
          const statusResult = await statusResponse.json();
          if (statusResult.delivered) {
            status.textContent = "Test email received.";
            status.className = "test-status success";
            button.textContent = "Received";
            didReceiveEmail = true;
            return;
          }
        }
        throw new Error("Email has not arrived yet. Try again later.");
      } catch (error) {
        status.textContent = error instanceof Error ? error.message : "Test email check failed.";
        status.className = "test-status error";
      } finally {
        button.disabled = didReceiveEmail;
        if (!didReceiveEmail) {
          button.textContent = originalLabel;
        }
      }
    });
  });
</script>
</body>
</html>`
