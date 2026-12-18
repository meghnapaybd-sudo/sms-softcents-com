@extends('layouts.web.master')

@section('title', 'SMSPanel API Bangladesh | 100% smspanel.softcents.com Replica')

@push('css')
<style>
/* Modern Enterprise Developer Documentation Stylesheet */
:root {
    --doc-primary: #0284c7;
    --doc-primary-dark: #0369a1;
    --doc-primary-light: #e0f2fe;
    --doc-secondary: #0f172a;
    --doc-accent: #06b6d4;
    --doc-success: #10b981;
    --doc-warning: #f59e0b;
    --doc-danger: #ef4444;
    --doc-bg: #f8fafc;
    --doc-card-bg: #ffffff;
    --doc-border: #e2e8f0;
    --doc-text: #1e293b;
    --doc-text-muted: #64748b;
    --doc-code-bg: #0f172a;
    --doc-font: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
    --doc-mono: "Fira Code", Consolas, Monaco, "Courier New", monospace;
}

body {
    background-color: var(--doc-bg);
}

.api-documentation {
    padding: 30px 0 80px 0;
    color: var(--doc-text);
    font-family: var(--doc-font);
}

/* Breadcrumbs */
.doc-breadcrumb {
    font-size: 13.5px;
    margin-bottom: 20px;
}
.doc-breadcrumb a {
    color: var(--doc-text-muted);
    text-decoration: none;
    transition: color 0.2s;
}
.doc-breadcrumb a:hover {
    color: var(--doc-primary);
}

/* Hero Section */
.doc-hero {
    background: linear-gradient(135deg, #0f172a 0%, #1e293b 50%, #0369a1 100%);
    color: #ffffff;
    border-radius: 16px;
    padding: 36px 32px;
    margin-bottom: 30px;
    box-shadow: 0 20px 35px -10px rgba(2, 132, 199, 0.25);
    position: relative;
    overflow: hidden;
}
.doc-hero::after {
    content: "";
    position: absolute;
    top: -50%;
    right: -20%;
    width: 400px;
    height: 400px;
    background: radial-gradient(circle, rgba(56, 189, 248, 0.15) 0%, rgba(0, 0, 0, 0) 70%);
    pointer-events: none;
}
.doc-hero h1 {
    font-size: 32px;
    font-weight: 800;
    letter-spacing: -0.5px;
    color: #ffffff;
    margin-bottom: 12px;
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
}
.doc-hero .doc-intro {
    font-size: 16px;
    color: #cbd5e1;
    max-width: 860px;
    line-height: 1.6;
    margin-bottom: 20px;
}
.gateway-status-pill {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    background: rgba(16, 185, 129, 0.15);
    border: 1px solid rgba(16, 185, 129, 0.4);
    color: #6ee7b7;
    padding: 4px 12px;
    border-radius: 50px;
    font-size: 12.5px;
    font-weight: 600;
}
.gateway-status-pill .pulse-dot {
    width: 8px;
    height: 8px;
    background: #10b981;
    border-radius: 50%;
    box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.7);
    animation: docPulse 1.8s infinite;
}
@keyframes docPulse {
    0% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.7); }
    70% { transform: scale(1); box-shadow: 0 0 0 8px rgba(16, 185, 129, 0); }
    100% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(16, 185, 129, 0); }
}

/* Quick Nav Pills */
.doc-quick-nav {
    display: flex;
    gap: 8px;
    overflow-x: auto;
    -webkit-overflow-scrolling: touch;
    padding: 10px 0 16px 0;
    margin-bottom: 24px;
    position: sticky;
    top: 70px;
    z-index: 99;
    background: rgba(248, 250, 252, 0.95);
    backdrop-filter: blur(8px);
}
.doc-quick-nav::-webkit-scrollbar {
    height: 4px;
}
.doc-quick-nav::-webkit-scrollbar-thumb {
    background: #cbd5e1;
    border-radius: 4px;
}
.quick-pill {
    background: #ffffff;
    border: 1px solid #e2e8f0;
    padding: 7px 16px;
    border-radius: 50px;
    color: #475569;
    font-size: 13px;
    font-weight: 600;
    text-decoration: none;
    white-space: nowrap;
    transition: all 0.2s ease;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.02);
    display: inline-flex;
    align-items: center;
    gap: 6px;
}
.quick-pill:hover, .quick-pill.active {
    background: var(--doc-primary);
    color: #ffffff;
    border-color: var(--doc-primary);
    transform: translateY(-1px);
    box-shadow: 0 4px 10px rgba(2, 132, 199, 0.25);
}

/* Migration Steps Cards */
.compat-banner {
    background: #ffffff;
    border: 1px solid var(--doc-border);
    border-radius: 14px;
    padding: 24px;
    margin-bottom: 30px;
    box-shadow: 0 4px 18px rgba(0, 0, 0, 0.03);
}
.compat-banner h3 {
    font-size: 20px;
    font-weight: 700;
    color: var(--doc-secondary);
    margin-bottom: 8px;
}
.compat-steps-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
    gap: 16px;
    margin-top: 20px;
}
.compat-card {
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 16px;
    transition: all 0.2s;
    position: relative;
}
.compat-card:hover {
    background: #ffffff;
    border-color: var(--doc-primary);
    box-shadow: 0 8px 20px rgba(2, 132, 199, 0.08);
}
.compat-card .step-badge {
    width: 28px;
    height: 28px;
    background: var(--doc-primary);
    color: #ffffff;
    border-radius: 50%;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 13px;
    margin-bottom: 10px;
}
.compat-card .step-title {
    font-size: 14px;
    font-weight: 700;
    color: var(--doc-secondary);
    margin-bottom: 6px;
}
.compat-card .step-code {
    background: #0f172a;
    color: #38bdf8;
    font-family: var(--doc-mono);
    font-size: 12px;
    padding: 6px 10px;
    border-radius: 6px;
    display: block;
    word-break: break-all;
    border: 1px solid #1e293b;
}

/* Endpoint Document Panels */
.endpoint-panel {
    background: #ffffff;
    border: 1px solid var(--doc-border);
    border-radius: 14px;
    margin-bottom: 28px;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.04);
    overflow: hidden;
    transition: box-shadow 0.2s;
}
.endpoint-panel:hover {
    box-shadow: 0 8px 28px rgba(0, 0, 0, 0.08);
}
.endpoint-panel-header {
    background: #ffffff;
    padding: 18px 24px;
    border-bottom: 1px solid var(--doc-border);
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 12px;
}
.endpoint-panel-header h3 {
    margin: 0;
    font-size: 18px;
    font-weight: 700;
    color: var(--doc-secondary);
    display: flex;
    align-items: center;
    gap: 10px;
}
.endpoint-panel-body {
    padding: 24px;
}

/* Method Badges */
.badge-verb {
    font-family: var(--doc-mono);
    font-size: 12px;
    font-weight: 700;
    padding: 4px 10px;
    border-radius: 6px;
    letter-spacing: 0.5px;
    text-transform: uppercase;
}
.badge-verb.verb-post {
    background: #eff6ff;
    color: #2563eb;
    border: 1px solid #bfdbfe;
}
.badge-verb.verb-get {
    background: #ecfdf5;
    color: #059669;
    border: 1px solid #a7f3d0;
}

/* API URL Display Bar */
.api-url-bar {
    background: #0f172a;
    color: #f8fafc;
    border-radius: 10px;
    padding: 12px 18px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 20px;
    font-family: var(--doc-mono);
    font-size: 13.5px;
    overflow-x: auto;
}
.api-url-bar .url-text {
    color: #38bdf8;
    word-break: break-all;
}
.copy-url-btn {
    background: rgba(255, 255, 255, 0.15);
    color: #ffffff;
    border: 1px solid rgba(255, 255, 255, 0.2);
    padding: 5px 12px;
    border-radius: 6px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    white-space: nowrap;
    transition: all 0.2s;
    display: inline-flex;
    align-items: center;
    gap: 6px;
}
.copy-url-btn:hover {
    background: var(--doc-primary);
    border-color: var(--doc-primary);
    color: #ffffff;
}

/* Tables */
.doc-table-wrap {
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    overflow-x: auto;
    -webkit-overflow-scrolling: touch;
    margin-bottom: 24px;
}
.doc-table {
    width: 100%;
    margin-bottom: 0;
    border-collapse: separate;
    border-spacing: 0;
}
.doc-table thead th {
    background: #f8fafc;
    color: #334155;
    font-weight: 700;
    font-size: 13px;
    text-transform: uppercase;
    letter-spacing: 0.5px;
    padding: 12px 16px;
    border-bottom: 2px solid #e2e8f0;
    white-space: nowrap;
}
.doc-table tbody td {
    padding: 12px 16px;
    font-size: 13.5px;
    vertical-align: middle;
    border-bottom: 1px solid #f1f5f9;
}
.doc-table tbody tr:last-child td {
    border-bottom: none;
}
.doc-table tbody tr:hover td {
    background-color: #f8fafc;
}
.doc-table code {
    background: #f1f5f9;
    color: #0f172a;
    font-family: var(--doc-mono);
    font-size: 12.5px;
    padding: 2px 6px;
    border-radius: 4px;
}

/* Mac OS Style Code Boxes */
.code-window {
    background: #0f172a;
    border-radius: 10px;
    overflow: hidden;
    margin-bottom: 20px;
    border: 1px solid #1e293b;
}
.code-window-top {
    background: #1e293b;
    padding: 10px 16px;
    display: flex;
    align-items: center;
    justify-content: space-between;
}
.code-dots {
    display: flex;
    gap: 6px;
}
.code-dot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
}
.dot-r { background: #ef4444; }
.dot-y { background: #f59e0b; }
.dot-g { background: #10b981; }
.code-title {
    color: #94a3b8;
    font-size: 12px;
    font-family: var(--doc-mono);
}
.code-window pre {
    margin: 0;
    padding: 18px 20px;
    color: #f8fafc;
    font-family: var(--doc-mono);
    font-size: 13px;
    line-height: 1.6;
    overflow-x: auto;
}

/* Tabs */
.nav-code-tabs {
    border-bottom: 2px solid #e2e8f0;
    gap: 4px;
    margin-bottom: 16px;
}
.nav-code-tabs .nav-link {
    border: none;
    background: transparent;
    color: var(--doc-text-muted);
    font-weight: 600;
    font-size: 13px;
    padding: 8px 16px;
    border-radius: 6px 6px 0 0;
    transition: all 0.2s;
}
.nav-code-tabs .nav-link:hover {
    color: var(--doc-primary);
}
.nav-code-tabs .nav-link.active {
    color: var(--doc-primary);
    border-bottom: 2px solid var(--doc-primary);
    background: rgba(2, 132, 199, 0.05);
}

/* Sandbox Console */
.sandbox-console {
    background: #ffffff;
    border: 2px solid #e2e8f0;
    border-radius: 14px;
    padding: 26px;
    margin-top: 35px;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.05);
}
.sandbox-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 10px;
    margin-bottom: 20px;
    padding-bottom: 16px;
    border-bottom: 1px solid #e2e8f0;
}
.sandbox-header h4 {
    margin: 0;
    font-size: 20px;
    font-weight: 800;
    color: var(--doc-secondary);
}

/* Floating Back to Top Button */
.doc-back-to-top {
    position: fixed;
    bottom: 28px;
    right: 28px;
    width: 44px;
    height: 44px;
    background: var(--doc-primary);
    color: #ffffff;
    border: none;
    border-radius: 50%;
    display: none;
    align-items: center;
    justify-content: center;
    font-size: 16px;
    cursor: pointer;
    box-shadow: 0 6px 20px rgba(2, 132, 199, 0.35);
    transition: all 0.2s;
    z-index: 999;
}
.doc-back-to-top:hover {
    background: var(--doc-primary-dark);
    transform: translateY(-3px);
}

@media (max-width: 768px) {
    .doc-hero {
        padding: 24px 18px;
        border-radius: 12px;
    }
    .doc-hero h1 {
        font-size: 24px;
    }
    .endpoint-panel-header {
        padding: 14px 16px;
    }
    .endpoint-panel-body {
        padding: 16px;
    }
    .doc-table thead th, .doc-table tbody td {
        padding: 8px 10px;
        font-size: 12px;
    }
    .doc-table {
        min-width: 540px;
    }
    .api-url-bar {
        font-size: 12px;
        padding: 10px 14px;
    }
}
</style>
@endpush

@section('main_content')
<main class="api-documentation">
    <div class="container">

        <!-- Top Breadcrumbs -->
        <nav aria-label="breadcrumb" class="doc-breadcrumb">
            <ol class="breadcrumb mb-0">
                <li class="breadcrumb-item"><a href="{{ route('home.index') }}"><i class="fas fa-home me-1"></i> Home</a></li>
                <li class="breadcrumb-item"><a href="{{ route('docs.index') }}">Developer Docs</a></li>
                <li class="breadcrumb-item active text-primary fw-bold" aria-current="page">SMSPanel API Bangladesh</li>
            </ol>
        </nav>

        <!-- Header Banner Section (sms.bd style) -->
        <section class="header_section page-banner rounded-4 mb-4 p-4 p-lg-5 text-white" style="background: linear-gradient(120deg, #0948b3 15% 50%, #0948b3f7 47% 100%);">
            <div class="row align-items-center">
                <div class="col-lg-8">
                    <span class="badge bg-info text-dark fw-bold px-3 py-2 mb-3" style="border-radius: 50px;">
                        <i class="fas fa-server me-1"></i> 100% smspanel.softcents.com Replica • Production Gateway
                    </span>
                    <h1 class="display-5 fw-bold text-white mb-2">SMSPanel API Bangladesh Documentation</h1>
                    <p class="lead text-white mb-3" style="font-size: 1.1rem; line-height: 1.6;">Integrate or migrate your ASP.NET, PHP, Java, Python or mobile clients with 100% <code>smspanel.softcents.com</code> compatible endpoints. Supports single &amp; bulk SMS dispatch, Masking/Non-Masking credit balance, sender IDs, and live carrier delivery reports.</p>
                    <div class="d-flex flex-wrap gap-2">
                        <a href="{{ route('swagger.html') }}" target="_blank" class="btn btn-brand-03">
                            <i class="fas fa-bolt me-1"></i> Open Swagger UI (/swagger/index.html)
                        </a>
                        <a href="{{ route('public.modules.download', 'smspanel') }}" class="btn btn-outline-light">
                            <i class="fas fa-download me-1"></i> Download Plugin (.zip)
                        </a>
                    </div>
                </div>
                <div class="col-lg-4 text-center d-none d-lg-block">
                    <img class="img-fluid trnsparent-shadow" src="{{ asset('assets/images/integrations/tech.svg') }}" alt="SMSPanel Integration" width="280">
                </div>
            </div>
        </section>

        <!-- Sticky Quick-Nav Pills -->
        <div class="doc-quick-nav">
            <a href="#migration-guide" class="quick-pill"><i class="fas fa-shield-alt text-info"></i> Migration Guide</a>
            <a href="#endpoint-sendsms" class="quick-pill"><i class="fas fa-paper-plane text-primary"></i> 1. SendSMS</a>
            <a href="#endpoint-bulksms" class="quick-pill"><i class="fas fa-users text-primary"></i> 2. SendBulkSMS</a>
            <a href="#endpoint-balance" class="quick-pill"><i class="fas fa-wallet text-success"></i> 3. Balance</a>
            <a href="#endpoint-senderid" class="quick-pill"><i class="fas fa-id-badge text-warning"></i> 4. SenderId</a>
            <a href="#endpoint-status" class="quick-pill"><i class="fas fa-check-double text-secondary"></i> 5. SMS Status</a>
            <a href="#sandbox" class="quick-pill"><i class="fas fa-terminal text-info"></i> Live Sandbox</a>
            <a href="#plugin-download" class="quick-pill"><i class="fab fa-wordpress text-success"></i> WordPress Plugin</a>
        </div>

        <!-- Migration & Unified Credentials Guide -->
        <div class="compat-banner" id="migration-guide">
            <div class="d-flex align-items-center gap-2 mb-2">
                <span class="badge bg-info text-dark fw-bold px-2 py-1">Zero Code Rewriting</span>
                <span class="badge bg-success bg-opacity-10 text-success border border-success">Same Credentials Guaranteed</span>
            </div>
            <h3>স্মার্ট মাইগ্রেশন গাইড: Customer শুধু ৪টি সেটিংস পরিবর্তন করবেন!</h3>
            <p class="text-muted mb-0 small">
                যদি আপনার সফটওয়্যার বা ERP-তে <code>smspanel.softcents.com</code> API ব্যবহৃত হয়, তবে বিদ্যমান কোড পরিবর্তন না করে নিচের ৪টি ভ্যালু দিন। একই অ্যাকাউন্ট ক্রেডেনশিয়াল (<code>ClientId</code>, <code>ApiKey</code>, <code>SenderId</code>) দিয়ে <strong>BulkSMSBD</strong>, <strong>SMSPanel</strong> এবং <strong>Softcents REST API</strong> তিনটিই কাজ করবে!
            </p>

            <div class="compat-steps-grid">
                <div class="compat-card">
                    <span class="step-badge">1</span>
                    <div class="step-title">API Base URL</div>
                    <code class="step-code">https://sms.softcents.com/api/v2/SendSMS</code>
                </div>
                <div class="compat-card">
                    <span class="step-badge">2</span>
                    <div class="step-title">ApiKey (Secret Key)</div>
                    <code class="step-code">আপনার Softcents Secret Key</code>
                </div>
                <div class="compat-card">
                    <span class="step-badge">3</span>
                    <div class="step-title">ClientId</div>
                    <code class="step-code">আপনার Softcents Client ID (যেমন: 000470)</code>
                </div>
                <div class="compat-card">
                    <span class="step-badge">4</span>
                    <div class="step-title">SenderId</div>
                    <code class="step-code">অনুমোদিত Virtual Number / Masking</code>
                </div>
            </div>
        </div>

        <!-- 1. SendSMS API -->
        <div class="endpoint-panel" id="endpoint-sendsms">
            <div class="endpoint-panel-header">
                <h3>
                    <span class="badge-verb verb-post">POST</span>
                    <span class="badge-verb verb-get">GET</span>
                    <span>1. SMSPanel SendSMS API (Single Message)</span>
                </h3>
                <span class="badge bg-light text-dark border">v2 &amp; v3 Compatible</span>
            </div>
            <div class="endpoint-panel-body">
                <div class="api-url-bar">
                    <div>
                        <span class="text-white-50 me-2">Endpoint:</span>
                        <span class="url-text" id="url_single">https://sms.softcents.com/api/v2/SendSMS?ApiKey={ApiKey}&ClientId={ClientId}&SenderId={SenderId}&Message={Message}&MobileNumbers={MobileNumbers}&Is_Unicode={Is_Unicode}</span>
                    </div>
                    <button class="copy-url-btn" onclick="copySnippet('url_single')">
                        <i class="far fa-copy"></i> Copy
                    </button>
                </div>
                <p class="text-muted small mb-4"><strong>Alternate v3 URL:</strong> <code>https://sms.softcents.com/api/v3/SendSMS</code> (100% parameter identical)</p>

                <h6 class="fw-bold mb-3"><i class="fas fa-sliders-h text-primary me-2"></i>Request Parameters:</h6>
                <div class="doc-table-wrap">
                    <table class="doc-table">
                        <thead>
                            <tr>
                                <th>Parameter</th>
                                <th>Type</th>
                                <th>Status</th>
                                <th>Description</th>
                                <th>Example</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><code>ApiKey</code></td>
                                <td>String</td>
                                <td><span class="badge bg-danger">Required</span></td>
                                <td>Softcents Account API Key / Client Secret</td>
                                <td><code>YOUR_API_KEY</code></td>
                            </tr>
                            <tr>
                                <td><code>ClientId</code></td>
                                <td>String</td>
                                <td><span class="badge bg-danger">Required</span></td>
                                <td>Softcents Customer Client ID</td>
                                <td><code>000470</code></td>
                            </tr>
                            <tr>
                                <td><code>SenderId</code></td>
                                <td>String</td>
                                <td><span class="badge bg-danger">Required</span></td>
                                <td>Approved Virtual Number or Masking Name</td>
                                <td><code>017XXXXXXXX</code></td>
                            </tr>
                            <tr>
                                <td><code>MobileNumbers</code></td>
                                <td>String</td>
                                <td><span class="badge bg-danger">Required</span></td>
                                <td>Recipient 11-digit Bangladesh phone number (017... or 88017...)</td>
                                <td><code>01712345678</code></td>
                            </tr>
                            <tr>
                                <td><code>Message</code></td>
                                <td>String</td>
                                <td><span class="badge bg-danger">Required</span></td>
                                <td>Message body. Supports Bengali Unicode and English GSM.</td>
                                <td><code>আপনার ওটিপি কোড হলো ১২৩৪৫৬</code></td>
                            </tr>
                            <tr>
                                <td><code>Is_Unicode</code></td>
                                <td>Boolean</td>
                                <td><span class="badge bg-secondary">Optional</span></td>
                                <td>Set <code>true</code> for Unicode Bangla messages (Auto-detected).</td>
                                <td><code>true</code></td>
                            </tr>
                        </tbody>
                    </table>
                </div>

                <!-- Code Tabs -->
                <h6 class="fw-bold mb-3"><i class="fas fa-code text-info me-2"></i>Integration Samples:</h6>
                <ul class="nav nav-code-tabs" role="tablist">
                    <li class="nav-item"><button class="nav-link active" data-bs-toggle="tab" data-bs-target="#tab-curl">cURL (Bash)</button></li>
                    <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-php">PHP (cURL)</button></li>
                    <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-csharp">C# (.NET)</button></li>
                    <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-python">Python</button></li>
                    <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-node">Node.js</button></li>
                </ul>
                <div class="tab-content">
                    <div class="tab-pane fade show active" id="tab-curl">
                        <div class="code-window">
                            <div class="code-window-top">
                                <div class="code-dots"><span class="code-dot dot-r"></span><span class="code-dot dot-y"></span><span class="code-dot dot-g"></span></div>
                                <span class="code-title">Terminal / Bash</span>
                                <button class="copy-url-btn" onclick="copySnippet('code_curl')"><i class="far fa-copy"></i> Copy</button>
                            </div>
                            <pre><code id="code_curl">curl -X POST "https://sms.softcents.com/api/v2/SendSMS" \
  -d "ApiKey=YOUR_API_KEY" \
  -d "ClientId=000470" \
  -d "SenderId=017XXXXXXXX" \
  -d "Message=Hello from SMSPanel API" \
  -d "MobileNumbers=01712345678" \
  -d "Is_Unicode=false"</code></pre>
                        </div>
                    </div>
                    <div class="tab-pane fade" id="tab-php">
                        <div class="code-window">
                            <div class="code-window-top">
                                <div class="code-dots"><span class="code-dot dot-r"></span><span class="code-dot dot-y"></span><span class="code-dot dot-g"></span></div>
                                <span class="code-title">send_sms.php</span>
                                <button class="copy-url-btn" onclick="copySnippet('code_php')"><i class="far fa-copy"></i> Copy</button>
                            </div>
                            <pre><code id="code_php">&lt;?php
$url = "https://sms.softcents.com/api/v2/SendSMS";
$data = [
    "ApiKey"        => "YOUR_API_KEY",
    "ClientId"      => "000470",
    "SenderId"      => "017XXXXXXXX",
    "Message"       => "আপনার ওটিপি কোড হলো ১২৩৪৫৬",
    "MobileNumbers" => "01712345678",
    "Is_Unicode"    => true
];

$ch = curl_init();
curl_setopt($ch, CURLOPT_URL, $url);
curl_setopt($ch, CURLOPT_POST, 1);
curl_setopt($ch, CURLOPT_POSTFIELDS, http_build_query($data));
curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
$response = curl_exec($ch);
curl_close($ch);

echo $response;
?&gt;</code></pre>
                        </div>
                    </div>
                    <div class="tab-pane fade" id="tab-csharp">
                        <div class="code-window">
                            <div class="code-window-top">
                                <div class="code-dots"><span class="code-dot dot-r"></span><span class="code-dot dot-y"></span><span class="code-dot dot-g"></span></div>
                                <span class="code-title">Program.cs</span>
                                <button class="copy-url-btn" onclick="copySnippet('code_cs')"><i class="far fa-copy"></i> Copy</button>
                            </div>
                            <pre><code id="code_cs">using System;
using System.Net.Http;
using System.Collections.Generic;
using System.Threading.Tasks;

class Program {
    static async Task Main() {
        using (var client = new HttpClient()) {
            var values = new Dictionary&lt;string, string&gt; {
                { "ApiKey", "YOUR_API_KEY" },
                { "ClientId", "000470" },
                { "SenderId", "017XXXXXXXX" },
                { "Message", "Hello from C# .NET" },
                { "MobileNumbers", "01712345678" },
                { "Is_Unicode", "false" }
            };
            var content = new FormUrlEncodedContent(values);
            var response = await client.PostAsync("https://sms.softcents.com/api/v2/SendSMS", content);
            Console.WriteLine(await response.Content.ReadAsStringAsync());
        }
    }
}</code></pre>
                        </div>
                    </div>
                    <div class="tab-pane fade" id="tab-python">
                        <div class="code-window">
                            <div class="code-window-top">
                                <div class="code-dots"><span class="code-dot dot-r"></span><span class="code-dot dot-y"></span><span class="code-dot dot-g"></span></div>
                                <span class="code-title">send_sms.py</span>
                                <button class="copy-url-btn" onclick="copySnippet('code_py')"><i class="far fa-copy"></i> Copy</button>
                            </div>
                            <pre><code id="code_py">import requests

url = "https://sms.softcents.com/api/v2/SendSMS"
payload = {
    "ApiKey": "YOUR_API_KEY",
    "ClientId": "000470",
    "SenderId": "017XXXXXXXX",
    "Message": "Hello from Python",
    "MobileNumbers": "01712345678",
    "Is_Unicode": "false"
}
response = requests.post(url, data=payload)
print(response.json())</code></pre>
                        </div>
                    </div>
                    <div class="tab-pane fade" id="tab-node">
                        <div class="code-window">
                            <div class="code-window-top">
                                <div class="code-dots"><span class="code-dot dot-r"></span><span class="code-dot dot-y"></span><span class="code-dot dot-g"></span></div>
                                <span class="code-title">send_sms.js</span>
                                <button class="copy-url-btn" onclick="copySnippet('code_node')"><i class="far fa-copy"></i> Copy</button>
                            </div>
                            <pre><code id="code_node">const axios = require('axios');
const qs = require('querystring');

axios.post('https://sms.softcents.com/api/v2/SendSMS', qs.stringify({
    ApiKey: 'YOUR_API_KEY',
    ClientId: '000470',
    SenderId: '017XXXXXXXX',
    Message: 'Hello from Node.js',
    MobileNumbers: '01712345678',
    Is_Unicode: false
})).then(res => console.log(res.data));</code></pre>
                        </div>
                    </div>
                </div>

                <!-- Success Response -->
                <h6 class="fw-bold mb-2"><i class="fas fa-check-circle text-success me-2"></i>Success JSON Response:</h6>
                <div class="code-window">
                    <div class="code-window-top">
                        <div class="code-dots"><span class="code-dot dot-r"></span><span class="code-dot dot-y"></span><span class="code-dot dot-g"></span></div>
                        <span class="code-title">HTTP 200 OK</span>
                    </div>
                    <pre><code class="text-success">{
  "errorCode": 0,
  "errorDescription": "Success",
  "data": [
    {
      "messageId": "SC-1731587391-7489",
      "customSmsId": "SC-1731587391-7489",
      "mobileNumber": "01712345678",
      "smsCost": 0.35,
      "totalParts": 1
    }
  ]
}</code></pre>
                </div>
            </div>
        </div>

        <!-- 2. SendBulkSMS API -->
        <div class="endpoint-panel" id="endpoint-bulksms">
            <div class="endpoint-panel-header">
                <h3>
                    <span class="badge-verb verb-post">POST</span>
                    <span class="badge-verb verb-get">GET</span>
                    <span>2. SMSPanel SendBulkSMS API (Multiple Numbers)</span>
                </h3>
                <span class="badge bg-light text-dark border">Bulk Campaign</span>
            </div>
            <div class="endpoint-panel-body">
                <div class="api-url-bar">
                    <div>
                        <span class="text-white-50 me-2">Endpoint:</span>
                        <span class="url-text" id="url_bulk">https://sms.softcents.com/api/v2/SendBulkSMS?ApiKey={ApiKey}&ClientId={ClientId}&SenderId={SenderId}&Message={Message}&MobileNumbers={CommaSeparatedNumbers}&Is_Unicode={Is_Unicode}</span>
                    </div>
                    <button class="copy-url-btn" onclick="copySnippet('url_bulk')">
                        <i class="far fa-copy"></i> Copy
                    </button>
                </div>
                <p class="text-muted small">In <code>MobileNumbers</code>, pass comma-separated phone numbers: <code>01712345678,01812345678,01912345678</code>.</p>
            </div>
        </div>

        <!-- 3. Balance API -->
        <div class="endpoint-panel" id="endpoint-balance">
            <div class="endpoint-panel-header">
                <h3>
                    <span class="badge-verb verb-get">GET</span>
                    <span class="badge-verb verb-post">POST</span>
                    <span>3. SMSPanel Balance API (Credit Breakdown)</span>
                </h3>
                <span class="badge bg-success bg-opacity-10 text-success border border-success">Masking &amp; Non-Masking</span>
            </div>
            <div class="endpoint-panel-body">
                <div class="api-url-bar">
                    <div>
                        <span class="text-white-50 me-2">Endpoint:</span>
                        <span class="url-text" id="url_bal">https://sms.softcents.com/api/v2/Balance?ClientId={ClientId}&ApiKey={ApiKey}</span>
                    </div>
                    <button class="copy-url-btn" onclick="copySnippet('url_bal')">
                        <i class="far fa-copy"></i> Copy
                    </button>
                </div>

                <div class="code-window">
                    <div class="code-window-top">
                        <div class="code-dots"><span class="code-dot dot-r"></span><span class="code-dot dot-y"></span><span class="code-dot dot-g"></span></div>
                        <span class="code-title">JSON Response (HTTP 200)</span>
                    </div>
                    <pre><code class="text-info">{
  "errorCode": 0,
  "errorDescription": "Success",
  "data": [
    {
      "currencySymbol": "৳",
      "productType": 1,
      "productTypeName": "Masking",
      "credits": 120,
      "totalCredits": "120.00"
    },
    {
      "currencySymbol": "৳",
      "productType": 2,
      "productTypeName": "Non-Masking",
      "credits": 120,
      "totalCredits": "120.00"
    }
  ]
}</code></pre>
                </div>
            </div>
        </div>

        <!-- 4. SenderId API -->
        <div class="endpoint-panel" id="endpoint-senderid">
            <div class="endpoint-panel-header">
                <h3>
                    <span class="badge-verb verb-get">GET</span>
                    <span>4. SMSPanel SenderId List API</span>
                </h3>
                <span class="badge bg-info bg-opacity-10 text-dark border border-info">Approved Sender IDs</span>
            </div>
            <div class="endpoint-panel-body">
                <div class="api-url-bar">
                    <div>
                        <span class="text-white-50 me-2">Endpoint:</span>
                        <span class="url-text" id="url_sender">https://sms.softcents.com/api/v2/SenderId?ClientId={ClientId}&ApiKey={ApiKey}</span>
                    </div>
                    <button class="copy-url-btn" onclick="copySnippet('url_sender')">
                        <i class="far fa-copy"></i> Copy
                    </button>
                </div>
            </div>
        </div>

        <!-- 5. Delivery Status API -->
        <div class="endpoint-panel" id="endpoint-status">
            <div class="endpoint-panel-header">
                <h3>
                    <span class="badge-verb verb-get">GET</span>
                    <span>5. SMS Delivery Status API</span>
                </h3>
                <span class="badge bg-secondary bg-opacity-10 text-secondary border">Real-time DLR</span>
            </div>
            <div class="endpoint-panel-body">
                <div class="api-url-bar">
                    <div>
                        <span class="text-white-50 me-2">Endpoint:</span>
                        <span class="url-text" id="url_status">https://sms.softcents.com/api/v2/SMS/Status?ClientId={ClientId}&ApiKey={ApiKey}&MessageId={MessageId}</span>
                    </div>
                    <button class="copy-url-btn" onclick="copySnippet('url_status')">
                        <i class="far fa-copy"></i> Copy
                    </button>
                </div>
                <p class="text-muted small"><strong>Alternate alias:</strong> <code>https://sms.softcents.com/api/v2/MessageStatus</code></p>
            </div>
        </div>

        <!-- Interactive Sandbox -->
        <div class="sandbox-console" id="sandbox">
            <div class="sandbox-header">
                <div>
                    <h4><i class="fas fa-terminal text-primary me-2"></i>Live Interactive API Sandbox</h4>
                    <p class="text-muted small mb-0">Directly execute real-time <code>/api/v2/SendSMS</code> or <code>/api/v2/Balance</code> calls from your browser.</p>
                </div>
                <span class="badge bg-primary bg-opacity-10 text-primary border border-primary px-3 py-2 fw-bold">Live Production Tester</span>
            </div>

            <div class="row g-3">
                <div class="col-md-3">
                    <label class="form-label small fw-bold text-secondary">ClientId:</label>
                    <input type="text" id="sb_client_id" class="form-control font-monospace" placeholder="000470" value="000470">
                </div>
                <div class="col-md-5">
                    <label class="form-label small fw-bold text-secondary">ApiKey (Client Secret):</label>
                    <input type="text" id="sb_api_key" class="form-control font-monospace" value="YOUR_API_KEY">
                </div>
                <div class="col-md-4">
                    <label class="form-label small fw-bold text-secondary">SenderId:</label>
                    <input type="text" id="sb_sender_id" class="form-control font-monospace" placeholder="017XXXXXXXX" value="017XXXXXXXX">
                </div>
                <div class="col-md-4">
                    <label class="form-label small fw-bold text-secondary">Recipient Number (01XXXXXXXXX):</label>
                    <input type="text" id="sb_mobile" class="form-control font-monospace" placeholder="01712345678">
                </div>
                <div class="col-md-8">
                    <label class="form-label small fw-bold text-secondary">Message Content:</label>
                    <input type="text" id="sb_message" class="form-control" value="Testing Softcents SMSPanel Compatibility API!">
                </div>
                <div class="col-12 d-flex gap-2 flex-wrap pt-2">
                    <button type="button" class="btn btn-primary fw-bold px-4" onclick="runSandboxTest('send')">
                        <i class="fas fa-paper-plane me-1"></i> Send Test SMS (/api/v2/SendSMS)
                    </button>
                    <button type="button" class="btn btn-outline-success fw-bold px-4" onclick="runSandboxTest('balance')">
                        <i class="fas fa-wallet me-1"></i> Check Balance (/api/v2/Balance)
                    </button>
                </div>
                <div class="col-12 mt-3">
                    <label class="form-label small fw-bold text-secondary">Live API Response Console:</label>
                    <div class="code-window m-0">
                        <div class="code-window-top">
                            <div class="code-dots"><span class="code-dot dot-r"></span><span class="code-dot dot-y"></span><span class="code-dot dot-g"></span></div>
                            <span class="code-title" id="sb_status_badge">Console Ready</span>
                        </div>
                        <pre><code id="sb_console_output" class="text-info">// Click one of the buttons above to test live execution...</code></pre>
                    </div>
                </div>
            </div>
        </div>

        <!-- WordPress Plugin Download Section -->
        <div class="mt-4 p-4 rounded-4 shadow-sm" id="plugin-download" style="background: linear-gradient(135deg, #f0fdf4 0%, #ecfeff 100%); border: 1px solid #a7f3d0;">
            <div class="row align-items-center">
                <div class="col-lg-8">
                    <div class="d-flex align-items-center gap-2 mb-2">
                        <span class="badge bg-success text-white fw-bold">WordPress &amp; WooCommerce</span>
                        <span class="badge bg-light text-dark border">v2.1.0 Drop-In</span>
                    </div>
                    <h4 class="fw-bold text-dark mb-1">Softcents SMSPanel WordPress Compatibility Bridge</h4>
                    <p class="text-secondary small mb-0">
                        Automatically intercept and rewrite outgoing requests targeting <code>smspanel.softcents.com</code> directly to <code>sms.softcents.com</code> with automated WooCommerce order SMS notifications.
                    </p>
                </div>
                <div class="col-lg-4 text-lg-end mt-3 mt-lg-0">
                    <a href="{{ route('public.modules.download', 'smspanel') }}" class="btn btn-success fw-bold px-4 py-2">
                        <i class="fas fa-download me-1"></i> Download Plugin (.zip)
                    </a>
                </div>
            </div>
        </div>

    </div>
</main>

<!-- Floating Back to Top Button -->
<button class="doc-back-to-top" id="docBackToTop" title="Back to top" onclick="window.scrollTo({top: 0, behavior: 'smooth'})">
    <i class="fas fa-chevron-up"></i>
</button>
@endsection

@push('js')
<script>
function copySnippet(id) {
    var elem = document.getElementById(id);
    if (!elem) return;
    var text = elem.innerText || elem.textContent;
    navigator.clipboard.writeText(text).then(function() {
        showCopyToast('Copied to clipboard!');
    }).catch(function() {
        var ta = document.createElement('textarea');
        ta.value = text;
        document.body.appendChild(ta);
        ta.select();
        document.execCommand('copy');
        document.body.removeChild(ta);
        showCopyToast('Copied to clipboard!');
    });
}

function showCopyToast(msg) {
    var toast = document.createElement('div');
    toast.textContent = msg;
    toast.style.position = 'fixed';
    toast.style.bottom = '80px';
    toast.style.right = '28px';
    toast.style.background = '#0f172a';
    toast.style.color = '#38bdf8';
    toast.style.padding = '10px 18px';
    toast.style.borderRadius = '8px';
    toast.style.boxShadow = '0 10px 25px rgba(0,0,0,0.3)';
    toast.style.zIndex = '9999';
    toast.style.fontSize = '13px';
    toast.style.fontWeight = '600';
    document.body.appendChild(toast);
    setTimeout(function() {
        toast.style.transition = 'opacity 0.4s';
        toast.style.opacity = '0';
        setTimeout(function() { toast.remove(); }, 400);
    }, 1800);
}

function runSandboxTest(type) {
    var out = document.getElementById('sb_console_output');
    var badge = document.getElementById('sb_status_badge');
    var clientId = document.getElementById('sb_client_id').value;
    var apiKey = document.getElementById('sb_api_key').value;
    var senderId = document.getElementById('sb_sender_id').value;
    var mobile = document.getElementById('sb_mobile').value;
    var message = document.getElementById('sb_message').value;

    badge.innerText = 'Calling API...';
    out.innerText = 'Processing request to Softcents SMSPanel Gateway...';

    if (type === 'balance') {
        var url = '/api/v2/Balance?ClientId=' + encodeURIComponent(clientId) + '&ApiKey=' + encodeURIComponent(apiKey);
        fetch(url)
            .then(res => res.json())
            .then(data => {
                badge.innerText = 'HTTP 200 OK';
                out.innerText = JSON.stringify(data, null, 2);
            })
            .catch(err => {
                badge.innerText = 'Error';
                out.innerText = 'Error: ' + err.message;
            });
    } else {
        var url = '/api/v2/SendSMS';
        var fd = new FormData();
        fd.append('ClientId', clientId);
        fd.append('ApiKey', apiKey);
        fd.append('SenderId', senderId);
        fd.append('MobileNumbers', mobile);
        fd.append('Message', message);
        fd.append('Is_Unicode', 'true');

        fetch(url, { method: 'POST', body: fd })
            .then(res => res.json())
            .then(data => {
                badge.innerText = 'HTTP 200 OK';
                out.innerText = JSON.stringify(data, null, 2);
            })
            .catch(err => {
                badge.innerText = 'Error';
                out.innerText = 'Error: ' + err.message;
            });
    }
}

// Back to Top Visibility
window.addEventListener('scroll', function() {
    var btn = document.getElementById('docBackToTop');
    if (btn) {
        if (window.scrollY > 300) {
            btn.style.display = 'flex';
        } else {
            btn.style.display = 'none';
        }
    }
});
</script>
@endpush
