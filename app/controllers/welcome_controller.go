package controllers

import (
	"fmt"
	"html"
	"runtime"
	"time"

	"github.com/lokago/lokago/pkg/config"
	forgehttp "github.com/lokago/lokago/pkg/http"
)

type WelcomeController struct {
	AppName string
	Env     string
	DBState string
}

func NewWelcomeController(cfg *config.Config) *WelcomeController {
	c := &WelcomeController{AppName: "LokaGo", Env: "local", DBState: "Optional"}
	if cfg != nil {
		if v := config.Get[string](cfg, "app.name"); v != "" {
			c.AppName = v
		}
		if v := config.Get[string](cfg, "app.env"); v != "" {
			c.Env = v
		}
		enabled := config.Get[bool](cfg, "db.enabled")
		driver := config.Get[string](cfg, "db.driver")
		if enabled && driver != "" {
			c.DBState = "Enabled (" + driver + ")"
		}
	}
	return c
}

func (c *WelcomeController) Index(ctx *forgehttp.Context) error {
	ctx.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	ctx.Writer.WriteHeader(200)
	_, err := ctx.Writer.Write([]byte(c.render()))
	return err
}

func (c *WelcomeController) render() string {
	name := html.EscapeString(c.AppName)
	env := html.EscapeString(c.Env)
	dbState := html.EscapeString(c.DBState)
	now := time.Now().Format("Mon, 02 Jan 2006 15:04:05 MST")
	goVer := runtime.Version()

	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Welcome to %[1]s</title>
  <style>
    :root{--bg:#fff;--surface:#fff;--surface-alt:#fcfcfd;--text:#212529;--muted:#6c757d;--border:#e9ecef;--primary:#00ADD8;--primary-soft:#eaeaea;--green:#198754;--green-soft:#eaf7f1;--shadow:0 .125rem .25rem rgba(0,0,0,.06);--radius:8px;--mono:SFMono-Regular,Menlo,Monaco,Consolas,"Liberation Mono","Courier New",monospace;--sans:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,sans-serif;}
    *{box-sizing:border-box} body{margin:0;font-family:var(--sans);background:var(--bg);color:var(--text);line-height:1.6}
    .container{max-width:1100px;margin:0 auto;padding:0 24px}
    header{background:var(--surface);border-bottom:1px solid var(--border);padding:18px 0}
    .header-inner{display:flex;align-items:center;justify-content:space-between;gap:16px;flex-wrap:wrap}
    .brand{display:flex;align-items:center;gap:14px;text-decoration:none;color:inherit}
    .brand-mark{width:44px;height:44px;background:var(--primary);color:#fff;border-radius:10px;display:flex;align-items:center;justify-content:center;font-weight:800;font-size:24px}
    .env-badge{display:inline-flex;align-items:center;gap:8px;padding:7px 14px;border:1px solid var(--border);border-radius:999px;background:var(--surface-alt);font-size:13px;color:var(--muted)}
    .env-dot{width:8px;height:8px;border-radius:50%%;background:var(--green);box-shadow:0 0 0 3px var(--green-soft)}
    .hero{padding:48px 0 28px}.hero h1{margin:0 0 12px;font-size:42px;letter-spacing:-.5px}.hero h1 span{color:var(--primary)} .hero p{margin:0;color:var(--muted);font-size:20px;max-width:760px}
    .actions{margin-top:24px;display:flex;gap:12px;flex-wrap:wrap}
    .btn{display:inline-flex;padding:11px 20px;border-radius:6px;font-size:15px;font-weight:600;text-decoration:none;border:1px solid transparent}
    .btn-primary{background:var(--primary);color:#fff}.btn-outline{border-color:var(--border);color:var(--text);background:transparent}
    .notice{margin:0 0 24px;padding:16px 20px;background:var(--primary-soft);border:1px solid #29B6F6;border-left:4px solid var(--primary);border-radius:0 var(--radius) var(--radius) 0}
    .grid{display:grid;grid-template-columns:repeat(3,1fr);gap:20px;margin-bottom:28px}
    @media (max-width:900px){.grid{grid-template-columns:1fr}.hero h1{font-size:34px}}
    .card{background:var(--surface);border:1px solid var(--border);border-radius:var(--radius);box-shadow:var(--shadow);padding:24px}
    .card h3{margin:0 0 8px;font-size:18px}.card p,.card li{margin:0;color:var(--muted);font-size:14px}.card ul{margin:12px 0 0;padding-left:18px}
    .details{background:var(--surface);border:1px solid var(--border);border-radius:var(--radius);box-shadow:var(--shadow);overflow:hidden;margin-bottom:28px}
    .details-header{padding:16px 22px;border-bottom:1px solid var(--border);background:var(--surface-alt);display:flex;justify-content:space-between;align-items:center}
    table{width:100%%;border-collapse:collapse} th,td{padding:13px 22px;text-align:left;font-size:14px;border-bottom:1px solid var(--border)} th{width:240px;color:var(--muted);font-weight:500}
    code{font-family:var(--mono);font-size:.875em;color:#d63384;background:rgba(127,127,127,.08);padding:.15rem .35rem;border-radius:4px}
    footer{padding:28px 0 40px;color:var(--muted);font-size:13px;border-top:1px solid var(--border)}
  </style>
</head>
<body>
  <header><div class="container header-inner">
    <a class="brand" href="/"><img src="/public/LokaGo.png" alt="LokaGo logo" style="width:200px; height: auto; background-color: #fff;"></a>
    <div class="env-badge"><span class="env-dot"></span><strong>%[2]s</strong></div>
  </div></header>
  <main class="container">
    <section class="hero">
      <h1>Welcome to <span>%[1]s</span></h1>
      <p>Your Go modular monolith foundation is up and running. Build domain modules with clear boundaries and production-ready defaults.</p>
      <div class="actions">
        <a class="btn btn-primary" href="/health">View Health</a>
        <a class="btn btn-outline" href="/api/example">Example API</a>
      </div>
    </section>
    <div class="notice"><strong>You're all set.</strong> This starter page confirms the HTTP server, routing, middleware, and configuration are working.</div>
    <section class="grid">
      <article class="card"><h3>Modular by design</h3><p>Each domain lives in its own module with explicit boundaries.</p><ul><li><code>modules/</code> for domain modules</li><li><code>pkg/</code> for framework packages</li><li><code>app/</code> for app wiring</li></ul></article>
      <article class="card"><h3>Lean &amp; idiomatic Go</h3><p>Standard-library mindset with minimal abstractions.</p><ul><li>Explicit dependency wiring</li><li>Context-aware services</li><li>Testable packages</li></ul></article>
      <article class="card"><h3>Production-ready core</h3><p>Sensible defaults without microservice overhead.</p><ul><li>Health &amp; readiness endpoints</li><li>Config, logging, middleware</li><li>SQLite now, Postgres-ready</li></ul></article>
    </section>
    <section class="details">
      <div class="details-header"><h2>Runtime information</h2><span style="font-size:12px;font-weight:600;padding:4px 10px;border-radius:999px;background:var(--green-soft);color:var(--green)">Running</span></div>
      <table>
        <tr><th>Application</th><td>%[1]s</td></tr>
        <tr><th>Environment</th><td>%[2]s</td></tr>
        <tr><th>Database</th><td>%[3]s</td></tr>
        <tr><th>Go version</th><td>%[4]s</td></tr>
        <tr><th>Server time (UTC)</th><td>%[5]s</td></tr>
        <tr><th>Health endpoint</th><td><code>GET /health</code></td></tr>
        <tr><th>Example endpoint</th><td><code>GET /api/example</code></td></tr>
      </table>
    </section>
  </main>
  <footer><div class="container">%[1]s &middot; A Go modular monolith framework</div></footer>
</body>
</html>`, name, env, dbState, goVer, now)
}
