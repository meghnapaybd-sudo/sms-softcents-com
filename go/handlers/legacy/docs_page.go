package legacy

import (
	"html"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// DocsIndex serves /docs, /documentation and /developer-options in the
// old PHP documentation page design (users/documentation/index):
// blue hero, sticky table-of-contents sidebar, doc cards with method
// badges, credentials, send/balance samples, JSON payloads, inbound
// SMS, error codes, SDKs/integrations, replicas and support.
func DocsIndex(r *web.Request) *web.Response {
	clientID := "sc_live_demo_client_id"
	accountLabel := "Public Demo Keys"
	// Public route: auth state may be absent from ctx (direct handler
	// calls in tests), and auth.Check panics then — recover to guest.
	func() {
		defer func() { _ = recover() }()
		if auth.Check(r) {
			if user := models.CurrentUser(r); user != nil && user.ClientID != nil && *user.ClientID != "" {
				clientID = *user.ClientID
				accountLabel = "Live Production Account"
			}
		}
	}()
	secret := "••••••••••••••••••••••••••••••••"
	base := "https://sms.softcents.com"
	esc := html.EscapeString

	var b strings.Builder
	b.WriteString(docsStyle)
	b.WriteString(`<header class="topbar"><span class="logo">SMS</span><a class="brand" href="/">TEXTSMS</a>` +
		`<nav><a href="/">Home</a><a href="/pricing">Pricing</a><a href="/docs">API Documentation</a>` +
		`<a href="/login">Login</a><a href="/register">Register</a></nav></header>`)
	// Hero
	b.WriteString(`<section class="docs-hero"><div class="wrap">` +
		`<span class="docs-hero-badge">SoftCents Developer Hub • REST API v1.0</span>` +
		`<h1>REST API Reference &amp; Developer Documentation</h1>` +
		`<p class="lead">Ultra-fast SMS gateway API designed for developers. Send single and bulk SMS, inspect real-time delivery reports, retrieve balance, configure webhooks, and integrate drop-in CRM modules.</p>` +
		`<div class="docs-base-url-bar"><span>Base URL:</span><strong>` + base + `/api/v1</strong><span>99.98% Gateway Uptime</span></div>` +
		`<div class="hero-btns"><a class="btn-light" href="/api-docs">Open Interactive Swagger UI</a>` +
		`<a class="btn-outline" href="#send-sms">Try Live Playground</a>` +
		`<a class="btn-outline" href="/register">Free Developer Account</a></div>` +
		`</div></section>`)
	b.WriteString(`<div class="wrap docs-layout"><aside class="docs-sidebar"><div class="docs-sidebar-card">` +
		`<span class="doc-nav-title">GETTING STARTED</span>` +
		`<a class="doc-nav-link" href="#credentials">API Credentials</a>` +
		`<a class="doc-nav-link" href="#credentials">Auth &amp; Headers</a>` +
		`<span class="doc-nav-title">CORE REST API</span>` +
		`<a class="doc-nav-link" href="#send-sms"><span class="badge-method post">POST</span>Send SMS</a>` +
		`<a class="doc-nav-link" href="#check-balance"><span class="badge-method get">GET</span>Check Balance</a>` +
		`<a class="doc-nav-link" href="#json-payloads">JSON Payloads</a>` +
		`<span class="doc-nav-title">EVENTS &amp; WEBHOOKS</span>` +
		`<a class="doc-nav-link" href="#inbound">Inbound SMS &amp; DLR</a>` +
		`<span class="doc-nav-title">TESTING CONSOLE</span>` +
		`<a class="doc-nav-link" href="#send-sms">Live Playground</a>` +
		`<a class="doc-nav-link" href="#error-codes">Response Codes</a>` +
		`<span class="doc-nav-title">LIBRARIES &amp; APPS</span>` +
		`<a class="doc-nav-link" href="#sdks">Language SDKs (8)</a>` +
		`<a class="doc-nav-link" href="#sdks">E-Commerce &amp; Billing (4)</a>` +
		`<a class="doc-nav-link" href="#sdks">CRM &amp; ERP (6)</a>` +
		`<a class="doc-nav-link" href="#sdks">Automation &amp; Finance (6)</a>` +
		`<a class="doc-nav-link" href="#sdks">Browser Extensions (4)</a>` +
		`<span class="doc-nav-title">DEDICATED REPLICAS</span>` +
		`<a class="doc-nav-link" href="/bulksms-api-bangladesh.php">BulkSMSBD Docs</a>` +
		`<a class="doc-nav-link" href="/smspanel-api-bangladesh.php">SMSPanel Docs</a>` +
		`<a class="doc-nav-link" href="/api-docs">Swagger UI</a>` +
		`<span class="doc-nav-title">HELP</span>` +
		`<a class="doc-nav-link" href="#support">Support</a>` +
		`</div></aside><main class="docs-main">`)

	// Credentials
	b.WriteString(`<section class="doc-card" id="credentials"><h2>API Authentication &amp; Keys</h2>` +
		`<p>Authenticate all REST API calls using your unique <code>clientId</code> and <code>clientSecret</code>. ` +
		`<span class="pill">` + accountLabel + `</span></p>` +
		`<label>Your Client ID (<code>clientId</code>)</label>` +
		`<div class="cred-row"><input readonly value="` + esc(clientID) + `"><button type="button" onclick="navigator.clipboard.writeText('` + esc(clientID) + `')">Copy</button></div>` +
		`<label>Your Client Secret (<code>clientSecret</code>)</label>` +
		`<div class="cred-row"><input readonly value="` + secret + `"><a class="btn-primary" href="/api-keys">Api Key &amp; Secret</a></div>` +
		`<p class="muted">Your secret is shown on the <a href="/api-keys">Api Key &amp; Secret</a> page when you Re-Generate it. Keep it secret; sends are charged to your balance.</p></section>`)

	// Send SMS
	b.WriteString(`<section class="doc-card" id="send-sms"><h2><span class="badge-method post">POST</span> Send Single or Bulk SMS</h2>` +
		`<p>Dispatch instant single SMS or bulk messages to comma-separated recipients.</p>` +
		`<div class="endpoint-bar"><span class="badge-method post">POST</span><span class="endpoint-url">` + base + `/api/v1/send-sms</span></div>` +
		`<h3>Request Parameters</h3><div class="table-wrap"><table><tr><th>Parameter</th><th>Alias</th><th>Type</th><th>Required</th><th>Description &amp; Example</th></tr>` +
		`<tr><td data-label="Parameter"><code>clientId</code></td><td data-label="Alias">account_id</td><td data-label="Type">String</td><td data-label="Required">Required</td><td data-label="Description">Your Softcents client ID. ` + esc(clientID) + `</td></tr>` +
		`<tr><td data-label="Parameter"><code>clientSecret</code></td><td data-label="Alias">api_key</td><td data-label="Type">String</td><td data-label="Required">Required</td><td data-label="Description">Your secret API key.</td></tr>` +
		`<tr><td data-label="Parameter"><code>senderId</code></td><td data-label="Alias">masking</td><td data-label="Type">String</td><td data-label="Required">Required</td><td data-label="Description">Approved Sender ID or Virtual Number. SOFTCENTS</td></tr>` +
		`<tr><td data-label="Parameter"><code>numbers</code></td><td data-label="Alias">mobile</td><td data-label="Type">String</td><td data-label="Required">Required</td><td data-label="Description">Recipient mobile number(s), comma-separated: 8801700000000,8801800000000</td></tr>` +
		`<tr><td data-label="Parameter"><code>contents</code></td><td data-label="Alias">message</td><td data-label="Type">String</td><td data-label="Required">Required</td><td data-label="Description">Message body (English or Unicode/Bangla).</td></tr>` +
		`</table></div>` +
		`<h3>Direct GET URL (Browser 1-Click Test &amp; Automation)</h3>` +
		`<pre>` + base + `/api/v1/send-sms?clientId=` + esc(clientID) + `&amp;clientSecret=YOUR_CLIENT_SECRET&amp;senderId=SENDER_ID&amp;numbers=8801700000000&amp;contents=Hello+World</pre>` +
		`<h3>Code Integration Snippets</h3>` +
		`<p class="muted">cURL</p><pre>curl -X POST "` + base + `/api/v1/send-sms" -H "Content-Type: application/json" -H "Accept: application/json" -d '{
  "clientId": "` + esc(clientID) + `",
  "clientSecret": "YOUR_CLIENT_SECRET",
  "senderId": "SOFTCENTS",
  "numbers": "8801700000000",
  "contents": "Hello from Softcents SMS API!"
}'</pre>` +
		`<p class="muted">PHP</p><pre>&lt;?php
$payload = [
    'clientId' =&gt; '` + esc(clientID) + `',
    'clientSecret' =&gt; 'YOUR_CLIENT_SECRET',
    'senderId' =&gt; 'SOFTCENTS',
    'numbers' =&gt; '8801700000000',
    'contents' =&gt; 'Hello from PHP cURL!'
];
$ch = curl_init('` + base + `/api/v1/send-sms');
curl_setopt_array($ch, [
    CURLOPT_POST =&gt; true,
    CURLOPT_RETURNTRANSFER =&gt; true,
    CURLOPT_HTTPHEADER =&gt; ['Content-Type: application/json', 'Accept: application/json'],
    CURLOPT_POSTFIELDS =&gt; json_encode($payload),
]);
echo curl_exec($ch);</pre>` +
		`<p class="muted">Python</p><pre>import requests
url = "` + base + `/api/v1/send-sms"
payload = {"clientId": "` + esc(clientID) + `", "clientSecret": "YOUR_CLIENT_SECRET",
           "senderId": "SOFTCENTS", "numbers": "8801700000000",
           "contents": "Hello from Python!"}
print(requests.post(url, json=payload).text)</pre>` +
		`<p class="muted">Node.js</p><pre>const axios = require('axios');
axios.post('` + base + `/api/v1/send-sms', {
  clientId: '` + esc(clientID) + `', clientSecret: 'YOUR_CLIENT_SECRET',
  senderId: 'SOFTCENTS', numbers: '8801700000000',
  contents: 'Hello from Node.js!'
}).then(r =&gt; console.log(r.data));</pre></section>`)

	// Check balance
	b.WriteString(`<section class="doc-card" id="check-balance"><h2><span class="badge-method get">GET</span> Check Account Balance</h2>` +
		`<div class="endpoint-bar"><span class="badge-method get">GET</span><span class="endpoint-url">` + base + `/api/v1/check-balance</span></div>` +
		`<pre>curl -X GET "` + base + `/api/v1/check-balance?clientId=` + esc(clientID) + `&amp;clientSecret=YOUR_CLIENT_SECRET" -H "Accept: application/json"</pre></section>`)

	// JSON payloads
	b.WriteString(`<section class="doc-card" id="json-payloads"><h2>RFC Standard JSON Response Payloads</h2>` +
		`<p>All responses conform to clean REST standard formatting with HTTP status and inner application codes.</p>` +
		`<h3>Success Response (Code 1000 - 200 OK)</h3><pre>{
  "status": 200,
  "code": 1000,
  "message": "Message sent successfully.",
  "data": { "total_numbers": 1, "successful": 1, "failed": 0 }
}</pre>` +
		`<h3>Validation Error (Code 1003 - 422 Unprocessable)</h3><pre>{
  "status": 422,
  "code": 1003,
  "error": "VALIDATION_FAILED",
  "message": "The contents field is required."
}</pre></section>`)

	// Inbound
	b.WriteString(`<section class="doc-card" id="inbound"><h2>Inbound SMS &amp; Delivery Reports</h2>` +
		`<p>Upstream carriers push incoming messages to a single endpoint, where they are stored against the matching account.</p>` +
		`<div class="endpoint-bar"><span class="badge-method post">POST</span><span class="endpoint-url">` + base + `/api/v1/incoming-sms</span></div>` +
		`<pre>{
  "sender": "8801700000000",
  "receiver": "8809639189627",
  "message": "STOP 1234",
  "messageid": "ANB-77412",
  "gateway": "anbernet"
}</pre></section>`)

	// Error codes
	b.WriteString(`<section class="doc-card" id="error-codes"><h2>API Status &amp; Error Codes Directory</h2>` +
		`<div class="table-wrap"><table><tr><th>HTTP</th><th>Code</th><th>Meaning</th></tr>` +
		`<tr><td data-label="HTTP">200</td><td data-label="Code">1000</td><td data-label="Meaning">Success — message accepted / balance returned.</td></tr>` +
		`<tr><td data-label="HTTP">401</td><td data-label="Code">AUTH_FAILED</td><td data-label="Meaning">Invalid clientId / clientSecret.</td></tr>` +
		`<tr><td data-label="HTTP">402</td><td data-label="Code">INSUFFICIENT_BALANCE</td><td data-label="Meaning">Balance too low — recharge your account.</td></tr>` +
		`<tr><td data-label="HTTP">422</td><td data-label="Code">1003</td><td data-label="Meaning">Validation failed — check required parameters.</td></tr>` +
		`</table></div></section>`)

	// SDKs + replicas + endpoint tables
	b.WriteString(`<section class="doc-card" id="sdks"><h2>SDKs, Plugins &amp; Integrations</h2>` +
		`<p>Language SDKs: ` + strings.Join(sortedKeys(sdkFiles), ", ") + `.</p>` +
		`<p>Modules &amp; integrations: ` + strings.Join(sortedKeys(moduleFiles), ", ") + `.</p>` +
		`<p>Browser extensions: ` + strings.Join(sortedKeys(extensionFiles), ", ") + `.</p>` +
		`<p class="muted">Download from <code>/download-module/{type}</code>, <code>/download-sdk/{type}</code> and <code>/download-extension/{browser}</code>.</p>` +
		`<h3>Native API</h3>` + endpointTable(nativeEndpoints) +
		`<h3>BulkSMSBD-compatible API</h3><p>Full guide: <a href="/bulksms-api-bangladesh.php">/bulksms-api-bangladesh.php</a></p>` + endpointTable(bulkSmsBdEndpoints) +
		`<h3>SMSPanel-compatible API</h3><p>Full guide: <a href="/smspanel-api-bangladesh.php">/smspanel-api-bangladesh.php</a></p>` + endpointTable(smsPanelEndpoints) +
		`</section>`)

	b.WriteString(`<section class="doc-card" id="support"><h2>Need Technical Assistance?</h2>` +
		`<p>Having difficulty integrating the SMS system? Open a support ticket from your panel or contact us — we will help you connect.</p>` +
		`<a class="btn-primary" href="/login">Open Support Ticket</a></section>`)

	b.WriteString(`</main></div><footer><nav><a href="/about-us">About Us</a><a href="/pricing">Pricing</a>` +
		`<a href="/privacy">Privacy Policy</a><a href="/refund">Refund Policy</a>` +
		`<a href="/term/services">Terms of Service</a><a href="/contact-us">Contact Us</a></nav>` +
		`Developed by <strong style="color:#4876FF">Softcents SMS</strong></footer></body></html>`)
	return web.HTML(b.String())
}

const docsStyle = `<!doctype html><html lang="en"><head><meta charset="utf-8">` +
	`<meta name="viewport" content="width=device-width,initial-scale=1">` +
	`<title>REST API Reference &amp; Developer Documentation | Softcents SMS</title><style>` +
	`*{box-sizing:border-box}body{font-family:Roboto,Inter,system-ui,sans-serif;margin:0;background:#f8fafc;color:#0f172a;line-height:1.55}` +
	`.topbar{background:#000;color:#fff;padding:.9rem 1.25rem;display:flex;align-items:center;gap:.6rem}` +
	`.topbar .logo{background:#0095f6;color:#fff;font-weight:800;font-size:.72rem;padding:.55rem .5rem;border-radius:.6rem .6rem .6rem .15rem}` +
	`.topbar .brand{font-size:1.35rem;font-weight:800;letter-spacing:.04em;color:#fff;text-decoration:none}` +
	`.topbar nav{margin-left:auto;display:flex;gap:1rem;flex-wrap:wrap}.topbar nav a{color:#fff;text-decoration:none}` +
	`.wrap{max-width:76rem;margin:0 auto;padding:0 1rem}` +
	`.docs-hero{background:linear-gradient(135deg,#0948b3 0%,#08337a 100%);color:#fff;padding:40px 0 35px}` +
	`.docs-hero-badge{display:inline-flex;background:rgba(255,255,255,.15);padding:4px 12px;border-radius:9999px;font-size:12px;font-weight:600;margin-bottom:12px}` +
	`.docs-hero h1{font-size:2.2rem;font-weight:700;letter-spacing:-.5px;margin:0 0 10px}` +
	`.docs-hero p.lead{font-size:1.05rem;color:rgba(255,255,255,.9);max-width:820px;margin:0 0 20px}` +
	`.docs-base-url-bar{background:rgba(15,23,42,.6);border:1px solid rgba(255,255,255,.15);border-radius:8px;padding:8px 14px;display:inline-flex;gap:12px;flex-wrap:wrap;font-family:monospace;font-size:13px}` +
	`.hero-btns{display:flex;gap:.7rem;flex-wrap:wrap;margin-top:18px}` +
	`.btn-light{background:#fff;color:#0948b3;padding:.55rem 1rem;border-radius:.45rem;text-decoration:none;font-weight:600}` +
	`.btn-outline{border:1px solid rgba(255,255,255,.6);color:#fff;padding:.55rem 1rem;border-radius:.45rem;text-decoration:none;font-weight:600}` +
	`.btn-primary{display:inline-block;background:#4876FF;color:#fff;padding:.5rem 1rem;border-radius:.45rem;text-decoration:none;font-weight:600;border:none;cursor:pointer}` +
	`.docs-layout{display:grid;grid-template-columns:250px 1fr;gap:1.25rem;padding-top:1.5rem;padding-bottom:1.5rem;align-items:start}` +
	`.docs-sidebar{position:sticky;top:20px}.docs-sidebar-card{background:#fff;border:1px solid #e2e8f0;border-radius:12px;padding:16px}` +
	`.doc-nav-title{display:block;font-size:11px;font-weight:700;color:#94a3b8;letter-spacing:.8px;margin:14px 0 6px 8px}` +
	`.doc-nav-link{display:flex;align-items:center;gap:.45rem;padding:7px 12px;color:#475569;font-size:13.5px;font-weight:500;border-radius:6px;text-decoration:none}` +
	`.doc-nav-link:hover{color:#0948b3;background:#f1f5f9}` +
	`.badge-method{display:inline-block;padding:.12rem .45rem;border-radius:.35rem;font-size:.72rem;font-weight:700}` +
	`.badge-method.post{background:#dcfce7;color:#166534}.badge-method.get{background:#e0f2fe;color:#0369a1}` +
	`.doc-card{background:#fff;border:1px solid #e2e8f0;border-radius:12px;padding:1.4rem;margin-bottom:1.25rem;overflow-wrap:break-word}` +
	`.doc-card h2{margin-top:0;font-size:1.3rem}.doc-card h3{margin:1.2rem 0 .5rem}` +
	`.endpoint-bar{display:flex;align-items:center;gap:.6rem;background:#f1f5f9;border:1px solid #e2e8f0;border-radius:.5rem;padding:.6rem .8rem;flex-wrap:wrap}` +
	`.endpoint-url{font-family:monospace;font-size:.9rem;overflow-wrap:anywhere}` +
	`code{background:#f1f5f9;padding:.1rem .3rem;border-radius:.25rem;overflow-wrap:anywhere}` +
	`pre{background:#0f172a;color:#e2e8f0;padding:1rem;overflow:auto;border-radius:.5rem;font-size:.85rem}` +
	`.table-wrap{overflow-x:auto}table{border-collapse:collapse;width:100%;min-width:34rem}td,th{border:1px solid #e2e8f0;padding:.45rem .6rem;text-align:left;vertical-align:top}th{background:#f8fafc}` +
	`label{display:block;font-size:.85rem;font-weight:600;margin:.8rem 0 .3rem}` +
	`.cred-row{display:flex;gap:.6rem;flex-wrap:wrap}.cred-row input{flex:1;min-width:0;padding:.55rem .7rem;border:1px solid #cbd5e1;border-radius:.45rem;font-family:monospace}` +
	`.cred-row button{padding:.55rem 1rem;border:1px solid #cbd5e1;background:#fff;border-radius:.45rem;cursor:pointer}` +
	`.pill{background:#eff6ff;color:#0948b3;border-radius:9999px;padding:.15rem .6rem;font-size:.8rem;font-weight:600}` +
	`.muted{color:#64748b}a{color:#0948b3}` +
	`footer{max-width:76rem;margin:0 auto;padding:1rem;text-align:center;color:#64748b;font-size:.9rem}` +
	`footer nav{display:flex;flex-wrap:wrap;gap:.4rem 1rem;justify-content:center;margin-bottom:.5rem}footer a{color:#64748b;text-decoration:none}` +
	`@media(max-width:860px){.docs-layout{grid-template-columns:1fr}.docs-sidebar{position:static}.docs-hero h1{font-size:1.6rem}` +
	`.table-wrap{overflow:visible}table{display:block;min-width:0}table tr:first-child{display:none}table tr{display:block;border:1px solid #dbe3f0;border-radius:.6rem;padding:.3rem .8rem;margin-bottom:.7rem}` +
	`table td{display:flex;flex-wrap:wrap;justify-content:flex-end;gap:.2rem .8rem;border:none;border-bottom:1px dashed #e2e8f0;padding:.5rem 0;text-align:right;overflow-wrap:anywhere}` +
	`table td:last-child{border-bottom:none}table td::before{content:attr(data-label);flex:0 0 32%;margin-right:auto;text-align:left;font-size:.68rem;font-weight:700;text-transform:uppercase;color:#64748b}` +
	`pre{white-space:pre-wrap;overflow-wrap:anywhere}}` +
	`</style></head><body>`
