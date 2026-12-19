package legacy

import (
	"archive/zip"
	"html"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.laravel.com/web"
)

// Public developer documentation (PHP SoftcentsDocsController): /docs,
// /developer-options, /integrations, /api-docs (swagger), the BulkSmsBd
// and SmsPanel doc replicas, openapi.json, and module/SDK/extension
// downloads. Pages are self-contained HTML (no frontend build needed)
// and only document endpoints that exist in the Go app.

// page wraps the self-contained docs HTML in the same look as the
// panel/public pages (black TEXTSMS bar, white header links, light
// #ecf1f9 background, white card, blue #4876FF primary, footer) and
// keeps wide endpoint tables inside a horizontal scroll area so they
// never overflow a phone screen.
func page(title, body string) *web.Response {
	return web.HTML("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\">" +
		"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">" +
		"<title>" + html.EscapeString(title) + " — SoftCents SMS</title>" +
		"<style>*{box-sizing:border-box}" +
		"body{font-family:Roboto,Inter,system-ui,sans-serif;margin:0;background:#ecf1f9;color:#171717;line-height:1.55}" +
		".topbar{background:#000;color:#fff;padding:.9rem 1.25rem;display:flex;align-items:center;gap:.6rem;flex-wrap:nowrap}" +
		".topbar .logo{background:#0095f6;color:#fff;font-weight:800;font-size:.72rem;padding:.55rem .5rem;border-radius:.6rem .6rem .6rem .15rem}" +
		".topbar .brand{font-size:1.35rem;font-weight:800;letter-spacing:.04em;color:#fff;text-decoration:none}" +
		".topbar nav{margin-left:auto;display:flex;gap:1rem;flex-wrap:nowrap;overflow-x:auto;white-space:nowrap;-webkit-overflow-scrolling:touch}" +
		".topbar nav a{color:#fff;text-decoration:none;font-size:.95rem}" +
		".topbar nav a:hover{color:#8fb0ff}" +
		"main{max-width:56rem;margin:1.5rem auto;padding:0 1rem}" +
		".card{background:#fff;border:1px solid #e2e8f0;border-top:4px solid #4876FF;border-radius:.5rem;box-shadow:0 1px 2px rgba(0,0,0,.05);padding:1.25rem;overflow-wrap:break-word}" +
		"h1{margin-top:0;font-size:1.6rem}h2{margin-top:1.8rem}" +
		"a{color:#4876FF}" +
		"code{background:#f1f5f9;padding:.1rem .3rem;border-radius:.25rem;overflow-wrap:anywhere}" +
		".table-wrap{overflow-x:auto;-webkit-overflow-scrolling:touch}" +
		"table{border-collapse:collapse;width:100%;min-width:32rem}td,th{border:1px solid #e2e8f0;padding:.45rem .6rem;text-align:left;vertical-align:top}" +
		"th{background:#f8fafc}" +
		"pre{background:#111;color:#eee;padding:1rem;overflow:auto;border-radius:.5rem}" +
		"footer{max-width:56rem;margin:0 auto;padding:1rem;text-align:center;color:#64748b;font-size:.9rem}" +
		"footer nav{display:flex;flex-wrap:wrap;gap:.4rem 1rem;justify-content:center;margin-bottom:.5rem}" +
		"footer a{color:#64748b;text-decoration:none}footer a:hover{color:#4876FF}" +
		"@media(max-width:640px){.topbar{padding:.7rem .8rem;flex-wrap:wrap}.topbar .brand{font-size:1.05rem}.topbar nav{order:3;width:100%;margin-left:0;flex-wrap:wrap;overflow:visible;gap:.5rem 1rem}.topbar nav a{font-size:.9rem;padding:.35rem 0}h1{font-size:1.35rem}.card{padding:1rem}main{padding:0 .6rem;margin:1rem auto}.table-wrap{overflow:visible}table{display:block;min-width:0;width:100%}table tr:first-child{display:none}table tr{display:block;border:1px solid #dbe3f0;border-top:3px solid #4876FF;border-radius:.6rem;padding:.3rem .8rem;margin-bottom:.7rem;background:#fff}table td{display:flex;flex-wrap:wrap;justify-content:flex-end;gap:.2rem .8rem;border:none;border-bottom:1px dashed #e2e8f0;padding:.5rem 0;text-align:right;overflow-wrap:anywhere}table td:last-child{border-bottom:none}table td::before{content:attr(data-label);flex:0 0 32%;margin-right:auto;text-align:left;font-size:.68rem;font-weight:700;letter-spacing:.04em;text-transform:uppercase;color:#64748b;padding-top:.15rem}pre{white-space:pre-wrap;overflow-wrap:anywhere}}" +
		"</style></head><body>" +
		"<header class=\"topbar\"><span class=\"logo\">SMS</span>" +
		"<a class=\"brand\" href=\"/\">TEXTSMS</a>" +
		"<nav><a href=\"/\">Home</a><a href=\"/pricing\">Pricing</a>" +
		"<a href=\"/docs\">API Documentation</a><a href=\"/login\">Login</a>" +
		"<a href=\"/register\">Register</a></nav></header>" +
		"<main><div class=\"card\">" + body + "</div></main>" +
		"<footer><nav><a href=\"/about-us\">About Us</a><a href=\"/pricing\">Pricing</a>" +
		"<a href=\"/privacy\">Privacy Policy</a><a href=\"/refund\">Refund Policy</a>" +
		"<a href=\"/term/services\">Terms of Service</a><a href=\"/contact-us\">Contact Us</a></nav>" +
		"Developed by <strong style=\"color:#4876FF\">Softcents SMS</strong></footer>" +
		"</body></html>")
}

type endpoint struct{ method, path, desc string }

func endpointTable(rows []endpoint) string {
	var b strings.Builder
	b.WriteString("<div class=\"table-wrap\"><table><tr><th>Method</th><th>Endpoint</th><th>Description</th></tr>")
	for _, e := range rows {
		b.WriteString("<tr><td data-label=\"Method\">" + html.EscapeString(e.method) + "</td><td data-label=\"Endpoint\"><code>" +
			html.EscapeString(e.path) + "</code></td><td data-label=\"Description\">" + html.EscapeString(e.desc) + "</td></tr>")
	}
	b.WriteString("</table></div>")
	return b.String()
}

var nativeEndpoints = []endpoint{
	{"POST", "/api/sms/send", "Send SMS (X-API-Key or Bearer API key; JSON to/recipients, message, sender_id)"},
	{"GET", "/api/sms/balance", "Balance in paisa/taka (API key)"},
	{"GET|POST", "/send-message", "Legacy native send (api_key/client_secret, numbers, contents/message, senderId)"},
	{"GET|POST", "/check-balance", "Legacy native balance check (api_key/client_secret)"},
	{"GET|POST", "/api/v1/send-sms", "Same as /send-message under the v1 prefix"},
	{"GET|POST", "/api/v1/check-balance", "Same as /check-balance under the v1 prefix"},
	{"GET|POST", "/api/v1/incoming-sms", "Incoming SMS webhook (sender, receiver, message)"},
	{"GET", "/api-docs/openapi.json", "OpenAPI 3 description of the public API"},
}

var bulkSmsBdEndpoints = []endpoint{
	{"GET|POST", "/smsapi", "Send SMS (api_key, number, message, senderid)"},
	{"GET|POST", "/smsapimany", "Send to many numbers (same parameters, comma-separated number)"},
	{"GET|POST", "/getBalanceApi", "Check balance (api_key)"},
	{"GET|POST", "/getDeliveryReportApi", "Delivery report (api_key, message_id)"},
	{"GET|POST", "/api/v1/smsapi", "v1 alias of /smsapi"},
	{"GET|POST", "/api/v1/smsapimany", "v1 alias of /smsapimany"},
	{"GET|POST", "/api/v1/getBalanceApi", "v1 alias of /getBalanceApi"},
	{"GET|POST", "/api/v1/getDeliveryReportApi", "v1 alias of /getDeliveryReportApi"},
}

var smsPanelEndpoints = []endpoint{
	{"GET|POST", "/api/v2/SendSMS", "Send SMS (ApiKey, MobileNumbers, Message, SenderId)"},
	{"GET|POST", "/api/v2/SendBulkSMS", "Bulk send (same parameters)"},
	{"GET|POST", "/api/v3/SendSMS", "v3 send (same parameters)"},
	{"GET|POST", "/api/v3/SendBulkSMS", "v3 bulk send (same parameters)"},
	{"GET|POST", "/api/v2/Balance", "Balance (ApiKey)"},
	{"GET", "/api/v2/SenderId", "Approved sender IDs for the account (ApiKey)"},
	{"GET", "/api/v2/SMS/Status", "Message status (ApiKey)"},
	{"GET", "/api/v2/MessageStatus", "Message status alias (ApiKey)"},
}

// Integrations serves /integrations.
func Integrations(r *web.Request) *web.Response {
	return page("Integrations",
		"<h1>Integrations</h1><p>Connect SoftCents SMS to your stack with the "+
			"<a href=\"/docs\">HTTP API</a>, a BulkSMSBD- or SMSPanel-compatible client, "+
			"or one of the downloadable modules/SDKs:</p><ul>"+
			"<li>Modules: "+strings.Join(sortedKeys(moduleFiles), ", ")+"</li>"+
			"<li>SDKs: "+strings.Join(sortedKeys(sdkFiles), ", ")+"</li>"+
			"<li>Browser extensions: "+strings.Join(sortedKeys(extensionFiles), ", ")+"</li></ul>"+
			"<p>Download from <code>/download-module/{type}</code>, <code>/download-sdk/{type}</code>, "+
			"<code>/download-extension/{browser}</code>. If a package is not published yet the "+
			"endpoint answers 404 with the list of known types.</p>")
}

// BulkSmsBdDoc serves /bulksms-api-bangladesh(.php).
func BulkSmsBdDoc(r *web.Request) *web.Response {
	return page("BulkSMSBD API Bangladesh",
		"<h1>BulkSMSBD-Compatible SMS API</h1>"+
			"<p>Existing BulkSMSBD integrations keep working: replace the host with this "+
			"domain and use your SoftCents API key as <code>api_key</code>.</p>"+
			endpointTable(bulkSmsBdEndpoints)+
			"<h2>Example</h2><pre>GET /smsapi?api_key=YOUR_KEY&amp;number=8801XXXXXXXXX&amp;"+
			"message=Hello&amp;senderid=YourSender</pre>"+
			"<p>Responses carry <code>response_code</code> (202 = accepted, 200 = ok, "+
			"1002 = insufficient balance, 1011 = invalid API key, 1032 = IP not whitelisted).</p>")
}

// SmsPanelDoc serves /smspanel-api-bangladesh(.php) and /smspanel-api.
func SmsPanelDoc(r *web.Request) *web.Response {
	return page("SMSPanel API Bangladesh",
		"<h1>SMSPanel-Compatible SMS API</h1>"+
			"<p>Existing SMSPanel integrations keep working: replace the host with this "+
			"domain and use your SoftCents API key as <code>ApiKey</code>.</p>"+
			endpointTable(smsPanelEndpoints)+
			"<h2>Example</h2><pre>GET /api/v2/SendSMS?ApiKey=YOUR_KEY&amp;"+
			"MobileNumbers=8801XXXXXXXXX&amp;Message=Hello&amp;SenderId=YourSender</pre>"+
			"<p>Responses carry <code>errorCode</code> (0 = success, 1001 = invalid ApiKey, "+
			"1002 = IP not whitelisted, 1007 = insufficient balance) and <code>data</code>.</p>")
}

// Swagger serves /api-docs, /swagger and /swagger/index.html. No bundled
// Swagger UI assets are shipped; the page links the machine-readable
// spec, which any OpenAPI viewer can render.
func Swagger(r *web.Request) *web.Response {
	return page("API Docs (OpenAPI)",
		"<h1>API Docs</h1><p>The OpenAPI 3 specification is at "+
			"<a href=\"/api-docs/openapi.json\">/api-docs/openapi.json</a> "+
			"(also <a href=\"/swagger.json\">/swagger.json</a>). Load it in Swagger UI, "+
			"Postman or any OpenAPI viewer. Human-readable guides: <a href=\"/docs\">/docs</a>, "+
			"<a href=\"/bulksms-api-bangladesh.php\">BulkSMSBD</a>, "+
			"<a href=\"/smspanel-api-bangladesh.php\">SMSPanel</a>.</p>")
}

// OpenAPIJSON serves /api-docs/openapi.json and /swagger.json, describing
// only endpoints the Go app actually implements.
func OpenAPIJSON(r *web.Request) *web.Response {
	return web.JSON(openAPISpec()).WithHeader("Access-Control-Allow-Origin", "*")
}

// SmsPanelSwaggerJSON serves /swagger/v1/swagger.json (SMSPanel shape).
func SmsPanelSwaggerJSON(r *web.Request) *web.Response {
	paths := map[string]any{}
	for _, e := range smsPanelEndpoints {
		paths[e.path] = map[string]any{
			"get": map[string]any{"summary": e.desc,
				"responses": map[string]any{"200": map[string]any{"description": "errorCode/errorDescription/data envelope"}}},
		}
	}
	return web.JSON(map[string]any{
		"openapi": "3.0.1",
		"info":    map[string]any{"title": "SoftCents SMSPanel-compatible API", "version": "v2"},
		"paths":   paths,
	}).WithHeader("Access-Control-Allow-Origin", "*")
}

func openAPISpec() map[string]any {
	paths := map[string]any{}
	add := func(rows []endpoint) {
		for _, e := range rows {
			ops := map[string]any{}
			for _, m := range strings.Split(strings.ToLower(e.method), "|") {
				ops[m] = map[string]any{"summary": e.desc,
					"responses": map[string]any{"200": map[string]any{"description": "JSON response (see /docs for shapes)"}}}
			}
			paths[e.path] = ops
		}
	}
	add(nativeEndpoints)
	add(bulkSmsBdEndpoints)
	add(smsPanelEndpoints)
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":   "SoftCents SMS API",
			"version": "1.0.0",
			"description": "Native, BulkSMSBD-compatible and SMSPanel-compatible SMS APIs. " +
				"Authenticate with an API key created in the customer panel.",
		},
		"paths": paths,
	}
}

// Download allowlists mirror the PHP SoftcentsDocsController maps. The
// zip files themselves were not present in the PHP source snapshot
// (public/downloads/ absent), so until the real packages are migrated
// these endpoints answer a clear 404 listing known types — they never
// invent a file. If the file exists under public/downloads/… it is
// served as a download.
var moduleFiles = map[string]string{
	"wordpress": "softcents-sms-wordpress.zip", "woocommerce": "softcents-sms-wordpress.zip",
	"whmcs": "softcents-sms-whmcs.zip", "whmcs-provisioning": "softcents-sms-whmcs-provisioning.zip",
	"shopify": "softcents-sms-shopify.zip", "hubspot": "softcents-sms-hubspot.zip",
	"zohocrm": "softcents-sms-zohocrm.zip", "perfex": "softcents-sms-perfex-crm.zip",
	"googlesheets": "softcents-sms-googlesheets.zip", "zapier": "softcents-sms-zapier.zip",
	"pabbly": "softcents-sms-pabbly.zip", "make": "softcents-sms-make.zip",
	"n8n": "softcents-sms-n8n.zip", "odoo": "softcents-sms-odoo.zip",
	"freshdesk": "softcents-sms-freshdesk.zip", "tallyprime": "softcents-sms-tallyprime.zip",
	"rise": "softcents-sms-rise-crm.zip", "moodle": "softcents-sms-moodle.zip",
	"bulksmsbd":               "softcents-bulksmsbd-compatibility.zip",
	"bulksmsbd-compatibility": "softcents-bulksmsbd-compatibility.zip",
	"smspanel":                "softcents-smspanel-compatibility.zip",
	"smspanel-compatibility":  "softcents-smspanel-compatibility.zip",
}

var sdkFiles = map[string]string{
	"php": "softcents-sms-php-sdk.zip", "laravel": "softcents-sms-laravel-sdk.zip",
	"nodejs": "softcents-sms-nodejs-sdk.zip", "python": "softcents-sms-python-sdk.zip",
	"go": "softcents-sms-go-sdk.zip", "java": "softcents-sms-java-sdk.zip",
	"dotnet": "softcents-sms-dotnet-sdk.zip", "ruby": "softcents-sms-ruby-sdk.zip",
}

var extensionFiles = map[string]string{
	"chrome": "softcents-sms-chrome-extension.zip", "firefox": "softcents-sms-firefox-extension.zip",
	"brave": "softcents-sms-brave-extension.zip", "edge": "softcents-sms-edge-extension.zip",
}

// DownloadModule serves /download-module/{type} (and /users/download-module/{type}).
func DownloadModule(r *web.Request) *web.Response {
	return download(r, "modules", moduleFiles, r.PathValue("type"))
}

// DownloadSDK serves /download-sdk/{type} (and /users/download-sdk/{type}).
func DownloadSDK(r *web.Request) *web.Response {
	return download(r, "sdks", sdkFiles, r.PathValue("type"))
}

// DownloadExtension serves /download-extension/{browser}.
func DownloadExtension(r *web.Request) *web.Response {
	return download(r, "extensions", extensionFiles, r.PathValue("browser"))
}

func download(r *web.Request, dir string, allowed map[string]string, kind string) *web.Response {
	kind = strings.ToLower(strings.TrimSpace(kind))
	name, ok := allowed[kind]
	known := sortedKeys(allowed)
	sort.Strings(known)
	if !ok {
		return web.JSON(map[string]any{
			"success": false, "message": "Unknown download type: " + kind,
			"available_types": known,
		}).WithStatus(http.StatusNotFound)
	}
	path := filepath.Join("public", "downloads", dir, name)
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return web.Download(path, name)
	}
	// Live tree ships package sources as directories, not zips (the PHP
	// controller 404s on them). Zip the source dir on the fly so the
	// download actually works after migration.
	for _, cand := range []string{kind, kind + "-crm", strings.TrimSuffix(kind, "-compatibility")} {
		src := filepath.Join("public", "downloads", dir, cand)
		if info, err := os.Stat(src); err == nil && info.IsDir() {
			if zipped, err := zipDir(src, name); err == nil {
				return web.Download(zipped, name)
			}
		}
	}
	return web.JSON(map[string]any{
		"success": false,
		"message": "Package " + name + " is not published on this server yet.",
		"type":    kind, "file": name, "available_types": known,
	}).WithStatus(http.StatusNotFound)
}

// zipDir packs a package source directory into a temp zip file.
func zipDir(src, name string) (string, error) {
	tmp, err := os.CreateTemp("", "sms-download-*.zip")
	if err != nil {
		return "", err
	}
	defer tmp.Close()
	zw := zip.NewWriter(tmp)
	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(w, f)
		return err
	})
	if err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	return tmp.Name(), nil
}
