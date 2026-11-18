package web

const loginTemplate = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Sign in · Verification Mailbox</title>
  <style>
    :root { color-scheme: dark; font-family: Inter, ui-sans-serif, system-ui, sans-serif; background: #090d15; color: #f5f7fb; }
    * { box-sizing: border-box; }
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; overflow: hidden; background: #090d15; }
    body::before, body::after { content: ""; position: fixed; width: 34rem; height: 34rem; border-radius: 50%; filter: blur(90px); opacity: .32; pointer-events: none; }
    body::before { top: -16rem; left: -12rem; background: #376dcc; }
    body::after { right: -14rem; bottom: -18rem; background: #7552d4; }
    main { position: relative; z-index: 1; width: min(430px, calc(100% - 32px)); }
    .brand { display: flex; align-items: center; gap: 12px; margin-bottom: 22px; color: #cdd9ef; }
    .brand-mark { display: grid; place-items: center; width: 40px; height: 40px; border: 1px solid #3a4a67; border-radius: 12px; background: linear-gradient(145deg, #263751, #141d2c); box-shadow: inset 0 1px rgba(255,255,255,.08); font-size: 20px; }
    .brand strong { display: block; color: #f5f7fb; font-size: .95rem; }
    .brand span { color: #7f8da5; font-size: .78rem; }
    .card { padding: 34px; border: 1px solid rgba(100, 124, 161, .32); border-radius: 24px; background: rgba(15, 21, 33, .88); box-shadow: 0 28px 80px rgba(0,0,0,.42); backdrop-filter: blur(18px); }
    h1 { margin: 0; font-size: 2rem; letter-spacing: -.04em; }
    .intro { margin: 10px 0 28px; color: #8e9bb0; line-height: 1.55; }
    label { display: block; margin: 0 0 8px; color: #bbc7da; font-size: .83rem; font-weight: 700; }
    .field + .field { margin-top: 18px; }
    input { width: 100%; height: 48px; border: 1px solid #303d53; border-radius: 12px; outline: 0; padding: 0 14px; color: #f5f7fb; background: #0b111c; font: inherit; transition: border-color .18s, box-shadow .18s; }
    input:focus { border-color: #79a7ff; box-shadow: 0 0 0 3px rgba(89, 144, 247, .16); }
    .error { margin: 0 0 18px; padding: 11px 13px; border: 1px solid #67363c; border-radius: 11px; color: #ffc5c9; background: rgba(96, 34, 43, .3); font-size: .84rem; }
    button { width: 100%; height: 49px; margin-top: 24px; border: 0; border-radius: 12px; color: #07101e; background: linear-gradient(135deg, #a9c7ff, #78a7ff); font: 800 .95rem Inter, ui-sans-serif, system-ui, sans-serif; cursor: pointer; box-shadow: 0 12px 28px rgba(68, 123, 225, .24); transition: transform .18s, filter .18s; }
    button:hover { filter: brightness(1.06); transform: translateY(-1px); }
    .footnote { margin: 20px 0 0; text-align: center; color: #66758d; font-size: .76rem; }
    @media (max-width: 520px) { .card { padding: 26px 22px; border-radius: 20px; } h1 { font-size: 1.75rem; } }
  </style>
</head>
<body>
  <main>
    <div class="brand"><div class="brand-mark">✉</div><div><strong>Verification Mailbox</strong><span>kimandev.site</span></div></div>
    <section class="card">
      <h1>Welcome back</h1>
      <p class="intro">Sign in to manage aliases and verification messages.</p>
      {{if .HasError}}<div class="error" role="alert">Username or password is incorrect.</div>{{end}}
      <form method="post" action="/login">
        <div class="field"><label for="username">Username</label><input id="username" name="username" autocomplete="username" required autofocus></div>
        <div class="field"><label for="password">Password</label><input id="password" name="password" type="password" autocomplete="current-password" required></div>
        <button type="submit">Sign in</button>
      </form>
      <p class="footnote">Secure access · Session expires after 12 hours</p>
    </section>
  </main>
</body>
</html>`
