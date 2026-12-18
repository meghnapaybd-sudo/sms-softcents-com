@extends('layouts.web.master')

@php
    $isAuth = auth()->check();
    $currUser = $isAuth ? auth()->user() : null;
    $clientId = $isAuth ? ($currUser->client_id ?? 'sc_live_demo_client_id') : 'sc_live_demo_client_id';
    $clientSecret = $isAuth ? ($currUser->client_secret ?? '••••••••••••••••••••••••••••••••') : '••••••••••••••••••••••••••••••••';
    $userBalanceFormatted = $isAuth ? currency_format($currUser->balance) : '$50.00 / ৳500.00';
@endphp

@section('title', 'REST API Reference & Developer Documentation | Softcents SMS')

@push('css')
<style>
    /* Clean, Modern Docs Design System (Stripe / GitBook style) */
    :root {
        --docs-bg: #f8fafc;
        --docs-surface: #ffffff;
        --docs-border: #e2e8f0;
        --docs-border-focus: #3b82f6;
        --docs-text-dark: #0f172a;
        --docs-text-muted: #64748b;
        --docs-primary: #0948b3;
        --docs-primary-hover: #073a91;
        --docs-code-bg: #0f172a;
    }

    body {
        background-color: var(--docs-bg);
    }

    /* Clean Hero Banner */
    .docs-hero {
        background: linear-gradient(135deg, #0948b3 0%, #08337a 100%);
        color: #ffffff;
        padding: 40px 0 35px 0;
        border-bottom: 1px solid rgba(255, 255, 255, 0.1);
    }
    .docs-hero-badge {
        display: inline-flex;
        align-items: center;
        gap: 6px;
        background: rgba(255, 255, 255, 0.15);
        color: #ffffff;
        padding: 4px 12px;
        border-radius: 9999px;
        font-size: 12px;
        font-weight: 600;
        letter-spacing: 0.3px;
        margin-bottom: 12px;
    }
    .docs-hero h1 {
        font-size: 2.2rem;
        font-weight: 700;
        color: #ffffff;
        letter-spacing: -0.5px;
        margin-bottom: 10px;
    }
    .docs-hero p.lead {
        font-size: 1.05rem;
        color: rgba(255, 255, 255, 0.9);
        line-height: 1.6;
        max-width: 820px;
        margin-bottom: 20px;
    }
    .docs-base-url-bar {
        background: rgba(15, 23, 42, 0.6);
        border: 1px solid rgba(255, 255, 255, 0.15);
        border-radius: 8px;
        padding: 8px 14px;
        display: inline-flex;
        align-items: center;
        gap: 12px;
        font-family: monospace;
        font-size: 13px;
    }

    /* Sticky Sidebar Navigation */
    .docs-sidebar-sticky {
        position: sticky;
        top: 85px;
        max-height: calc(100vh - 100px);
        overflow-y: auto;
        padding-right: 6px;
    }
    .docs-sidebar-card {
        background: var(--docs-surface);
        border: 1px solid var(--docs-border);
        border-radius: 12px;
        padding: 16px;
    }
    .doc-nav-title {
        display: block;
        font-size: 11px;
        font-weight: 700;
        color: #94a3b8;
        letter-spacing: 0.8px;
        text-transform: uppercase;
        margin: 14px 0 6px 8px;
    }
    .doc-nav-link {
        display: flex;
        align-items: center;
        padding: 7px 12px;
        color: #475569;
        font-size: 13.5px;
        font-weight: 500;
        border-radius: 6px;
        text-decoration: none;
        transition: all 0.15s ease-in-out;
        margin-bottom: 2px;
    }
    .doc-nav-link:hover {
        color: #0948b3;
        background: #f1f5f9;
    }
    .doc-nav-link.active {
        color: #0948b3;
        background: #eff6ff;
        font-weight: 600;
        border-left: 3px solid #0948b3;
        padding-left: 9px;
    }
    .badge-method {
        font-size: 10px;
        font-weight: 700;
        padding: 2px 6px;
        border-radius: 4px;
        font-family: monospace;
        line-height: 1;
    }
    .badge-method.post { background: #dcfce7; color: #166534; }
    .badge-method.get { background: #e0f2fe; color: #0369a1; }

    /* Content Cards */
    .doc-card {
        background: var(--docs-surface);
        border: 1px solid var(--docs-border);
        border-radius: 12px;
        padding: 28px;
        margin-bottom: 28px;
        box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
        scroll-margin-top: 90px;
    }
    .doc-card-header {
        border-bottom: 1px solid var(--docs-border);
        padding-bottom: 16px;
        margin-bottom: 20px;
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        flex-wrap: wrap;
        gap: 12px;
    }
    .doc-card-title {
        font-size: 1.35rem;
        font-weight: 700;
        color: var(--docs-text-dark);
        margin: 0;
        display: flex;
        align-items: center;
        gap: 10px;
    }
    .doc-card-subtitle {
        color: var(--docs-text-muted);
        font-size: 0.95rem;
        margin-top: 4px;
        margin-bottom: 0;
    }

    /* Endpoint URL Banner */
    .endpoint-badge-bar {
        background: #f8fafc;
        border: 1px solid #e2e8f0;
        border-radius: 8px;
        padding: 10px 14px;
        display: flex;
        align-items: center;
        gap: 10px;
        margin-bottom: 20px;
        flex-wrap: wrap;
    }
    .endpoint-url {
        font-family: monospace;
        font-size: 13.5px;
        font-weight: 600;
        color: #0f172a;
    }

    /* Tables */
    .docs-table {
        width: 100%;
        margin-bottom: 1rem;
        vertical-align: middle;
        border-collapse: collapse;
    }
    .docs-table thead th {
        background: #f8fafc;
        color: #475569;
        font-size: 11.5px;
        font-weight: 700;
        text-transform: uppercase;
        letter-spacing: 0.5px;
        padding: 10px 14px;
        border-bottom: 1px solid #e2e8f0;
    }
    .docs-table tbody td {
        padding: 12px 14px;
        border-bottom: 1px solid #f1f5f9;
        font-size: 13.5px;
    }
    .docs-table tbody tr:hover {
        background-color: #f8fafc;
    }

    /* Code Snippet Box */
    .code-box-container {
        background: var(--docs-code-bg);
        border-radius: 10px;
        overflow: hidden;
        margin-bottom: 20px;
    }
    .code-box-header {
        background: rgba(255, 255, 255, 0.05);
        border-bottom: 1px solid rgba(255, 255, 255, 0.1);
        padding: 8px 14px;
        display: flex;
        justify-content: space-between;
        align-items: center;
    }
    .code-box-tabs .nav-link {
        color: #94a3b8;
        font-size: 12.5px;
        padding: 4px 10px;
        border: none;
        border-radius: 5px;
        font-weight: 500;
    }
    .code-box-tabs .nav-link.active {
        background: rgba(255, 255, 255, 0.15);
        color: #ffffff;
    }
    .code-box-body pre {
        margin: 0;
        padding: 16px;
        color: #e2e8f0;
        font-family: monospace;
        font-size: 12.5px;
        line-height: 1.55;
        overflow-x: auto;
    }
    .copy-code-btn {
        background: rgba(255, 255, 255, 0.1);
        border: none;
        color: #ffffff;
        font-size: 12px;
        padding: 4px 10px;
        border-radius: 5px;
        cursor: pointer;
        transition: background 0.15s;
    }
    .copy-code-btn:hover {
        background: rgba(255, 255, 255, 0.2);
    }

    /* Tabs for Integrations & SDKs */
    .integrations-nav-tabs {
        border-bottom: 2px solid #e2e8f0;
        margin-bottom: 20px;
        gap: 6px;
    }
    .integrations-nav-tabs .nav-link {
        border: none;
        border-bottom: 2px solid transparent;
        margin-bottom: -2px;
        color: #64748b;
        font-weight: 600;
        font-size: 14px;
        padding: 10px 16px;
        border-radius: 0;
        transition: all 0.2s;
    }
    .integrations-nav-tabs .nav-link:hover {
        color: #0948b3;
    }
    .integrations-nav-tabs .nav-link.active {
        color: #0948b3;
        border-bottom-color: #0948b3;
        background: transparent;
    }

    /* Clean Integration & SDK Cards */
    .plugin-mini-card {
        background: #ffffff;
        border: 1px solid #e2e8f0;
        border-radius: 10px;
        padding: 16px;
        display: flex;
        flex-direction: column;
        justify-content: space-between;
        height: 100%;
        transition: transform 0.15s, box-shadow 0.15s;
    }
    .plugin-mini-card:hover {
        transform: translateY(-2px);
        box-shadow: 0 8px 18px rgba(0,0,0,0.06);
        border-color: #cbd5e1;
    }
    .plugin-icon-wrap {
        width: 44px;
        height: 44px;
        border-radius: 8px;
        background: #f8fafc;
        border: 1px solid #e2e8f0;
        display: flex;
        align-items: center;
        justify-content: center;
        margin-bottom: 12px;
    }

    /* Back to top button */
    .docs-back-top {
        position: fixed;
        bottom: 24px;
        right: 24px;
        width: 42px;
        height: 42px;
        border-radius: 50%;
        background: #0948b3;
        color: #ffffff;
        border: none;
        box-shadow: 0 4px 12px rgba(9, 72, 179, 0.4);
        display: none;
        align-items: center;
        justify-content: center;
        font-size: 16px;
        z-index: 1040;
        cursor: pointer;
        transition: transform 0.2s;
    }
    .docs-back-top:hover {
        transform: translateY(-3px);
        color: #ffffff;
    }
</style>
@endpush

@section('main_content')

{{-- Clean Header Banner --}}
<section class="docs-hero">
    <div class="container-fluid container-xl">
        <div class="row align-items-center">
            <div class="col-lg-8">
                <span class="docs-hero-badge">
                    <i class="fas fa-shield-halved"></i> Softcents Developer Hub • REST API v1.0
                </span>
                <h1>REST API Reference &amp; Developer Documentation</h1>
                <p class="lead">
                    Ultra-fast SMS gateway API designed for developers. Send single and bulk SMS, inspect real-time delivery reports, retrieve balance, configure webhooks, and integrate drop-in CRM modules.
                </p>
                <div class="d-flex flex-wrap align-items-center gap-3">
                    <div class="docs-base-url-bar">
                        <span class="text-white-50">Base URL:</span>
                        <code class="text-info fw-bold">{{ url('/api/v1') }}</code>
                        <button class="btn btn-sm btn-outline-light py-0 px-2 border-0" onclick="navigator.clipboard.writeText('{{ url('/api/v1') }}'); alert('Base URL copied!');" title="Copy Base URL">
                            <i class="fas fa-copy"></i>
                        </button>
                    </div>
                    <span class="badge bg-success bg-opacity-25 text-success border border-success border-opacity-50 px-3 py-2">
                        <i class="fas fa-circle-check me-1"></i> 99.98% Gateway Uptime
                    </span>
                    @if($isAuth)
                        <span class="badge bg-info bg-opacity-25 text-info border border-info border-opacity-50 px-3 py-2 font-monospace">
                            <i class="fas fa-wallet me-1"></i> {{ $userBalanceFormatted }}
                        </span>
                    @endif
                </div>
            </div>
            <div class="col-lg-4 text-lg-end mt-4 mt-lg-0">
                <div class="d-flex flex-column flex-sm-row flex-lg-column gap-2 justify-content-lg-end">
                    <a href="{{ route('swagger.html') }}" target="_blank" class="btn btn-light fw-bold">
                        <i class="fas fa-bolt text-warning me-1"></i> Open Interactive Swagger UI
                    </a>
                    <a href="#playground" class="btn btn-outline-light fw-semibold">
                        <i class="fas fa-terminal me-1"></i> Try Live Playground
                    </a>
                    @if(!$isAuth)
                        <a href="{{ route('register') }}" class="btn btn-warning fw-bold text-dark">
                            <i class="fas fa-rocket me-1"></i> Free Developer Account
                        </a>
                    @endif
                </div>
            </div>
        </div>
    </div>
</section>

{{-- Main Docs 2-Column Container --}}
<div class="container-fluid container-xl py-4">
    {{-- Mobile Table of Contents Button --}}
    <div class="d-lg-none mb-3">
        <button class="btn btn-outline-primary w-100 py-2 d-flex align-items-center justify-content-between shadow-sm bg-white" type="button" data-bs-toggle="offcanvas" data-bs-target="#mobileDocsNav">
            <span><i class="fas fa-bars-staggered me-2"></i><strong>Table of Contents (Jump to section)</strong></span>
            <i class="fas fa-chevron-down"></i>
        </button>
    </div>

    <div class="row g-4">
        {{-- Left Sticky Sidebar (Desktop) --}}
        <div class="col-lg-3 d-none d-lg-block">
            <aside class="docs-sidebar-sticky">
                <div class="docs-sidebar-card shadow-sm">
                    <nav class="doc-nav">
                        <span class="doc-nav-title">GETTING STARTED</span>
                        <a href="#credentials" class="doc-nav-link active"><i class="fas fa-key me-2 text-primary"></i>API Credentials</a>
                        <a href="#headers-auth" class="doc-nav-link"><i class="fas fa-shield-alt me-2 text-secondary"></i>Auth &amp; Headers</a>

                        <span class="doc-nav-title">CORE REST API</span>
                        <a href="#send-sms" class="doc-nav-link"><span class="badge-method post me-2">POST</span>Send SMS</a>
                        <a href="#check-balance" class="doc-nav-link"><span class="badge-method get me-2">GET</span>Check Balance</a>
                        <a href="#response-samples" class="doc-nav-link"><i class="fas fa-file-code me-2 text-info"></i>JSON Payloads</a>

                        <span class="doc-nav-title">EVENTS &amp; WEBHOOKS</span>
                        <a href="#webhooks" class="doc-nav-link"><i class="fas fa-satellite-dish me-2 text-info"></i>Inbound SMS &amp; DLR</a>

                        <span class="doc-nav-title">TESTING CONSOLE</span>
                        <a href="#playground" class="doc-nav-link"><i class="fas fa-terminal me-2 text-success"></i>Live Playground</a>
                        <a href="#response-codes" class="doc-nav-link"><i class="fas fa-list-ol me-2 text-danger"></i>Response Codes</a>

                        <span class="doc-nav-title">LIBRARIES &amp; APPS</span>
                        <a href="#sdks-and-modules" class="doc-nav-link" onclick="switchIntegrationTab('tab-sdk-libs')"><i class="fas fa-code-branch me-2 text-primary"></i>Language SDKs (8)</a>
                        <a href="#sdks-and-modules" class="doc-nav-link" onclick="switchIntegrationTab('tab-ecommerce-modules')"><i class="fas fa-cart-shopping me-2 text-success"></i>E-Commerce &amp; Billing (4)</a>
                        <a href="#sdks-and-modules" class="doc-nav-link" onclick="switchIntegrationTab('tab-crm-modules')"><i class="fas fa-users-gear me-2 text-warning"></i>CRM &amp; ERP (6)</a>
                        <a href="#sdks-and-modules" class="doc-nav-link" onclick="switchIntegrationTab('tab-automation-modules')"><i class="fas fa-bolt me-2 text-info"></i>Automation &amp; Finance (6)</a>
                        <a href="#sdks-and-modules" class="doc-nav-link" onclick="switchIntegrationTab('tab-browser-exts')"><i class="fas fa-puzzle-piece me-2 text-danger"></i>Browser Extensions (4)</a>

                        <span class="doc-nav-title">DEDICATED REPLICAS</span>
                        <a href="{{ route('bulksmsbd.doc') }}" class="doc-nav-link text-warning fw-semibold">
                            <i class="fas fa-exchange-alt me-2"></i>BulkSMSBD Docs <i class="fas fa-arrow-up-right-from-square ms-auto small"></i>
                        </a>
                        <a href="{{ route('smspanel.doc') }}" class="doc-nav-link text-info fw-semibold">
                            <i class="fas fa-server me-2"></i>SMSPanel Docs <i class="fas fa-arrow-up-right-from-square ms-auto small"></i>
                        </a>
                        <a href="{{ route('swagger.html') }}" target="_blank" class="doc-nav-link text-primary fw-semibold">
                            <i class="fas fa-bolt me-2"></i>Swagger UI <i class="fas fa-arrow-up-right-from-square ms-auto small"></i>
                        </a>

                        <span class="doc-nav-title">HELP</span>
                        <a href="#support-section" class="doc-nav-link"><i class="fas fa-headset me-2 text-secondary"></i>Support</a>
                    </nav>
                </div>
            </aside>
        </div>

        {{-- Right Content Area --}}
        <div class="col-lg-9 col-12">

            {{-- 1. API Credentials & Authentication --}}
            <section class="doc-card" id="credentials">
                <div class="doc-card-header">
                    <div>
                        <h2 class="doc-card-title"><i class="fas fa-key text-primary"></i> API Authentication &amp; Keys</h2>
                        <p class="doc-card-subtitle">Authenticate all REST API calls using your unique <code>clientId</code> and <code>clientSecret</code>.</p>
                    </div>
                    @if($isAuth)
                        <span class="badge bg-success bg-opacity-10 text-success border border-success px-3 py-2"><i class="fas fa-circle-check me-1"></i> Live Production Account</span>
                    @else
                        <span class="badge bg-warning bg-opacity-10 text-warning border border-warning px-3 py-2"><i class="fas fa-info-circle me-1"></i> Public Demo Keys</span>
                    @endif
                </div>

                @if(!$isAuth)
                    <div class="alert alert-info py-2 px-3 small d-flex justify-content-between align-items-center flex-wrap gap-2 mb-3 rounded-3">
                        <div>
                            <i class="fas fa-lightbulb text-warning me-1"></i> You are viewing public demo keys. Sign in to your account to view your live production API credentials.
                        </div>
                        <div>
                            <a href="{{ route('login') }}" class="btn btn-primary btn-sm py-1 px-3 fw-bold">Sign In</a>
                            <a href="{{ route('register') }}" class="btn btn-outline-primary btn-sm py-1 px-3 fw-bold ms-1">Register Free</a>
                        </div>
                    </div>
                @endif

                <div class="row g-3 mb-3">
                    <div class="col-md-6">
                        <label class="form-label small fw-bold text-dark mb-1">Your Client ID (<code>clientId</code>)</label>
                        <div class="input-group">
                            <input type="text" class="form-control font-monospace bg-light" id="userClientId" value="{{ $clientId }}" readonly>
                            <button class="btn btn-outline-secondary" type="button" onclick="navigator.clipboard.writeText(document.getElementById('userClientId').value); alert('Client ID copied!');" title="Copy">
                                <i class="fas fa-copy"></i>
                            </button>
                        </div>
                    </div>
                    <div class="col-md-6">
                        <label class="form-label small fw-bold text-dark mb-1">Your Client Secret (<code>clientSecret</code>)</label>
                        <div class="input-group">
                            <input type="password" class="form-control font-monospace bg-light" id="userClientSecret" value="{{ $clientSecret }}" readonly>
                            <button class="btn btn-outline-secondary" type="button" onclick="toggleSecretVisibility()" title="Show/Hide">
                                <i class="fas fa-eye" id="secretEyeIcon"></i>
                            </button>
                            <button class="btn btn-outline-secondary" type="button" onclick="navigator.clipboard.writeText(document.getElementById('userClientSecret').value); alert('Client Secret copied!');" title="Copy">
                                <i class="fas fa-copy"></i>
                            </button>
                        </div>
                    </div>
                </div>

                <div id="headers-auth" class="pt-2">
                    <h6 class="fw-bold text-dark mb-2"><i class="fas fa-shield-alt text-secondary me-1"></i> Required Request Headers</h6>
                    <div class="table-responsive">
                        <table class="docs-table">
                            <thead>
                                <tr>
                                    <th>Header</th>
                                    <th>Value</th>
                                    <th>Requirement</th>
                                    <th>Description</th>
                                </tr>
                            </thead>
                            <tbody>
                                <tr>
                                    <td><code>Accept</code></td>
                                    <td><code>application/json</code></td>
                                    <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger">Required</span></td>
                                    <td>Ensures response is returned as standard JSON.</td>
                                </tr>
                                <tr>
                                    <td><code>Content-Type</code></td>
                                    <td><code>application/json</code></td>
                                    <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger">Required for POST</span></td>
                                    <td>Specifies JSON encoded request payload.</td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                </div>
            </section>

            {{-- 2. Send SMS API Endpoint --}}
            <section class="doc-card" id="send-sms">
                <div class="doc-card-header">
                    <div>
                        <h2 class="doc-card-title"><span class="badge-method post fs-6 me-2">POST</span> Send Single or Bulk SMS</h2>
                        <p class="doc-card-subtitle">Dispatch instant single SMS or bulk messages to comma-separated recipients.</p>
                    </div>
                </div>

                <div class="endpoint-badge-bar">
                    <span class="badge-method post">POST</span>
                    <span class="endpoint-url">{{ url('/api/v1/send-sms') }}</span>
                    <button class="btn btn-sm btn-outline-secondary py-0 px-2 ms-auto" onclick="navigator.clipboard.writeText('{{ url('/api/v1/send-sms') }}'); alert('Endpoint copied!');">
                        <i class="fas fa-copy me-1"></i> Copy URL
                    </button>
                </div>

                {{-- Parameters Matrix Table --}}
                <h6 class="fw-bold text-dark mb-2"><i class="fas fa-sliders text-primary me-1"></i> Request Parameters</h6>
                <div class="table-responsive mb-4">
                    <table class="docs-table">
                        <thead>
                            <tr>
                                <th>Parameter</th>
                                <th>Alias</th>
                                <th>Type</th>
                                <th>Required</th>
                                <th>Description &amp; Example</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong class="text-primary font-monospace">clientId</strong></td>
                                <td><code>account_id</code></td>
                                <td><span class="badge bg-light text-secondary border">String</span></td>
                                <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger">Required</span></td>
                                <td>Your Softcents client ID. <code class="small text-muted">{{ $clientId }}</code></td>
                            </tr>
                            <tr>
                                <td><strong class="text-primary font-monospace">clientSecret</strong></td>
                                <td><code>api_key</code></td>
                                <td><span class="badge bg-light text-secondary border">String</span></td>
                                <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger">Required</span></td>
                                <td>Your secret API key.</td>
                            </tr>
                            <tr>
                                <td><strong class="text-primary font-monospace">senderId</strong></td>
                                <td><code>masking</code></td>
                                <td><span class="badge bg-light text-secondary border">String</span></td>
                                <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger">Required</span></td>
                                <td>Approved Sender ID or Virtual Number. <code class="small text-muted">SOFTCENTS</code></td>
                            </tr>
                            <tr>
                                <td><strong class="text-primary font-monospace">numbers</strong></td>
                                <td><code>mobile</code></td>
                                <td><span class="badge bg-light text-secondary border">String</span></td>
                                <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger">Required</span></td>
                                <td>Recipient mobile number(s). Multiple numbers comma-separated: <code class="small text-muted">8801700000000,8801800000000</code></td>
                            </tr>
                            <tr>
                                <td><strong class="text-primary font-monospace">contents</strong></td>
                                <td><code>message</code></td>
                                <td><span class="badge bg-light text-secondary border">String</span></td>
                                <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger">Required</span></td>
                                <td>Message body (English or Unicode/Bangla).</td>
                            </tr>
                        </tbody>
                    </table>
                </div>

                {{-- Direct GET URL Builder --}}
                <div class="p-3 bg-light rounded border mb-4">
                    <label class="form-label small fw-bold text-dark mb-1"><i class="fas fa-link text-primary me-1"></i> Direct GET URL (Browser 1-Click Test &amp; Automation)</label>
                    <div class="input-group">
                        <input type="text" class="form-control font-monospace text-muted small" value="{{ url('/api/v1/send-sms') }}?clientId={{ $clientId }}&clientSecret={{ $clientSecret }}&senderId=SENDER_ID&numbers=8801700000000&contents=Hello+World" id="directGetUrlInput" readonly>
                        <button class="btn btn-outline-primary" onclick="navigator.clipboard.writeText(document.getElementById('directGetUrlInput').value); alert('Direct GET URL copied!');">
                            <i class="fas fa-copy me-1"></i> Copy URL
                        </button>
                    </div>
                </div>

                {{-- Code Integration Snippets --}}
                <h6 class="fw-bold text-dark mb-2"><i class="fas fa-code text-primary me-1"></i> Code Integration Snippets</h6>
                <div class="code-box-container">
                    <div class="code-box-header">
                        <ul class="nav nav-pills code-box-tabs" role="tablist">
                            <li class="nav-item"><button class="nav-link active" data-bs-toggle="tab" data-bs-target="#tab-curl"><i class="fas fa-terminal me-1"></i> cURL</button></li>
                            <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-php"><i class="fab fa-php me-1"></i> PHP</button></li>
                            <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-python"><i class="fab fa-python me-1"></i> Python</button></li>
                            <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-node"><i class="fab fa-node-js me-1"></i> Node.js</button></li>
                        </ul>
                        <button class="copy-code-btn" onclick="copySnippet(this)">
                            <i class="fas fa-copy me-1"></i> Copy
                        </button>
                    </div>
                    <div class="code-box-body tab-content">
                        <div class="tab-pane fade show active" id="tab-curl">
                            <pre><code>curl -X POST "{{ url('/api/v1/send-sms') }}"   -H "Content-Type: application/json"   -H "Accept: application/json"   -d '{
    "clientId": "{{ $clientId }}",
    "clientSecret": "{{ $clientSecret }}",
    "senderId": "SOFTCENTS",
    "numbers": "8801700000000",
    "contents": "Hello from Softcents SMS API!"
  }'</code></pre>
                        </div>
                        <div class="tab-pane fade" id="tab-php">
                            <pre><code>&lt;?php
$payload = [
    'clientId'     =&gt; '{{ $clientId }}',
    'clientSecret' =&gt; '{{ $clientSecret }}',
    'senderId'     =&gt; 'SOFTCENTS',
    'numbers'      =&gt; '8801700000000',
    'contents'     =&gt; 'Hello from PHP cURL!'
];

$ch = curl_init('{{ url("/api/v1/send-sms") }}');
curl_setopt_array($ch, [
    CURLOPT_POST           =&gt; true,
    CURLOPT_RETURNTRANSFER =&gt; true,
    CURLOPT_HTTPHEADER     =&gt; [
        'Content-Type: application/json',
        'Accept: application/json'
    ],
    CURLOPT_POSTFIELDS     =&gt; json_encode($payload)
]);
$response = curl_exec($ch);
curl_close($ch);
echo $response;</code></pre>
                        </div>
                        <div class="tab-pane fade" id="tab-python">
                            <pre><code>import requests

url = "{{ url('/api/v1/send-sms') }}"
payload = {
    "clientId": "{{ $clientId }}",
    "clientSecret": "{{ $clientSecret }}",
    "senderId": "SOFTCENTS",
    "numbers": "8801700000000",
    "contents": "Hello from Python Requests!"
}
headers = {
    "Content-Type": "application/json",
    "Accept": "application/json"
}

response = requests.post(url, json=payload, headers=headers)
print(response.json())</code></pre>
                        </div>
                        <div class="tab-pane fade" id="tab-node">
                            <pre><code>const axios = require('axios');

axios.post('{{ url("/api/v1/send-sms") }}', {
    clientId: '{{ $clientId }}',
    clientSecret: '{{ $clientSecret }}',
    senderId: 'SOFTCENTS',
    numbers: '8801700000000',
    contents: 'Hello from Node.js Axios!'
}, {
    headers: {
        'Content-Type': 'application/json',
        'Accept': 'application/json'
    }
})
.then(res => console.log(res.data))
.catch(err => console.error(err.response ? err.response.data : err));</code></pre>
                        </div>
                    </div>
                </div>
            </section>

            {{-- 3. Check Balance API Endpoint --}}
            <section class="doc-card" id="check-balance">
                <div class="doc-card-header">
                    <div>
                        <h2 class="doc-card-title"><span class="badge-method get fs-6 me-2">GET</span> Check Account Balance</h2>
                        <p class="doc-card-subtitle">Retrieve your current SMS balance, currency, account status, and expiry details.</p>
                    </div>
                </div>

                <div class="endpoint-badge-bar">
                    <span class="badge-method get">GET</span>
                    <span class="endpoint-url">{{ url('/api/v1/check-balance') }}</span>
                    <button class="btn btn-sm btn-outline-secondary py-0 px-2 ms-auto" onclick="navigator.clipboard.writeText('{{ url('/api/v1/check-balance') }}'); alert('Endpoint copied!');">
                        <i class="fas fa-copy me-1"></i> Copy URL
                    </button>
                </div>

                <div class="row g-3">
                    <div class="col-md-7">
                        <div class="code-box-container mb-0">
                            <div class="code-box-header">
                                <span class="text-white-50 small">Sample Request (cURL)</span>
                                <button class="copy-code-btn" onclick="copySnippet(this)"><i class="fas fa-copy me-1"></i> Copy</button>
                            </div>
                            <div class="code-box-body">
                                <pre><code>curl -X GET "{{ url('/api/v1/check-balance') }}?clientId={{ $clientId }}&clientSecret={{ $clientSecret }}"   -H "Accept: application/json"</code></pre>
                            </div>
                        </div>
                    </div>
                    <div class="col-md-5">
                        <div class="code-box-container mb-0">
                            <div class="code-box-header">
                                <span class="text-white-50 small">Success Response (200 OK)</span>
                            </div>
                            <div class="code-box-body">
                                <pre><code>{
  "status": 200,
  "code": 1000,
  "message": "Balance retrieved successfully.",
  "data": {
    "balance": 2500.00,
    "currency": "BDT",
    "account_status": "ACTIVE"
  }
}</code></pre>
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            {{-- 4. JSON Response Payloads --}}
            <section class="doc-card" id="response-samples">
                <div class="doc-card-header">
                    <div>
                        <h2 class="doc-card-title"><i class="fas fa-file-code text-primary"></i> RFC Standard JSON Response Payloads</h2>
                        <p class="doc-card-subtitle">All responses conform to clean REST standard formatting with HTTP status and inner application codes.</p>
                    </div>
                </div>

                <div class="row g-3">
                    <div class="col-md-6">
                        <label class="small fw-bold text-success mb-1"><i class="fas fa-check-circle me-1"></i> Success Response (Code 1000 - 200 OK)</label>
                        <div class="code-box-container mb-0">
                            <div class="code-box-body">
                                <pre><code>{
  "status": 200,
  "code": 1000,
  "message": "Message sent successfully.",
  "data": {
    "batch_id": "BATCH_67890ABCDEF",
    "total_numbers": 1,
    "successful": 1,
    "failed": 0,
    "charge": 0.40,
    "remaining_balance": 49.60,
    "details": [
      {
        "mobile": "8801700000000",
        "status": "SENT",
        "message_id": "MSG_12345678"
      }
    ]
  }
}</code></pre>
                            </div>
                        </div>
                    </div>
                    <div class="col-md-6">
                        <label class="small fw-bold text-danger mb-1"><i class="fas fa-times-circle me-1"></i> Validation Error (Code 1003 - 422 Unprocessable)</label>
                        <div class="code-box-container mb-0">
                            <div class="code-box-body">
                                <pre><code>{
  "status": 422,
  "code": 1003,
  "error": "VALIDATION_FAILED",
  "message": "The contents field is required.",
  "errors": {
    "contents": [
      "The message body cannot be empty."
    ]
  }
}</code></pre>
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            {{-- 5. Webhooks & Inbound SMS --}}
            <section class="doc-card" id="webhooks">
                <div class="doc-card-header">
                    <div>
                        <h2 class="doc-card-title"><i class="fas fa-satellite-dish text-info"></i> Inbound SMS &amp; Delivery Reports</h2>
                        <p class="doc-card-subtitle">Upstream carriers push incoming messages to a single endpoint, where they are stored against the matching account.</p>
                    </div>
                </div>

                <div class="alert alert-warning py-2 px-3 small mb-3 rounded-3">
                    <i class="fas fa-circle-info me-1"></i>
                    <strong>Please note:</strong> this is an <em>inbound</em> endpoint that carriers call. There is currently no outbound webhook pushing events to your own server, and no delivery-receipt (DLR) push &mdash; pending status is read from the API, not pushed to you.
                </div>

                <div class="endpoint-badge-bar">
                    <span class="badge-method post">POST</span>
                    <span class="endpoint-url">{{ url('/api/v1/incoming-sms') }}</span>
                    <button class="btn btn-sm btn-outline-secondary py-0 px-2 ms-auto" onclick="navigator.clipboard.writeText('{{ url('/api/v1/incoming-sms') }}'); alert('Endpoint copied!');">
                        <i class="fas fa-copy me-1"></i> Copy URL
                    </button>
                </div>

                <h6 class="fw-bold text-dark mb-2"><i class="fas fa-sliders text-primary me-1"></i> Accepted Fields (the first match wins)</h6>
                <div class="table-responsive mb-4">
                    <table class="docs-table">
                        <thead>
                            <tr>
                                <th>Meaning</th>
                                <th>Accepted field names</th>
                                <th>Required</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td>Sending number</td>
                                <td><code>sender</code>, <code>from</code>, <code>senderid</code>, <code>source</code>, <code>mobile</code>, <code>phone</code></td>
                                <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger">Yes</span></td>
                            </tr>
                            <tr>
                                <td>Your virtual number</td>
                                <td><code>receiver</code>, <code>to</code>, <code>destaddr</code>, <code>msisdn</code>, <code>destination</code></td>
                                <td><span class="badge bg-secondary bg-opacity-10 text-secondary border border-secondary">No</span></td>
                            </tr>
                            <tr>
                                <td>Message text</td>
                                <td><code>message</code>, <code>msg</code>, <code>text</code>, <code>body</code>, <code>msgdata</code></td>
                                <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger">Yes</span></td>
                            </tr>
                            <tr>
                                <td>Carrier message ID</td>
                                <td><code>messageid</code>, <code>id</code>, <code>msg_id</code>, <code>sms_id</code></td>
                                <td><span class="badge bg-secondary bg-opacity-10 text-secondary border border-secondary">No</span></td>
                            </tr>
                            <tr>
                                <td>Carrier name</td>
                                <td><code>gateway</code> (defaults to <code>anbernet</code>)</td>
                                <td><span class="badge bg-secondary bg-opacity-10 text-secondary border border-secondary">No</span></td>
                            </tr>
                        </tbody>
                    </table>
                </div>

                <div class="row g-3">
                    <div class="col-md-6">
                        <label class="small fw-bold text-dark mb-1">Example payload from a carrier</label>
                        <div class="code-box-container mb-0">
                            <div class="code-box-body">
                                <pre><code>{
  "sender": "8801700000000",
  "receiver": "8809639189627",
  "message": "STOP 1234",
  "messageid": "ANB-77412",
  "gateway": "anbernet"
}</code></pre>
                            </div>
                        </div>
                    </div>
                    <div class="col-md-6">
                        <label class="small fw-bold text-dark mb-1">Example response</label>
                        <div class="code-box-container mb-0">
                            <div class="code-box-body">
                                <pre><code>{
  "status": "success",
  "message": "Incoming SMS stored successfully",
  "data": {
    "id": 4821,
    "sender": "8801700000000",
    "receiver": "8809639189627",
    "user_id": 37
  }
}</code></pre>
                            </div>
                        </div>
                    </div>
                </div>

                <div class="alert alert-light border py-2 px-3 small mt-3 mb-0 rounded-3">
                    <i class="fas fa-lock text-secondary me-1"></i>
                    This endpoint requires <strong>no credentials</strong> and is called by carriers, not by your application. Messages are matched to an account by the virtual number (<code>receiver</code>). If <code>sender</code> or the text is missing the endpoint replies <code>400</code>.
                </div>
            </section>

            {{-- 6. Interactive Live API Playground --}}
            <section class="doc-card" id="playground">
                <div class="doc-card-header">
                    <div>
                        <h2 class="doc-card-title"><i class="fas fa-terminal text-success"></i> Interactive Live API Playground</h2>
                        <p class="doc-card-subtitle">Test live endpoints and inspect actual JSON responses in real time directly from your browser.</p>
                    </div>
                </div>

                <div class="row g-3">
                    <div class="col-lg-6">
                        <form id="playgroundForm" onsubmit="event.preventDefault(); runPlaygroundTest();">
                            <div class="mb-2">
                                <label class="form-label small fw-bold text-dark mb-1">Sender ID (Masking)</label>
                                <input type="text" class="form-control form-control-sm" id="pgSenderId" value="SOFTCENTS" required>
                            </div>
                            <div class="mb-2">
                                <label class="form-label small fw-bold text-dark mb-1">Recipient Mobile Number(s)</label>
                                <input type="text" class="form-control form-control-sm" id="pgNumbers" placeholder="8801XXXXXXXXX" value="8801700000000" required>
                            </div>
                            <div class="mb-3">
                                <label class="form-label small fw-bold text-dark mb-1">Message Content</label>
                                <textarea class="form-control form-control-sm" id="pgContents" rows="3" required>Test SMS message from Softcents API Playground.</textarea>
                            </div>
                            <div class="d-flex gap-2">
                                <button type="button" class="btn btn-primary btn-sm px-3" id="pgSendBtn" onclick="runPlaygroundTest()">
                                    <i class="fas fa-paper-plane me-1"></i> Send Live Request
                                </button>
                                <button type="button" class="btn btn-outline-secondary btn-sm" onclick="checkBalancePlayground()">
                                    <i class="fas fa-wallet me-1"></i> Check Balance
                                </button>
                            </div>
                        </form>
                    </div>
                    <div class="col-lg-6">
                        <div class="code-box-container h-100 d-flex flex-column mb-0">
                            <div class="code-box-header">
                                <span class="text-white-50 small">Live Response Console</span>
                                <span class="badge bg-secondary font-monospace" id="pgStatusBadge">IDLE</span>
                            </div>
                            <div class="code-box-body flex-grow-1">
                                <pre><code id="pgResponseText">// Click 'Send Live Request' or 'Check Balance' to execute API test.</code></pre>
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            {{-- 7. Response Codes & Status Directory --}}
            <section class="doc-card" id="response-codes">
                <div class="doc-card-header">
                    <div>
                        <h2 class="doc-card-title"><i class="fas fa-list-ol text-danger"></i> API Status &amp; Error Codes Directory</h2>
                        <p class="doc-card-subtitle">Standard HTTP status codes and application error identifiers returned by the Softcents API.</p>
                    </div>
                </div>

                <div class="table-responsive">
                    <table class="docs-table">
                        <thead>
                            <tr>
                                <th>Code</th>
                                <th>HTTP Status</th>
                                <th>String Identifier</th>
                                <th>Description</th>
                                <th>Recommended Action</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><span class="badge bg-success bg-opacity-10 text-success border border-success fw-bold">1000</span></td>
                                <td><code>200 OK</code></td>
                                <td><code class="text-success fw-bold">SUCCESS</code></td>
                                <td>SMS accepted or balance retrieved successfully.</td>
                                <td>None (Successful execution).</td>
                            </tr>
                            <tr>
                                <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger fw-bold">1001</span></td>
                                <td><code>401 Unauthorized</code></td>
                                <td><code class="text-danger fw-bold">AUTH_FAILED</code></td>
                                <td>Invalid or missing <code>clientId</code> or <code>clientSecret</code>.</td>
                                <td>Verify your API credentials in dashboard.</td>
                            </tr>
                            <tr>
                                <td><span class="badge bg-danger bg-opacity-10 text-danger border border-danger fw-bold">1002</span></td>
                                <td><code>403 Forbidden</code></td>
                                <td><code class="text-danger fw-bold">IP_NOT_WHITELISTED</code></td>
                                <td>Originating IP is not in your allowed whitelist. The same code is also returned as <code>ACCOUNT_SUSPENDED</code> or <code>API_DISABLED</code>.</td>
                                <td>Add the calling server IP in Security Settings.</td>
                            </tr>
                            <tr>
                                <td><span class="badge bg-warning bg-opacity-10 text-warning border border-warning fw-bold">1003</span></td>
                                <td><code>422 Unprocessable</code></td>
                                <td><code class="text-warning fw-bold">VALIDATION_ERROR</code></td>
                                <td>Missing required field or empty message contents.</td>
                                <td>Check all required fields in request payload.</td>
                            </tr>
                            <tr>
                                <td><span class="badge bg-warning bg-opacity-10 text-warning border border-warning fw-bold">1004</span></td>
                                <td><code>404 Not Found</code></td>
                                <td><code class="text-warning fw-bold">SENDER_ID_NOT_FOUND</code></td>
                                <td>The Sender ID is not approved for this account, or not assigned to it.</td>
                                <td>Use an approved Sender ID listed in your dashboard.</td>
                            </tr>
                            <tr>
                                <td><span class="badge bg-warning bg-opacity-10 text-warning border border-warning fw-bold">1006</span></td>
                                <td><code>400 Bad Request</code></td>
                                <td><code class="text-warning fw-bold">INVALID_PHONE_NUMBER</code></td>
                                <td>No usable recipient number was supplied, or the number format was rejected.</td>
                                <td>Use international format (e.g. 8801700000000), comma-separated.</td>
                            </tr>
                            <tr>
                                <td><span class="badge bg-warning bg-opacity-10 text-warning border border-warning fw-bold">1007</span></td>
                                <td><code>503 Unavailable</code></td>
                                <td><code class="text-warning fw-bold">GATEWAY_UNAVAILABLE</code></td>
                                <td>The SMS gateway linked to the chosen Sender ID is disabled or unreachable.</td>
                                <td>Retry later, or contact support if it persists.</td>
                            </tr>
                            <tr>
                                <td><span class="badge bg-warning bg-opacity-10 text-warning border border-warning fw-bold">1005</span></td>
                                <td><code>402 Payment Required</code></td>
                                <td><code class="text-warning fw-bold">INSUFFICIENT_BALANCE</code></td>
                                <td>Account balance is insufficient for requested SMS batch.</td>
                                <td>Recharge credits in client dashboard.</td>
                            </tr>
                            <tr>
                                <td><span class="badge bg-secondary bg-opacity-10 text-secondary border border-secondary fw-bold">1008</span></td>
                                <td><code>500 Server Error</code></td>
                                <td><code class="text-secondary fw-bold">SYSTEM_ERROR</code></td>
                                <td>Unexpected server-side failure while processing the request.</td>
                                <td>Retry with exponential backoff; contact support with the response body if it persists.</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </section>

            {{-- 8. SDKs & Integrations Section (CLEAN TABBED DESIGN) --}}
            <section class="doc-card" id="sdks-and-modules">
                <div class="doc-card-header">
                    <div>
                        <h2 class="doc-card-title"><i class="fas fa-cubes text-primary"></i> SDKs, Plugins &amp; Integrations</h2>
                        <p class="doc-card-subtitle">Official programming language client libraries and drop-in extensions for popular platforms.</p>
                    </div>
                </div>

                {{-- Clean Category Tabs --}}
                <ul class="nav nav-tabs integrations-nav-tabs" id="integrationTabs" role="tablist">
                    <li class="nav-item">
                        <button class="nav-link active" data-bs-toggle="tab" data-bs-target="#tab-sdk-libs">
                            <i class="fas fa-code-branch me-1"></i> Official SDKs (8)
                        </button>
                    </li>
                    <li class="nav-item">
                        <button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-ecommerce-modules">
                            <i class="fas fa-cart-shopping me-1"></i> E-Commerce &amp; Billing (4)
                        </button>
                    </li>
                    <li class="nav-item">
                        <button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-crm-modules">
                            <i class="fas fa-users-gear me-1"></i> CRM &amp; ERP (6)
                        </button>
                    </li>
                    <li class="nav-item">
                        <button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-automation-modules">
                            <i class="fas fa-bolt me-1"></i> Automation &amp; Finance (6)
                        </button>
                    </li>
                    <li class="nav-item">
                        <button class="nav-link" data-bs-toggle="tab" data-bs-target="#tab-browser-exts">
                            <i class="fas fa-puzzle-piece me-1"></i> Browser Extensions (4)
                        </button>
                    </li>
                </ul>

                <div class="tab-content pt-2">
                    {{-- Tab 1: Official SDKs (8) --}}
                    <div class="tab-pane fade show active" id="tab-sdk-libs">
                        <div class="row g-3">
                            {{-- PHP --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/php.svg') }}" width="28" height="28" alt="PHP">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">PHP SDK</h6>
                                        <p class="text-muted small mb-2">Zero dependencies, standard autoloader client.</p>
                                    </div>
                                    <a href="{{ route('users.sdks.download', 'php') }}" class="btn btn-outline-primary btn-sm w-100 fw-bold">
                                        <i class="fas fa-download me-1"></i> Download SDK
                                    </a>
                                </div>
                            </div>

                            {{-- Laravel --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/laravel.svg') }}" width="28" height="28" alt="Laravel">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Laravel Package</h6>
                                        <p class="text-muted small mb-2">ServiceProvider, Facade &amp; queue notification driver.</p>
                                    </div>
                                    <a href="{{ route('users.sdks.download', 'laravel') }}" class="btn btn-outline-danger btn-sm w-100 fw-bold">
                                        <i class="fas fa-download me-1"></i> Download SDK
                                    </a>
                                </div>
                            </div>

                            {{-- Node.js --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/nodejs.svg') }}" width="28" height="28" alt="Node.js">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Node.js SDK</h6>
                                        <p class="text-muted small mb-2">Async/Await with full TypeScript types.</p>
                                    </div>
                                    <a href="{{ route('users.sdks.download', 'nodejs') }}" class="btn btn-outline-success btn-sm w-100 fw-bold">
                                        <i class="fas fa-download me-1"></i> Download SDK
                                    </a>
                                </div>
                            </div>

                            {{-- Python --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/python.svg') }}" width="28" height="28" alt="Python">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Python SDK</h6>
                                        <p class="text-muted small mb-2">Python 3.7+ typed client for Django &amp; Flask.</p>
                                    </div>
                                    <a href="{{ route('users.sdks.download', 'python') }}" class="btn btn-outline-info btn-sm w-100 fw-bold">
                                        <i class="fas fa-download me-1"></i> Download SDK
                                    </a>
                                </div>
                            </div>

                            {{-- Go --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/go.svg') }}" width="28" height="28" alt="Go">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Go (Golang) SDK</h6>
                                        <p class="text-muted small mb-2">Thread-safe standard net/http client.</p>
                                    </div>
                                    <a href="{{ route('users.sdks.download', 'go') }}" class="btn btn-outline-secondary btn-sm w-100 fw-bold">
                                        <i class="fas fa-download me-1"></i> Download SDK
                                    </a>
                                </div>
                            </div>

                            {{-- Java --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/java.svg') }}" width="28" height="28" alt="Java">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Java SDK</h6>
                                        <p class="text-muted small mb-2">Java 8, 11, 17, 21+ Maven pom.xml ready.</p>
                                    </div>
                                    <a href="{{ route('users.sdks.download', 'java') }}" class="btn btn-outline-warning btn-sm w-100 fw-bold">
                                        <i class="fas fa-download me-1"></i> Download SDK
                                    </a>
                                </div>
                            </div>

                            {{-- .NET --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/dotnet.svg') }}" width="28" height="28" alt=".NET">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">.NET / C# SDK</h6>
                                        <p class="text-muted small mb-2">C# client for .NET 6/7/8/9 &amp; Core.</p>
                                    </div>
                                    <a href="{{ route('users.sdks.download', 'dotnet') }}" class="btn btn-outline-primary btn-sm w-100 fw-bold">
                                        <i class="fas fa-download me-1"></i> Download SDK
                                    </a>
                                </div>
                            </div>

                            {{-- Ruby --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/ruby.svg') }}" width="28" height="28" alt="Ruby">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Ruby SDK</h6>
                                        <p class="text-muted small mb-2">Ruby Gem for Rails, Sinatra &amp; scripts.</p>
                                    </div>
                                    <a href="{{ route('users.sdks.download', 'ruby') }}" class="btn btn-outline-danger btn-sm w-100 fw-bold">
                                        <i class="fas fa-download me-1"></i> Download SDK
                                    </a>
                                </div>
                            </div>
                        </div>
                    </div>

                    {{-- Tab 2: E-Commerce & Billing (4) --}}
                    <div class="tab-pane fade" id="tab-ecommerce-modules">
                        <div class="row g-3">
                            {{-- WordPress --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/wordpress.svg') }}" width="28" height="28" alt="WordPress">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">WordPress / WooCommerce</h6>
                                        <p class="text-muted small mb-2">Auto SMS on orders, OTP &amp; customer signups.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'wordpress') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Plugin</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#wpGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- WHMCS --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/whmcs.svg') }}" width="28" height="28" alt="WHMCS">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">WHMCS Addon</h6>
                                        <p class="text-muted small mb-2">Invoice, payment &amp; ticket alerts for web hosts.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'whmcs') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Addon</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#whmcsGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- WHMCS Provisioning (Server Module) --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/whmcs.svg') }}" width="28" height="28" alt="WHMCS Provisioning">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">WHMCS Provisioning</h6>
                                        <p class="text-muted small mb-2">Sell SMS plans, sender IDs &amp; credits via WHMCS.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'whmcs-provisioning') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Module</a>
                                    </div>
                                </div>
                            </div>

                            {{-- Shopify --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/shopify.svg') }}" width="28" height="28" alt="Shopify">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Shopify Connector</h6>
                                        <p class="text-muted small mb-2">Instant webhook alerts for order creation &amp; shipping.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'shopify') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Connector</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#shopifyGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- Google Sheets --}}
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/googlesheets.svg') }}" width="28" height="28" alt="Google Sheets">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Google Sheets</h6>
                                        <p class="text-muted small mb-2">Send bulk SMS directly from spreadsheet columns.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'googlesheets') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Script</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#sheetsGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                    {{-- Tab 3: CRM & ERP (6) --}}
                    <div class="tab-pane fade" id="tab-crm-modules">
                        <div class="row g-3">
                            {{-- Perfex CRM --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/perfex.svg') }}" width="28" height="28" alt="Perfex">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Perfex CRM Module</h6>
                                        <p class="text-muted small mb-2">Native SMS Gateway for Perfex Settings &gt; SMS architecture.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'perfex') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Module</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#perfexGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- Rise CRM --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/rise.svg') }}" width="28" height="28" alt="Rise CRM">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Rise CRM Plugin</h6>
                                        <p class="text-muted small mb-2">Automatic SMS alerts for client invoices, tickets &amp; payments.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'rise') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Plugin</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#riseGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- HubSpot --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/hubspot.svg') }}" width="28" height="28" alt="HubSpot">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">HubSpot CRM</h6>
                                        <p class="text-muted small mb-2">Trigger SMS from HubSpot Workflows for Contacts &amp; Deals.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'hubspot') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Package</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#hubspotGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- Zoho CRM --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/zohocrm.svg') }}" width="28" height="28" alt="Zoho CRM">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Zoho CRM (Deluge)</h6>
                                        <p class="text-muted small mb-2">Deluge script functions for Leads, Contacts, and Deals.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'zohocrm') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Script</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#zohocrmGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- Odoo ERP --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/odoo.svg') }}" width="28" height="28" alt="Odoo ERP">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Odoo ERP Module</h6>
                                        <p class="text-muted small mb-2">Native python module for Odoo 14, 15, 16, 17 &amp; 18.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'odoo') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Module</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#odooGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- Freshdesk --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/freshdesk.svg') }}" width="28" height="28" alt="Freshdesk">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Freshdesk Support</h6>
                                        <p class="text-muted small mb-2">Automatic ticket created &amp; solved SMS notifications.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'freshdesk') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Config</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#freshdeskGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                    {{-- Tab 4: Automation & Finance (6) --}}
                    <div class="tab-pane fade" id="tab-automation-modules">
                        <div class="row g-3">
                            {{-- Zapier --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/zapier.svg') }}" width="28" height="28" alt="Zapier">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Zapier</h6>
                                        <p class="text-muted small mb-2">Connect 5,000+ apps (FB Leads, Calendly, Stripe).</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'zapier') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Blueprint</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#zapierGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- Pabbly Connect --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/pabbly.svg') }}" width="28" height="28" alt="Pabbly">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Pabbly Connect</h6>
                                        <p class="text-muted small mb-2">Pre-mapped workflow blueprint for instant triggers.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'pabbly') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Blueprint</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#pabblyGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- Make.com --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/make.svg') }}" width="28" height="28" alt="Make.com">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Make.com (Integromat)</h6>
                                        <p class="text-muted small mb-2">1-Click import scenario blueprint for visual workflows.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'make') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Blueprint</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#makeGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- n8n --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/n8n.svg') }}" width="28" height="28" alt="n8n">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">n8n Workflow</h6>
                                        <p class="text-muted small mb-2">Self-hosted &amp; cloud node config file ready to run.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'n8n') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Workflow</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#n8nGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- TallyPrime --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/tallyprime.svg') }}" width="28" height="28" alt="TallyPrime">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">TallyPrime TDL</h6>
                                        <p class="text-muted small mb-2">Invoice &amp; voucher SMS directly from Tally accounting.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'tallyprime') }}" class="btn btn-outline-primary btn-sm fw-bold">Download TDL</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#tallyprimeGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>

                            {{-- Moodle LMS --}}
                            <div class="col-md-6 col-lg-4">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/moodle.svg') }}" width="28" height="28" alt="Moodle">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Moodle LMS Plugin</h6>
                                        <p class="text-muted small mb-2">Course enrolment &amp; student exam SMS notification alerts.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.modules.download', 'moodle') }}" class="btn btn-outline-primary btn-sm fw-bold">Download Plugin</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#moodleGuideModal">Setup Guide</button>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                    {{-- Tab 5: Browser Extensions (4) --}}
                    <div class="tab-pane fade" id="tab-browser-exts">
                        <div class="row g-3">
                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/chrome.svg') }}" width="28" height="28" alt="Chrome">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Google Chrome</h6>
                                        <p class="text-muted small mb-2">Toolbar popup &amp; click-to-SMS for Chrome.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.extensions.download', 'chrome') }}" class="btn btn-primary btn-sm fw-bold">Download (.zip)</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#extGuideModal" onclick="showExtGuide('chrome')">Install Guide</button>
                                    </div>
                                </div>
                            </div>

                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/firefox.svg') }}" width="28" height="28" alt="Firefox">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Mozilla Firefox</h6>
                                        <p class="text-muted small mb-2">Firefox Add-on for fast SMS dispatching.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.extensions.download', 'firefox') }}" class="btn btn-primary btn-sm fw-bold">Download (.zip)</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#extGuideModal" onclick="showExtGuide('firefox')">Install Guide</button>
                                    </div>
                                </div>
                            </div>

                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/brave.svg') }}" width="28" height="28" alt="Brave">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Brave Browser</h6>
                                        <p class="text-muted small mb-2">Privacy-first, shields-friendly extension.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.extensions.download', 'brave') }}" class="btn btn-primary btn-sm fw-bold">Download (.zip)</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#extGuideModal" onclick="showExtGuide('brave')">Install Guide</button>
                                    </div>
                                </div>
                            </div>

                            <div class="col-md-6 col-lg-3">
                                <div class="plugin-mini-card">
                                    <div>
                                        <div class="plugin-icon-wrap">
                                            <img src="{{ asset('assets/images/integrations/edge.svg') }}" width="28" height="28" alt="Edge">
                                        </div>
                                        <h6 class="fw-bold text-dark mb-1">Microsoft Edge</h6>
                                        <p class="text-muted small mb-2">Enterprise-ready Edge Chromium extension.</p>
                                    </div>
                                    <div class="d-grid gap-1">
                                        <a href="{{ route('users.extensions.download', 'edge') }}" class="btn btn-primary btn-sm fw-bold">Download (.zip)</a>
                                        <button class="btn btn-light btn-sm text-secondary" data-bs-toggle="modal" data-bs-target="#extGuideModal" onclick="showExtGuide('edge')">Install Guide</button>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            {{-- 9. Help & Support --}}
            <section class="doc-card" id="support-section">
                <div class="doc-card-header">
                    <div>
                        <h2 class="doc-card-title"><i class="fas fa-headset text-primary"></i> Need Technical Assistance?</h2>
                        <p class="doc-card-subtitle">Our developer support engineers are available 24/7 to assist with your integration.</p>
                    </div>
                </div>

                <div class="row g-3">
                    <div class="col-md-4">
                        <div class="p-3 bg-light rounded border text-center h-100">
                            <i class="fas fa-envelope fs-3 text-primary mb-2"></i>
                            <h6 class="fw-bold mb-1">Developer Email</h6>
                            <p class="text-muted small mb-2">API integration support</p>
                            <a href="mailto:support@softcents.com" class="fw-bold text-primary small">support@softcents.com</a>
                        </div>
                    </div>
                    <div class="col-md-4">
                        <div class="p-3 bg-light rounded border text-center h-100">
                            <i class="fab fa-whatsapp fs-3 text-success mb-2"></i>
                            <h6 class="fw-bold mb-1">WhatsApp Live Chat</h6>
                            <p class="text-muted small mb-2">Real-time developer assistance</p>
                            <a href="https://wa.me/8801700000000" target="_blank" class="fw-bold text-success small">Chat on WhatsApp &rarr;</a>
                        </div>
                    </div>
                    <div class="col-md-4">
                        <div class="p-3 bg-light rounded border text-center h-100">
                            <i class="fas fa-phone-volume fs-3 text-warning mb-2"></i>
                            <h6 class="fw-bold mb-1">Direct Hotline</h6>
                            <p class="text-muted small mb-2">10:00 AM - 6:00 PM (Sat-Thu)</p>
                            <a href="tel:09617510222" class="fw-bold text-dark small">09617510222</a>
                        </div>
                    </div>
                </div>
            </section>

        </div>
    </div>
</div>

{{-- Floating Back to Top Button --}}
<button type="button" class="docs-back-top" id="docsBackToTop" onclick="window.scrollTo({top: 0, behavior: 'smooth'});" aria-label="Back to Top">
    <i class="fas fa-arrow-up"></i>
</button>

{{-- Mobile Offcanvas Navigation --}}
<div class="offcanvas offcanvas-start" tabindex="-1" id="mobileDocsNav">
    <div class="offcanvas-header border-bottom">
        <h5 class="offcanvas-title fw-bold text-primary"><i class="fas fa-book-open me-2"></i>API Table of Contents</h5>
        <button type="button" class="btn-close" data-bs-dismiss="offcanvas" aria-label="Close"></button>
    </div>
    <div class="offcanvas-body">
        <nav class="doc-nav">
            <span class="doc-nav-title">GETTING STARTED</span>
            <a href="#credentials" class="doc-nav-link" data-bs-dismiss="offcanvas">API Credentials</a>
            <a href="#headers-auth" class="doc-nav-link" data-bs-dismiss="offcanvas">Auth &amp; Headers</a>

            <span class="doc-nav-title">CORE REST API</span>
            <a href="#send-sms" class="doc-nav-link" data-bs-dismiss="offcanvas">Send SMS (POST)</a>
            <a href="#check-balance" class="doc-nav-link" data-bs-dismiss="offcanvas">Check Balance (GET)</a>
            <a href="#response-samples" class="doc-nav-link" data-bs-dismiss="offcanvas">JSON Payloads</a>

            <span class="doc-nav-title">EVENTS &amp; WEBHOOKS</span>
            <a href="#webhooks" class="doc-nav-link" data-bs-dismiss="offcanvas">Inbound SMS &amp; DLR</a>

            <span class="doc-nav-title">TESTING CONSOLE</span>
            <a href="#playground" class="doc-nav-link" data-bs-dismiss="offcanvas">Live Playground</a>
            <a href="#response-codes" class="doc-nav-link" data-bs-dismiss="offcanvas">Response Codes</a>

            <span class="doc-nav-title">LIBRARIES &amp; APPS</span>
            <a href="#sdks-and-modules" class="doc-nav-link" data-bs-dismiss="offcanvas">SDKs &amp; CRM Modules</a>

            <span class="doc-nav-title">DEDICATED REPLICAS</span>
            <a href="{{ route('bulksmsbd.doc') }}" class="doc-nav-link text-warning fw-semibold">BulkSMSBD Docs</a>
            <a href="{{ route('smspanel.doc') }}" class="doc-nav-link text-info fw-semibold">SMSPanel Docs</a>
            <a href="{{ route('swagger.html') }}" target="_blank" class="doc-nav-link text-primary fw-semibold">Swagger UI</a>
        </nav>
    </div>
</div>

{{-- WordPress Guide Modal --}}
<div class="modal fade" id="wpGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><img src="{{ asset('assets/images/integrations/wordpress.svg') }}" width="24" height="24" class="me-2 align-middle">WordPress & WooCommerce Plugin - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-wordpress.zip</code>.</li>
                    <li>In WP Admin, go to <strong>Plugins > Add New > Upload Plugin</strong>.</li>
                    <li>Select the downloaded ZIP file and click <strong>Install Now</strong>, then <strong>Activate</strong>.</li>
                    <li>Open the new <strong>Softcents SMS</strong> menu in the left admin sidebar.</li>
                    <li>Enter your <code>Client ID</code>, <code>Client Secret</code>, and <code>Sender ID</code>.</li>
                    <li>Enable WooCommerce notification triggers (New Order, Completed, Cancelled, Registration).</li>
                    <li>Customize message templates with dynamic tags like <code>{customer_name}</code>, <code>{order_id}</code>, <code>{order_total}</code>.</li>
                    <li>Test your integration using the Send Test SMS sidebar widget!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'wordpress') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download WP Plugin</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Perfex CRM Guide Modal --}}
<div class="modal fade" id="perfexGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><img src="{{ asset('assets/images/integrations/perfex.svg') }}" width="24" height="24" class="me-2 align-middle">Perfex CRM SMS Module - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-perfex-crm.zip</code> and extract it.</li>
                    <li>Upload the <code>softcents_sms</code> folder to: <code>/modules/softcents_sms/</code>.</li>
                    <li>In Perfex Admin, navigate to <strong>Setup > Modules</strong> and click <strong>Activate</strong> on Softcents SMS.</li>
                    <li>Go to <strong>Setup > Settings > SMS</strong>.</li>
                    <li>Click on the <strong>Softcents SMS</strong> gateway tab.</li>
                    <li>Enter your <code>Client ID</code>, <code>Client Secret</code>, and <code>Sender ID</code>.</li>
                    <li>Check the <strong>Active</strong> box and save settings. Perfex native triggers will now automatically send SMS through Softcents!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'perfex') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Perfex Module</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Rise CRM Guide Modal --}}
<div class="modal fade" id="riseGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-chart-line text-success me-2"></i>Rise CRM Plugin - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-rise-crm.zip</code> and extract it.</li>
                    <li>Upload the <code>Softcents_SMS</code> folder to your Rise CRM directory: <code>/plugins/Softcents_SMS/</code>.</li>
                    <li>In Rise CRM Admin, go to <strong>Settings > Plugins</strong>.</li>
                    <li>Find <strong>Softcents SMS for Rise CRM</strong> and click <strong>Activate</strong>.</li>
                    <li>Navigate to <strong>Settings > Softcents SMS</strong>.</li>
                    <li>Enter your <code>Client ID</code>, <code>Client Secret</code>, and <code>Sender ID</code>.</li>
                    <li>Enable SMS triggers for Invoices, Payments, and Support Tickets, then save!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'rise') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Rise Plugin</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Shopify Guide Modal --}}
<div class="modal fade" id="shopifyGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><img src="{{ asset('assets/images/integrations/shopify.svg') }}" width="24" height="24" class="me-2 align-middle">Shopify SMS Webhook Connector - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-shopify.zip</code> and extract it.</li>
                    <li>Upload the <code>softcents_shopify</code> folder to your web server (e.g. <code>https://yourdomain.com/softcents_shopify/</code>).</li>
                    <li>Open <code>config.php</code> and fill in your <code>client_id</code>, <code>client_secret</code>, and <code>sender_id</code>.</li>
                    <li>Visit <code>https://yourdomain.com/softcents_shopify/</code> in your browser to view your live balance and copy your Webhook URL.</li>
                    <li>In your Shopify Store Admin, navigate to <strong>Settings > Notifications > Webhooks</strong>.</li>
                    <li>Click <strong>Create Webhook</strong>, set Event to <strong>Order creation</strong> (Format: <code>JSON</code>), and paste your Webhook URL.</li>
                    <li>Click <strong>Save</strong>. You can repeat for <strong>Order fulfillment</strong> and <strong>Order cancellation</strong>!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'shopify') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Shopify App</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Odoo ERP Guide Modal --}}
<div class="modal fade" id="odooGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-cubes text-purple me-2" style="color:#7c3aed;"></i>Odoo ERP SMS Gateway Module - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-odoo.zip</code> and extract the <code>softcents_sms</code> folder.</li>
                    <li>Copy <code>softcents_sms</code> into your Odoo custom addons directory (e.g. <code>/odoo/custom-addons/</code>).</li>
                    <li>Restart your Odoo server instance.</li>
                    <li>Enable <strong>Developer Mode</strong> in your Odoo database.</li>
                    <li>Navigate to <strong>Apps > Update Apps List</strong>, search for <code>Softcents SMS Gateway</code>, and click <strong>Install</strong>.</li>
                    <li>Go to <strong>Settings > General Settings > Softcents SMS</strong>.</li>
                    <li>Enter your <code>Softcents Client ID</code>, <code>Client Secret</code>, and <code>Sender ID</code>.</li>
                    <li>Click <strong>Check Account Balance</strong> to confirm the connection and save!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'odoo') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Odoo Module</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Moodle LMS Guide Modal --}}
<div class="modal fade" id="moodleGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-graduation-cap text-warning me-2"></i>Moodle LMS SMS Plugin - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-moodle.zip</code> and extract it.</li>
                    <li>Upload the <code>local_softcents_sms</code> directory into your Moodle root at: <code>/local/softcents_sms/</code>.</li>
                    <li>Log in to your Moodle site as an Administrator.</li>
                    <li>Moodle will automatically prompt you with the database upgrade screen. Click <strong>Upgrade Moodle database now</strong>.</li>
                    <li>Go to <strong>Site Administration > Plugins > Local plugins > Softcents SMS</strong>.</li>
                    <li>Enter your <code>Softcents Client ID</code>, <code>Client Secret</code>, and <code>Sender ID</code>.</li>
                    <li>Enable automatic notifications for Course Enrolment and User Signup, then click <strong>Save changes</strong>!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'moodle') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Moodle Plugin</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Google Sheets Guide Modal --}}
<div class="modal fade" id="sheetsGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-file-excel text-success me-2"></i>Google Sheets SMS Script - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-googlesheets.zip</code> and open <code>Code.gs</code>.</li>
                    <li>Open your Google Sheet, navigate to <strong>Extensions > Apps Script</strong>.</li>
                    <li>Replace all code in <code>Code.gs</code> with the downloaded script, then click <strong>Save</strong>.</li>
                    <li>Reload your Google Sheet. You will see a new menu: <strong>📱 Softcents SMS</strong>.</li>
                    <li>Click <strong>📱 Softcents SMS > Configure API Credentials</strong> to save your Client ID & Secret.</li>
                    <li>Put recipient numbers in <strong>Column A</strong> and message content in <strong>Column B</strong>.</li>
                    <li>Click <strong>📱 Softcents SMS > Send SMS to Rows</strong>!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'googlesheets') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Google Sheets Script</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- HubSpot Guide Modal --}}
<div class="modal fade" id="hubspotGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fab fa-hubspot text-danger me-2"></i>HubSpot CRM - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-hubspot.zip</code>.</li>
                    <li>In HubSpot, navigate to <strong>Automation > Workflows</strong>.</li>
                    <li>Create or edit your workflow (e.g. Contact Form Submission or Deal Stage change).</li>
                    <li>Add an action: <strong>Send a Webhook</strong> (Method: <code>POST</code>, URL: <code>https://sms.softcents.com/api/v1/send-sms</code>).</li>
                    <li>Pass your <code>clientId</code>, <code>clientSecret</code>, <code>senderId</code>, <code>numbers</code>, and <code>contents</code> in the JSON payload.</li>
                    <li>Alternatively, use <strong>Custom Code</strong> action and paste <code>hubspot_custom_code.js</code>!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'hubspot') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download HubSpot Package</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Zoho CRM Guide Modal --}}
<div class="modal fade" id="zohocrmGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-briefcase text-danger me-2"></i>Zoho CRM Deluge Script - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-zohocrm.zip</code> and open <code>softcents_sms_deluge.dg</code>.</li>
                    <li>In Zoho CRM, go to <strong>Setup > Developer Space > Functions</strong> and click <strong>New Function</strong>.</li>
                    <li>Paste the Deluge script and replace <code>clientId</code>, <code>clientSecret</code>, and <code>senderId</code>.</li>
                    <li>Save the function and associate it with a <strong>Workflow Rule</strong> on Leads or Contacts.</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'zohocrm') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Zoho Script</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Zapier Guide Modal --}}
<div class="modal fade" id="zapierGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-bolt text-warning me-2"></i>Zapier Webhook - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Create a Zap and pick your trigger (Google Forms, Stripe, Calendly).</li>
                    <li>For the Action, select <strong>Webhooks by Zapier</strong> > <strong>POST</strong>.</li>
                    <li>Set URL to: <code>https://sms.softcents.com/api/v1/send-sms</code>.</li>
                    <li>Payload Type: <code>json</code>. Add fields: <code>clientId</code>, <code>clientSecret</code>, <code>senderId</code>, <code>numbers</code>, and <code>contents</code>.</li>
                    <li>Test and activate your Zap!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'zapier') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Zapier Template</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Pabbly Guide Modal --}}
<div class="modal fade" id="pabblyGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-share-alt text-primary me-2"></i>Pabbly Connect - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>In Pabbly Connect, create a new workflow.</li>
                    <li>Add an Action: <strong>API by Pabbly</strong> > <strong>Execute API Request</strong>.</li>
                    <li>Method: <code>POST</code>. API Endpoint URL: <code>https://sms.softcents.com/api/v1/send-sms</code>.</li>
                    <li>Body Type: <code>Raw (JSON)</code>. Paste JSON payload from <code>pabbly_workflow_blueprint.json</code>.</li>
                    <li>Map variables and click <strong>Save & Send Test Request</strong>!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'pabbly') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Pabbly Blueprint</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Make.com Guide Modal --}}
<div class="modal fade" id="makeGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-cogs text-purple me-2" style="color:#9333ea;"></i>Make.com Blueprint - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-make.zip</code>.</li>
                    <li>In Make.com, open a new Scenario and click the <code>...</code> bottom toolbar icon > <strong>Import Blueprint</strong>.</li>
                    <li>Select <code>softcents_make_blueprint.json</code>.</li>
                    <li>Open the imported HTTP module, enter your credentials, and map your trigger variables.</li>
                    <li>Click <strong>Run once</strong> to test!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'make') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Make Blueprint</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- n8n Guide Modal --}}
<div class="modal fade" id="n8nGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-network-wired text-danger me-2"></i>n8n Workflow - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-n8n.zip</code>.</li>
                    <li>In n8n Editor, click the top right menu > <strong>Import from File</strong> and pick <code>softcents_n8n_workflow.json</code>.</li>
                    <li>Open the <strong>Softcents SMS Dispatcher</strong> node, insert your credentials, and connect your trigger node.</li>
                    <li>Click <strong>Test workflow</strong> to verify!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'n8n') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download n8n Workflow</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Freshdesk Guide Modal --}}
<div class="modal fade" id="freshdeskGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-headset text-info me-2"></i>Freshdesk Webhook - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>In Freshdesk, go to <strong>Admin > Workflows > Automations > Ticket Creation</strong>.</li>
                    <li>Add a new rule and choose <strong>Trigger Webhook</strong> action.</li>
                    <li>Request Type: <code>POST</code>, URL: <code>https://sms.softcents.com/api/v1/send-sms</code>.</li>
                    <li>Encoding: <code>JSON</code>, Content: <code>Advanced</code>. Paste the payload from <code>freshdesk_webhook_payload.json</code>.</li>
                    <li>Save the rule!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'freshdesk') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Freshdesk Config</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- TallyPrime Guide Modal --}}
<div class="modal fade" id="tallyprimeGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title fw-bold"><i class="fas fa-receipt text-warning me-2"></i>TallyPrime TDL Module - Setup Guide</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>
            <div class="modal-body">
                <ol class="lh-lg">
                    <li>Download <code>softcents-sms-tallyprime.zip</code> and extract <code>softcents_sms.tdl</code>.</li>
                    <li>Edit <code>softcents_sms.tdl</code> with your Softcents Client ID and Secret.</li>
                    <li>Copy <code>softcents_sms.tdl</code> to your TallyPrime directory (e.g. <code>C:\TallyPrime\</code>).</li>
                    <li>In TallyPrime, press <strong>F1 (Help) > TDLs & Add-Ons > F4 (Manage Local TDLs)</strong>.</li>
                    <li>Set <strong>Load selected TDL files on startup: Yes</strong> and select <code>softcents_sms.tdl</code>.</li>
                    <li>Open any Sales Voucher and press <strong>Alt + S</strong> to send customer SMS!</li>
                </ol>
            </div>
            <div class="modal-footer">
                <a href="{{ route('users.modules.download', 'tallyprime') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download TallyPrime TDL</a>
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close</button>
            </div>
        </div>
    </div>
</div>

{{-- Browser Extension Installation Guide Modal --}}
<div class="modal fade" id="extGuideModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg modal-dialog-centered">
        <div class="modal-content border-0 shadow">
            <div class="modal-header bg-dark text-white">
                <h5 class="modal-title font-monospace" id="extGuideModalTitle">
                    <i class="fas fa-puzzle-piece text-primary me-2"></i> {{ __('Browser Extension Installation Guide') }}
                </h5>
                <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal"></button>
            </div>
            <div class="modal-body p-4">
                <ul class="nav nav-pills mb-3 border-bottom pb-2" id="extTabs" role="tablist">
                    <li class="nav-item" role="presentation">
                        <button class="nav-link active" id="tab-chrome-btn" data-bs-toggle="pill" data-bs-target="#guide-chrome" type="button"><i class="fab fa-chrome me-1 text-primary"></i> Chrome</button>
                    </li>
                    <li class="nav-item" role="presentation">
                        <button class="nav-link" id="tab-firefox-btn" data-bs-toggle="pill" data-bs-target="#guide-firefox" type="button"><i class="fab fa-firefox-browser me-1 text-warning"></i> Firefox</button>
                    </li>
                    <li class="nav-item" role="presentation">
                        <button class="nav-link" id="tab-brave-btn" data-bs-toggle="pill" data-bs-target="#guide-brave" type="button"><i class="fab fa-brave me-1 text-danger"></i> Brave</button>
                    </li>
                    <li class="nav-item" role="presentation">
                        <button class="nav-link" id="tab-edge-btn" data-bs-toggle="pill" data-bs-target="#guide-edge" type="button"><i class="fab fa-edge me-1 text-info"></i> Edge</button>
                    </li>
                </ul>

                <div class="tab-content pt-2">
                    {{-- Chrome Guide --}}
                    <div class="tab-pane fade show active" id="guide-chrome">
                        <div class="alert alert-info py-2 small mb-3">
                            <i class="fas fa-info-circle me-1"></i> Google Chrome uses <strong>Manifest V3</strong>. No extension store account required.
                        </div>
                        <ol class="lh-lg">
                            <li>Download <a href="{{ route('users.extensions.download', 'chrome') }}" class="fw-bold">softcents-sms-chrome-extension.zip</a> and extract the folder on your computer.</li>
                            <li>Open Google Chrome and navigate to <code>chrome://extensions</code> in the address bar.</li>
                            <li>Toggle <strong>Developer mode</strong> in the top-right corner to <span class="badge bg-success">ON</span>.</li>
                            <li>Click the <strong>Load unpacked</strong> button in the top-left menu.</li>
                            <li>Select the unzipped folder containing <code>manifest.json</code>.</li>
                            <li>Click the Extensions puzzle icon in Chrome toolbar and pin <strong>Softcents SMS</strong>.</li>
                            <li>Click the icon, go to <strong>API Setup</strong>, paste your Client ID & Secret, and start sending!</li>
                        </ol>
                        <div class="mt-3 text-end">
                            <a href="{{ route('users.extensions.download', 'chrome') }}" class="btn btn-primary btn-sm"><i class="fas fa-download me-1"></i> Download Chrome Package</a>
                        </div>
                    </div>

                    {{-- Firefox Guide --}}
                    <div class="tab-pane fade" id="guide-firefox">
                        <div class="alert alert-warning py-2 small mb-3">
                            <i class="fas fa-info-circle me-1"></i> Mozilla Firefox uses the <strong>WebExtensions API</strong> for maximum compatibility.
                        </div>
                        <ol class="lh-lg">
                            <li>Download <a href="{{ route('users.extensions.download', 'firefox') }}" class="fw-bold">softcents-sms-firefox-extension.zip</a> and extract it.</li>
                            <li>Open Firefox and type <code>about:debugging#/runtime/this-firefox</code> in the address bar.</li>
                            <li>Click <strong>Load Temporary Add-on...</strong> on the right side.</li>
                            <li>Browse and select the <code>manifest.json</code> file inside the extracted folder.</li>
                            <li>The Softcents SMS icon will immediately appear in your Firefox toolbar.</li>
                            <li>Click the icon, enter your credentials in <strong>API Setup</strong>, and click <em>Save API Credentials</em>.</li>
                        </ol>
                        <div class="mt-3 text-end">
                            <a href="{{ route('users.extensions.download', 'firefox') }}" class="btn btn-warning btn-sm text-white" style="background:#e65c00;"><i class="fas fa-download me-1"></i> Download Firefox Package</a>
                        </div>
                    </div>

                    {{-- Brave Guide --}}
                    <div class="tab-pane fade" id="guide-brave">
                        <div class="alert alert-danger py-2 small mb-3" style="background:#fff1ed; color:#fb542b; border-color:#ffddd4;">
                            <i class="fas fa-shield-alt me-1"></i> Brave Shields will not block local API communication with Softcents SMS.
                        </div>
                        <ol class="lh-lg">
                            <li>Download <a href="{{ route('users.extensions.download', 'brave') }}" class="fw-bold">softcents-sms-brave-extension.zip</a> and unzip it.</li>
                            <li>Open Brave Browser and enter <code>brave://extensions</code> in the URL bar.</li>
                            <li>Enable <strong>Developer mode</strong> using the switch at the top-right.</li>
                            <li>Click <strong>Load unpacked</strong> and select the unzipped directory.</li>
                            <li>Pin the Softcents SMS icon to your Brave toolbar.</li>
                            <li>Right-click on any selected phone number on any website to dispatch SMS directly!</li>
                        </ol>
                        <div class="mt-3 text-end">
                            <a href="{{ route('users.extensions.download', 'brave') }}" class="btn btn-danger btn-sm" style="background:#fb542b;"><i class="fas fa-download me-1"></i> Download Brave Package</a>
                        </div>
                    </div>

                    {{-- Edge Guide --}}
                    <div class="tab-pane fade" id="guide-edge">
                        <div class="alert alert-info py-2 small mb-3" style="background:#e8f4fc; color:#0078d7; border-color:#cee7f9;">
                            <i class="fas fa-info-circle me-1"></i> Microsoft Edge Chromium 88+ is fully compatible with Manifest V3.
                        </div>
                        <ol class="lh-lg">
                            <li>Download <a href="{{ route('users.extensions.download', 'edge') }}" class="fw-bold">softcents-sms-edge-extension.zip</a> and extract it.</li>
                            <li>Open Microsoft Edge and go to <code>edge://extensions</code>.</li>
                            <li>Turn <strong>Developer mode</strong> <span class="badge bg-success">ON</span> in the left navigation sidebar.</li>
                            <li>Click <strong>Load unpacked</strong> at the top.</li>
                            <li>Choose the extracted folder containing <code>manifest.json</code>.</li>
                            <li>Softcents SMS is now active in your Edge browser toolbar and sidebar!</li>
                        </ol>
                        <div class="mt-3 text-end">
                            <a href="{{ route('users.extensions.download', 'edge') }}" class="btn btn-info btn-sm text-white" style="background:#0078d7;"><i class="fas fa-download me-1"></i> Download Edge Package</a>
                        </div>
                    </div>
                </div>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal">Close Guide</button>
            </div>
        </div>
    </div>
</div>



{{-- Support CTA (sms.bd style) --}}
<div class="card border-0 rounded-4 shadow-sm p-4 p-lg-5 text-center my-4 bg-white">
    <div class="mb-3">
        <img src="{{ asset('assets/images/integrations/support.svg') }}" alt="Support" width="90" height="90">
    </div>
    <h3 class="fw-bold mb-2" style="color: #204666;">Having Difficulty Integrating SMS System?</h3>
    <p class="lead text-muted mx-auto mb-4" style="max-width: 720px; font-size: 1.05rem;">
        If you are experiencing any problems, difficulties, or issues integrating the SMS system into your website, ERP or mobile application, please contact our 24/7 developer support team for assistance.
    </p>
    <div class="d-flex flex-wrap justify-content-center gap-3">
        <a href="{{ route('contact.index') }}" class="btn btn-brand-03">
            <i class="fas fa-headset me-1"></i> Contact Developer Support
        </a>
        <a href="{{ route('contact.index') }}" class="btn btn-outline-brand-02">
            <i class="fas fa-envelope me-1"></i> Email Us Now
        </a>
    </div>
</div>
</div>

<!-- Support CTA (sms.bd style) -->
<section class="ptb-60 support-cta bg-white" id="support">
    <div class="container">
        <div class="row justify-content-center">
            <div class="col-lg-8 col-xl-9">
                <div class="support-cta-wrapper text-center">
                    <div class="mb-3">
                        <img src="{{ asset('assets/images/integrations/support.svg') }}" alt="Support" width="90" height="90">
                    </div>
                    <h2 class="mb-3 fw-bold" style="color: #204666;">Having Difficulty Integrating SMS System?</h2>
                    <p class="lead text-muted">
                        If you are experiencing any problems, difficulties, or issues integrating the SMS system into your website or application, please contact our 24/7 developer support team for instant assistance.
                    </p>
                    <div class="d-flex flex-wrap justify-content-center gap-3 mt-4">
                        <a href="{{ route('contact.index') }}" class="btn btn-brand-03">
                            <i class="fas fa-headset me-1"></i> Contact Developer Support
                        </a>
                        <a href="{{ route('contact.index') }}" class="btn btn-outline-brand-02">
                            <i class="fas fa-envelope me-1"></i> Email Us
                        </a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Footer CTA (sms.bd style) -->
<section class="ptb-60 footer-cta text-white" id="CTA">
    <div class="container">
        <div class="row align-items-center justify-content-between">
            <div class="col-lg-9">
                <div class="cta-content-wrap text-white">
                    <h2 class="text-white fw-bold mb-2">Question?</h2>
                    <p class="lead text-white-50 mb-0">If you need help with selecting the right solution for your business, please contact our support team. We are available 24/7 to help you grow your business.</p>
                </div>
            </div>
            <div class="col-lg-3 text-lg-end mt-3 mt-lg-0">
                <a href="{{ route('contact.index') }}" class="btn btn-brand-03">
                    <i class="fas fa-phone-alt me-1"></i> Talk to Expert
                </a>
            </div>
        </div>
    </div>
</section>

{{-- Responsive Floating Back to Top Button --}}
<button id="docsBackToTop" title="Back to top" class="docs-back-to-top" onclick="window.scrollTo({top: 0, behavior: 'smooth'})">
    <i class="fas fa-chevron-up"></i>
</button>

@endsection

@push('js')
<script>
    function toggleSecretVisibility() {
        const input = document.getElementById('userClientSecret');
        const icon = document.getElementById('secretEyeIcon');
        if (input.type === 'password') {
            input.type = 'text';
            icon.classList.remove('fa-eye');
            icon.classList.add('fa-eye-slash');
        } else {
            input.type = 'password';
            icon.classList.remove('fa-eye-slash');
            icon.classList.add('fa-eye');
        }
    }

    function copySnippet(btn) {
        const pre = btn.closest('.code-box-container').querySelector('.tab-pane.active code') || btn.closest('.code-box-container').querySelector('code');
        if (pre) {
            navigator.clipboard.writeText(pre.innerText).then(() => {
                const oldHtml = btn.innerHTML;
                btn.innerHTML = '<i class="fas fa-check me-1"></i> Copied!';
                btn.classList.add('bg-success');
                setTimeout(() => {
                    btn.innerHTML = oldHtml;
                    btn.classList.remove('bg-success');
                }, 2000);
            });
        }
    }

    // Interactive Playground Handlers
    function runPlaygroundTest() {
        const btn = document.getElementById('pgSendBtn');
        const badge = document.getElementById('pgStatusBadge');
        const terminal = document.getElementById('pgResponseText');

        const senderId = document.getElementById('pgSenderId').value.trim();
        const numbers = document.getElementById('pgNumbers').value.trim();
        const contents = document.getElementById('pgContents').value.trim();

        if (!senderId || !numbers || !contents) {
            alert('Please fill out Sender ID, Recipient Numbers, and Message Content.');
            return;
        }

        btn.disabled = true;
        btn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i> Sending...';
        badge.className = 'badge bg-warning font-monospace';
        badge.innerText = 'PROCESSING...';
        terminal.innerText = '// Sending POST request to /api/v1/send-sms...';

        const startTime = new Date().getTime();

        fetch('{{ url("/api/v1/send-sms") }}', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Accept': 'application/json'
            },
            body: JSON.stringify({
                clientId: '{{ $clientId }}',
                clientSecret: '{{ $clientSecret }}',
                senderId: senderId,
                numbers: numbers,
                contents: contents
            })
        })
        .then(async res => {
            const duration = new Date().getTime() - startTime;
            const data = await res.json();
            badge.className = res.ok ? 'badge bg-success font-monospace' : 'badge bg-danger font-monospace';
            badge.innerText = `HTTP ${res.status} (${duration}ms)`;
            terminal.innerText = JSON.stringify(data, null, 2);
        })
        .catch(err => {
            badge.className = 'badge bg-danger font-monospace';
            badge.innerText = 'NETWORK_ERROR';
            terminal.innerText = String(err);
        })
        .finally(() => {
            btn.disabled = false;
            btn.innerHTML = '<i class="fas fa-paper-plane me-1"></i> Send Live Request';
        });
    }

    function checkBalancePlayground() {
        const badge = document.getElementById('pgStatusBadge');
        const terminal = document.getElementById('pgResponseText');

        badge.className = 'badge bg-warning font-monospace';
        badge.innerText = 'FETCHING...';
        terminal.innerText = '// Fetching balance from /api/v1/check-balance...';

        const startTime = new Date().getTime();

        fetch('{{ url("/api/v1/check-balance") }}?clientId={{ $clientId }}&clientSecret={{ $clientSecret }}', {
            headers: { 'Accept': 'application/json' }
        })
        .then(async res => {
            const duration = new Date().getTime() - startTime;
            const data = await res.json();
            badge.className = res.ok ? 'badge bg-success font-monospace' : 'badge bg-danger font-monospace';
            badge.innerText = `HTTP ${res.status} (${duration}ms)`;
            terminal.innerText = JSON.stringify(data, null, 2);
        })
        .catch(err => {
            badge.className = 'badge bg-danger font-monospace';
            badge.innerText = 'NETWORK_ERROR';
            terminal.innerText = String(err);
        });
    }

    function showExtGuide(browser) {
        const tabBtn = document.getElementById('tab-' + browser + '-btn');
        if (tabBtn) {
            const tab = new bootstrap.Tab(tabBtn);
            tab.show();
        }
    }

    function switchIntegrationTab(tabId) {
        const triggerEl = document.querySelector(`button[data-bs-target="#${tabId}"]`);
        if (triggerEl) {
            const tab = bootstrap.Tab.getOrCreateInstance(triggerEl);
            tab.show();
        }
    }

    // Scrollspy for Sidebar Active Link & Back to Top Button
    window.addEventListener('scroll', function() {
        const topBtn = document.getElementById('docsBackToTop');
        if (topBtn) {
            topBtn.style.display = window.scrollY > 400 ? 'flex' : 'none';
        }

        const sections = [
            'credentials', 'headers-auth', 'send-sms', 'check-balance',
            'response-samples', 'webhooks', 'playground', 'response-codes', 'sdks-and-modules', 'support-section'
        ];
        const scrollPos = window.scrollY + 160;

        for (let i = sections.length - 1; i >= 0; i--) {
            const el = document.getElementById(sections[i]);
            if (el && el.offsetTop <= scrollPos) {
                document.querySelectorAll('.doc-nav-link').forEach(link => {
                    const href = link.getAttribute('href');
                    if (href === '#' + sections[i]) {
                        link.classList.add('active');
                    } else if (href && href.startsWith('#')) {
                        link.classList.remove('active');
                    }
                });
                break;
            }
        }
    });
</script>
@endpush
