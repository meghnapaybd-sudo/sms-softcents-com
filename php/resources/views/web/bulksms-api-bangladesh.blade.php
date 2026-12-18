@extends('layouts.web.master')

@section('title', 'SMS API Documentation in Bangladesh | BulkSMSBD Compatible')

@push('css')
<style>
/* BulkSMSBD Documentation replica & enhanced responsive styling */
.api-documentation {
    padding: 40px 0 70px 0;
    background-color: #f8fafc;
    color: #1e293b;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
}
.api-documentation h1 {
    font-size: 32px;
    font-weight: 700;
    color: #0f172a;
    margin-bottom: 12px;
}
.api-documentation .api-intro {
    font-size: 16px;
    color: #475569;
    margin-bottom: 25px;
    line-height: 1.6;
}
.compatibility-banner {
    background: linear-gradient(135deg, #1e3a8a 0%, #2563eb 100%);
    color: #ffffff;
    border-radius: 12px;
    padding: 24px;
    margin-bottom: 30px;
    box-shadow: 0 10px 25px -5px rgba(37, 99, 235, 0.25);
}
.compatibility-banner .badge-pill-compat {
    background: rgba(255, 255, 255, 0.2);
    color: #fff;
    padding: 6px 14px;
    border-radius: 50px;
    font-size: 13px;
    font-weight: 600;
    display: inline-block;
    margin-bottom: 12px;
}
.compatibility-banner h3 {
    color: #ffffff;
    font-size: 22px;
    font-weight: 700;
    margin-bottom: 10px;
}
.compatibility-banner p {
    color: #e0e7ff;
    font-size: 15px;
    margin-bottom: 15px;
}
.compat-steps {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 15px;
    margin-top: 15px;
}
.compat-step-card {
    background: rgba(255, 255, 255, 0.12);
    backdrop-filter: blur(8px);
    border: 1px solid rgba(255, 255, 255, 0.2);
    border-radius: 10px;
    padding: 14px 18px;
}
.compat-step-card .step-num {
    display: inline-block;
    width: 26px;
    height: 26px;
    background: #38bdf8;
    color: #0f172a;
    border-radius: 50%;
    text-align: center;
    line-height: 26px;
    font-weight: 700;
    font-size: 13px;
    margin-right: 8px;
}
.compat-step-card .step-title {
    font-weight: 600;
    color: #ffffff;
    font-size: 14px;
}
.compat-step-card .step-val {
    font-family: monospace;
    font-size: 12.5px;
    background: rgba(0, 0, 0, 0.25);
    padding: 3px 6px;
    border-radius: 4px;
    display: block;
    margin-top: 6px;
    word-break: break-all;
    color: #bae6fd;
}

/* Panels matching original bulksmsbd */
.invoice-container {
    background: #ffffff;
    border-radius: 12px;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.05);
    padding: 24px;
    border: 1px solid #e2e8f0;
    margin-bottom: 30px;
}
.panel {
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    margin-bottom: 22px;
    overflow: hidden;
    background: #ffffff;
}
.panel-heading {
    background-color: #f1f5f9;
    padding: 14px 18px;
    border-bottom: 1px solid #e2e8f0;
}
.panel-heading h6 {
    margin: 0;
    font-size: 16px;
    font-weight: 700;
    color: #1e293b;
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 10px;
}
.panel-body {
    padding: 18px;
}
.alert_class.alert-info {
    background-color: #eff6ff;
    border: 1px solid #bfdbfe;
    color: #1e40af;
    border-radius: 8px;
    padding: 14px 16px;
    font-size: 14px;
    word-break: break-all;
    position: relative;
}
.copy-inline-btn {
    background: #2563eb;
    color: #fff;
    border: none;
    padding: 4px 10px;
    border-radius: 5px;
    font-size: 12px;
    cursor: pointer;
    margin-left: 10px;
    transition: all 0.2s ease;
    white-space: nowrap;
}
.copy-inline-btn:hover {
    background: #1d4ed8;
    color: #fff;
}
.warning-link {
    color: #d97706;
    font-weight: 600;
    cursor: pointer;
    text-decoration: underline;
    transition: color 0.15s ease;
}
.warning-link:hover {
    color: #b45309;
}

/* Tables */
.table-responsive {
    overflow-x: auto;
    -webkit-overflow-scrolling: touch;
    margin-bottom: 24px;
    border-radius: 8px;
    border: 1px solid #e2e8f0;
}
.table {
    margin-bottom: 0;
    width: 100%;
}
.table thead th {
    background-color: #f8fafc;
    color: #334155;
    font-weight: 700;
    font-size: 13.5px;
    border-bottom: 2px solid #e2e8f0;
    padding: 12px 14px;
    white-space: nowrap;
}
.table tbody td {
    padding: 12px 14px;
    font-size: 14px;
    vertical-align: middle;
    border-bottom: 1px solid #f1f5f9;
}
.table-striped tbody tr:nth-of-type(odd) {
    background-color: #fcfcfd;
}

/* Modals */
.modal-content {
    border-radius: 12px;
    border: none;
    box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.25);
    overflow: hidden;
}
.modal-header {
    background: #0f172a;
    color: #ffffff;
    border-bottom: 1px solid #334155;
    padding: 16px 20px;
}
.modal-title {
    font-size: 17px;
    font-weight: 700;
    color: #f8fafc;
    margin: 0;
}
.modal-body {
    padding: 0;
    background: #1e1e2e;
}
.modal-body pre {
    margin: 0;
    padding: 20px;
    background-color: #1e1e2e !important;
    color: #f8fafc;
    font-family: "Fira Code", Consolas, Monaco, monospace;
    font-size: 13.5px;
    line-height: 1.6;
    overflow-x: auto;
    white-space: pre-wrap;
    word-break: break-all;
}
.modal-footer {
    background: #0f172a;
    border-top: 1px solid #334155;
    padding: 12px 20px;
}

/* Sandbox Box */
.sandbox-card {
    background: linear-gradient(180deg, #ffffff 0%, #f8fafc 100%);
    border: 2px solid #e2e8f0;
    border-radius: 12px;
    padding: 24px;
    margin-top: 30px;
}
.sandbox-card h4 {
    font-weight: 700;
    color: #0f172a;
    margin-bottom: 8px;
    font-size: 20px;
}

/* Code tabs */
.nav-pills .nav-link {
    border-radius: 8px;
    font-weight: 600;
    font-size: 13px;
    padding: 8px 16px;
    color: #475569;
    margin-right: 6px;
    margin-bottom: 6px;
}
.nav-pills .nav-link.active {
    background-color: #2563eb;
    color: #ffffff;
}
.code-container {
    background: #0f172a;
    color: #f8fafc;
    border-radius: 10px;
    padding: 18px;
    font-family: monospace;
    font-size: 13px;
    position: relative;
    overflow-x: auto;
}
.code-copy-btn {
    position: absolute;
    top: 12px;
    right: 12px;
    background: rgba(255, 255, 255, 0.15);
    color: #fff;
    border: none;
    border-radius: 6px;
    padding: 4px 10px;
    font-size: 12px;
    cursor: pointer;
    transition: background 0.2s;
}
.code-copy-btn:hover {
    background: rgba(255, 255, 255, 0.3);
}

    html, body {
        max-width: 100vw;
        overflow-x: hidden;
    }

    @media (min-width: 1200px) {
        .api-documentation .container {
            max-width: 1380px !important;
        }
        .invoice-container {
            padding: 32px;
        }
    }
    @media (min-width: 1440px) {
        .api-documentation .container {
            max-width: 1440px !important;
        }
    }

    @media (max-width: 768px) {
        .api-documentation {
            padding: 20px 0 40px 0;
        }
        .api-documentation .container {
            padding-left: 10px;
            padding-right: 10px;
        }
        .api-documentation h1 {
            font-size: 22px;
        }
        .compatibility-banner {
            padding: 16px;
            border-radius: 10px;
        }
        .invoice-container {
            padding: 14px 12px;
            border-radius: 10px;
        }
        .panel {
            border-radius: 8px;
            margin-bottom: 16px;
        }
        .panel-heading {
            padding: 10px 12px;
        }
        .panel-body {
            padding: 12px;
        }
        .alert_class.alert-info {
            font-size: 12px;
            padding: 10px 12px;
        }
        .table-responsive {
            border-radius: 8px;
            -webkit-overflow-scrolling: touch;
        }
        .table-responsive table {
            min-width: 580px;
            margin-bottom: 0;
        }
        .table th, .table td {
            padding: 8px 10px;
            font-size: 12px;
        }
        .modal-dialog {
            margin: 10px;
        }
        .sandbox-card {
            padding: 16px 12px;
        }
    }

    /* Modern Quick Nav Pills */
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
        background: #2563eb;
        color: #ffffff;
        border-color: #2563eb;
        transform: translateY(-1px);
        box-shadow: 0 4px 10px rgba(37, 99, 235, 0.25);
    }
    .gateway-status-pill {
        display: inline-flex;
        align-items: center;
        gap: 8px;
        background: rgba(16, 185, 129, 0.15);
        border: 1px solid rgba(16, 185, 129, 0.4);
        color: #059669;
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
        animation: docPulse 1.8s infinite;
    }
    @keyframes docPulse {
        0% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.7); }
        70% { transform: scale(1); box-shadow: 0 0 0 8px rgba(16, 185, 129, 0); }
        100% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(16, 185, 129, 0); }
    }
    .doc-back-to-top {
        position: fixed;
        bottom: 28px;
        right: 28px;
        width: 44px;
        height: 44px;
        background: #2563eb;
        color: #ffffff;
        border: none;
        border-radius: 50%;
        display: none;
        align-items: center;
        justify-content: center;
        font-size: 16px;
        cursor: pointer;
        box-shadow: 0 6px 20px rgba(37, 99, 235, 0.35);
        transition: all 0.2s;
        z-index: 999;
    }
    .doc-back-to-top:hover {
        background: #1d4ed8;
        transform: translateY(-3px);
    }
</style>
@endpush

@section('main_content')
<main class="api-documentation">
    <div class="container">

        <!-- Top Breadcrumbs & Back Link -->
        <div class="d-flex align-items-center justify-content-between mb-3 flex-wrap gap-2">
            <nav aria-label="breadcrumb">
                <ol class="breadcrumb mb-0" style="font-size: 14px;">
                    <li class="breadcrumb-item"><a href="{{ route('home.index') }}" class="text-decoration-none">Home</a></li>
                    <li class="breadcrumb-item"><a href="{{ route('docs.index') }}" class="text-decoration-none">Developer Documentation</a></li>
                    <li class="breadcrumb-item active" aria-current="page">BulkSMSBD API Bangladesh</li>
                </ol>
            </nav>
            <div>
                <a href="{{ route('docs.index') }}" class="btn btn-sm btn-outline-secondary">
                    <i class="fas fa-arrow-left me-1"></i> Back to Main Docs
                </a>
                <a href="{{ route('api-docs.swagger') }}" target="_blank" class="btn btn-sm btn-primary ms-1">
                    <i class="fas fa-bolt me-1"></i> Interactive Swagger UI
                </a>
                <a href="{{ route('public.modules.download', 'bulksmsbd') }}" class="btn btn-sm btn-success ms-1">
                    <i class="fas fa-download me-1"></i> Download WP Plugin (.zip)
                </a>
            </div>
        </div>

        <!-- Header Banner Section (sms.bd style) -->
        <section class="header_section page-banner rounded-4 mb-4 p-4 p-lg-5 text-white" style="background: linear-gradient(120deg, #0948b3 15% 50%, #0948b3f7 47% 100%);">
            <div class="row align-items-center">
                <div class="col-lg-8">
                    <span class="badge bg-warning text-dark fw-bold px-3 py-2 mb-3" style="border-radius: 50px;">
                        <i class="fas fa-check-circle me-1"></i> 100% bulksmsbd.net Replica • Production Live
                    </span>
                    <h1 class="display-5 fw-bold text-white mb-2">BulkSMSBD API Documentation</h1>
                    <p class="lead text-white mb-3" style="font-size: 1.1rem; line-height: 1.6;">Integrate Softcents SMS with your application using 100% BulkSMSBD compatible API endpoints. Explore SMS endpoints, JSON and PHP examples, required parameters, balance checks, and response codes.</p>
                    <div class="d-flex flex-wrap gap-2">
                        <a href="{{ route('public.modules.download', 'bulksmsbd') }}" class="btn btn-brand-03">
                            <i class="fab fa-wordpress me-1"></i> Download WP Plugin (.zip)
                        </a>
                        <a href="{{ route('swagger.html') }}" target="_blank" class="btn btn-outline-light">
                            <i class="fas fa-bolt me-1"></i> Interactive Swagger UI
                        </a>
                    </div>
                </div>
                <div class="col-lg-4 text-center d-none d-lg-block">
                    <img class="img-fluid trnsparent-shadow" src="{{ asset('assets/images/integrations/tech.svg') }}" alt="BulkSMSBD Integration" width="280">
                </div>
            </div>
        </section>

        <!-- Sticky Quick-Nav Pills -->
        <div class="doc-quick-nav">
            <a href="#migration-guide" class="quick-pill"><i class="fas fa-shield-alt text-warning"></i> Migration Guide</a>
            <a href="#one_to_one" class="quick-pill"><i class="fas fa-paper-plane text-primary"></i> 1. Single SMS</a>
            <a href="#one_to_many" class="quick-pill"><i class="fas fa-users text-primary"></i> 2. One to Many</a>
            <a href="#many_to_many" class="quick-pill"><i class="fas fa-list text-primary"></i> 3. Many to Many</a>
            <a href="#balance_check" class="quick-pill"><i class="fas fa-wallet text-success"></i> 4. Balance Check</a>
            <a href="#delivery_report" class="quick-pill"><i class="fas fa-check-double text-info"></i> 5. Delivery Report</a>
            <a href="#sandbox" class="quick-pill"><i class="fas fa-terminal text-warning"></i> Live Sandbox</a>
            <a href="{{ route('public.modules.download', 'bulksmsbd') }}" class="quick-pill"><i class="fab fa-wordpress text-success"></i> Download Plugin</a>
        </div>

        <!-- SPECIAL COMPATIBILITY BANNER -->
        <div class="compatibility-banner" id="migration-guide">
            <span class="badge-pill-compat">
                <i class="fas fa-check-circle me-1"></i> 100% BulkSMSBD Drop-In Compatible
            </span>
            <h3>PROJECT: SOFTCENTS – BULKSMSBD API COMPATIBILITY GATEWAY</h3>
            <p>
                <strong>Customer শুধু ৩টি জিনিস পরিবর্তন করবেন:</strong> যদি আপনার সফটওয়্যার, ওয়ার্ডপ্রেস, উকমার্স বা সিআরএম-এ BulkSMSBD API ইন্টিগ্রেশন থাকে, তবে নতুন কোনো কোড লেখার প্রয়োজন নেই। শুধু নিচে দেওয়া ৩টি ভ্যালু পরিবর্তন করুন:
            </p>
            <div class="compat-steps">
                <div class="compat-step-card">
                    <div><span class="step-num">1</span><span class="step-title">API URL</span></div>
                    <span class="step-val">https://sms.softcents.com/api/smsapi</span>
                </div>
                <div class="compat-step-card">
                    <div><span class="step-num">2</span><span class="step-title">API Key</span></div>
                    <span class="step-val">আপনার Softcents API Key (Client Secret)</span>
                </div>
                <div class="compat-step-card">
                    <div><span class="step-num">3</span><span class="step-title">Sender ID</span></div>
                    <span class="step-val">আপনার অনুমোদিত Sender ID অথবা ভার্চুয়াল নম্বর</span>
                </div>
            </div>
            <div class="mt-3 pt-2 d-flex flex-wrap gap-2">
                <a href="{{ route('public.modules.download', 'bulksmsbd') }}" class="btn btn-light fw-bold btn-sm">
                    <i class="fab fa-wordpress me-1"></i> Download WordPress / WooCommerce Compatibility Plugin
                </a>
                <a href="#sandbox" class="btn btn-outline-light btn-sm">
                    <i class="fas fa-terminal me-1"></i> Open Test Sandbox
                </a>
            </div>
        </div>

        <!-- MODALS (Both data-bs-toggle & data-toggle supported) -->

        <!-- 1. One to Many JSON Modal -->
        <div id="modal_one_to_many_json" class="modal fade" tabindex="-1" aria-hidden="true">
            <div class="modal-dialog modal-lg modal-dialog-centered">
                <div class="modal-content">
                    <div class="modal-header">
                        <h4 class="modal-title"><i class="fas fa-code me-2"></i>Json Data Format (One to Many)</h4>
                        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal" data-dismiss="modal" aria-label="Close"></button>
                    </div>
                    <div class="modal-body position-relative">
                        <button class="code-copy-btn" onclick="copyModalCode('code_modal_one_many_json')">
                            <i class="far fa-copy me-1"></i> Copy
                        </button>
                        <pre><code id="code_modal_one_many_json">{
  "type": "post",
  "url": "https://sms.softcents.com/api/smsapi",
  "data": {
    "api_key": "YOUR_SOFTCENTS_API_KEY",
    "senderid": "YOUR_APPROVED_SENDER_ID",
    "number": "88017XXXXXXXX,88018XXXXXXXX,88019XXXXXXXX",
    "message": "Hello from Softcents BulkSMSBD API!"
  }
}</code></pre>
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal" data-dismiss="modal">Close</button>
                    </div>
                </div>
            </div>
        </div>

        <!-- 2. Many to Many JSON Modal -->
        <div id="modal_many_to_many_json" class="modal fade" tabindex="-1" aria-hidden="true">
            <div class="modal-dialog modal-lg modal-dialog-centered">
                <div class="modal-content">
                    <div class="modal-header">
                        <h4 class="modal-title"><i class="fas fa-code me-2"></i>Json Data Format (Many to Many)</h4>
                        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal" data-dismiss="modal" aria-label="Close"></button>
                    </div>
                    <div class="modal-body position-relative">
                        <button class="code-copy-btn" onclick="copyModalCode('code_modal_many_many_json')">
                            <i class="far fa-copy me-1"></i> Copy
                        </button>
                        <pre><code id="code_modal_many_many_json">{
  "type": "post",
  "url": "https://sms.softcents.com/api/smsapimany",
  "data": {
    "api_key": "YOUR_SOFTCENTS_API_KEY",
    "senderid": "YOUR_APPROVED_SENDER_ID",
    "messages": [
      {
        "to": "88017XXXXXXXX",
        "message": "Hello Rahim, your OTP is 4829."
      },
      {
        "to": "88018XXXXXXXX",
        "message": "Hello Karim, your order #1084 is confirmed."
      }
    ]
  }
}</code></pre>
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal" data-dismiss="modal">Close</button>
                    </div>
                </div>
            </div>
        </div>

        <!-- 3. One to Many PHP Modal -->
        <div id="modal_one_to_many_php" class="modal fade" tabindex="-1" aria-hidden="true">
            <div class="modal-dialog modal-lg modal-dialog-centered">
                <div class="modal-content">
                    <div class="modal-header">
                        <h4 class="modal-title"><i class="fab fa-php me-2"></i>PHP Source Code (One to Many)</h4>
                        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal" data-dismiss="modal" aria-label="Close"></button>
                    </div>
                    <div class="modal-body position-relative">
                        <button class="code-copy-btn" onclick="copyModalCode('code_modal_one_many_php')">
                            <i class="far fa-copy me-1"></i> Copy
                        </button>
                        <pre><code id="code_modal_one_many_php">&lt;?php
function sms_send() {
    $url = "https://sms.softcents.com/api/smsapi";
    $api_key = "YOUR_SOFTCENTS_API_KEY";
    $senderid = "YOUR_APPROVED_SENDER_ID";
    $number = "88017XXXXXXXX,88018XXXXXXXX";
    $message = "Test SMS check from Softcents";

    $data = [
        "api_key"  => $api_key,
        "senderid" => $senderid,
        "number"   => $number,
        "message"  => $message
    ];

    $ch = curl_init();
    curl_setopt($ch, CURLOPT_URL, $url);
    curl_setopt($ch, CURLOPT_POST, 1);
    curl_setopt($ch, CURLOPT_POSTFIELDS, $data);
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    curl_setopt($ch, CURLOPT_SSL_VERIFYPEER, false);
    $response = curl_exec($ch);
    curl_close($ch);

    return $response;
}

echo sms_send();
?&gt;</code></pre>
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal" data-dismiss="modal">Close</button>
                    </div>
                </div>
            </div>
        </div>

        <!-- 4. Many to Many PHP Modal -->
        <div id="modal_many_to_many_php" class="modal fade" tabindex="-1" aria-hidden="true">
            <div class="modal-dialog modal-lg modal-dialog-centered">
                <div class="modal-content">
                    <div class="modal-header">
                        <h4 class="modal-title"><i class="fab fa-php me-2"></i>PHP Source Code (Many to Many)</h4>
                        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal" data-dismiss="modal" aria-label="Close"></button>
                    </div>
                    <div class="modal-body position-relative">
                        <button class="code-copy-btn" onclick="copyModalCode('code_modal_many_many_php')">
                            <i class="far fa-copy me-1"></i> Copy
                        </button>
                        <pre><code id="code_modal_many_many_php">&lt;?php
function sms_send_many() {
    $url = "https://sms.softcents.com/api/smsapimany";
    $api_key = "YOUR_SOFTCENTS_API_KEY";
    $senderid = "YOUR_APPROVED_SENDER_ID";
    $messages = json_encode([
        [
            "to" => "88017XXXXXXXX",
            "message" => "First custom content"
        ],
        [
            "to" => "88018XXXXXXXX",
            "message" => "Second custom content"
        ]
    ]);

    $data = [
        "api_key"  => $api_key,
        "senderid" => $senderid,
        "messages" => $messages
    ];

    $ch = curl_init();
    curl_setopt($ch, CURLOPT_URL, $url);
    curl_setopt($ch, CURLOPT_POST, 1);
    curl_setopt($ch, CURLOPT_POSTFIELDS, $data);
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    curl_setopt($ch, CURLOPT_SSL_VERIFYPEER, false);
    $response = curl_exec($ch);
    curl_close($ch);

    return $response;
}

echo sms_send_many();
?&gt;</code></pre>
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal" data-dismiss="modal">Close</button>
                    </div>
                </div>
            </div>
        </div>

        <!-- 5. Credit Balance PHP Modal -->
        <div id="modal_credit_balance_php" class="modal fade" tabindex="-1" aria-hidden="true">
            <div class="modal-dialog modal-lg modal-dialog-centered">
                <div class="modal-content">
                    <div class="modal-header">
                        <h4 class="modal-title"><i class="fab fa-php me-2"></i>PHP Source Code (Credit Balance)</h4>
                        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal" data-dismiss="modal" aria-label="Close"></button>
                    </div>
                    <div class="modal-body position-relative">
                        <button class="code-copy-btn" onclick="copyModalCode('code_modal_credit_balance_php')">
                            <i class="far fa-copy me-1"></i> Copy
                        </button>
                        <pre><code id="code_modal_credit_balance_php">&lt;?php
function get_balance() {
    $url = "https://sms.softcents.com/api/getBalanceApi";
    $api_key = "YOUR_SOFTCENTS_API_KEY";
    $data = [
        "api_key" => $api_key
    ];

    $ch = curl_init();
    curl_setopt($ch, CURLOPT_URL, $url);
    curl_setopt($ch, CURLOPT_POST, 1);
    curl_setopt($ch, CURLOPT_POSTFIELDS, $data);
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    curl_setopt($ch, CURLOPT_SSL_VERIFYPEER, false);
    $response = curl_exec($ch);
    curl_close($ch);

    return $response;
}

echo get_balance();
?&gt;</code></pre>
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary btn-sm" data-bs-dismiss="modal" data-dismiss="modal">Close</button>
                    </div>
                </div>
            </div>
        </div>

        <!-- MAIN CONTENT CONTAINER -->
        <div class="invoice-container">
            
            <!-- Panel 1: API Code Example Links -->
            <div class="panel">
                <div class="panel-heading">
                    <h6><i class="fas fa-file-code text-primary me-2"></i> API Code Example</h6>
                </div>
                <div class="panel-body">
                    <strong>JSON data format :
                        <span class="warning-link" data-bs-toggle="modal" data-bs-target="#modal_one_to_many_json" data-toggle="modal" data-target="#modal_one_to_many_json">One to Many</span> |
                        <span class="warning-link" data-bs-toggle="modal" data-bs-target="#modal_many_to_many_json" data-toggle="modal" data-target="#modal_many_to_many_json">Many to Many</span>
                        <br>
                        PHP Source code :
                        <span class="warning-link" data-bs-toggle="modal" data-bs-target="#modal_one_to_many_php" data-toggle="modal" data-target="#modal_one_to_many_php">One to Many</span> |
                        <span class="warning-link" data-bs-toggle="modal" data-bs-target="#modal_many_to_many_php" data-toggle="modal" data-target="#modal_many_to_many_php">Many to Many</span>
                    </strong>
                </div>
            </div>

            <!-- Panel 2: Single SMS API -->
            <div class="panel">
                <div class="panel-heading">
                    <h6><i class="fas fa-paper-plane text-success me-2"></i> Single SMS API</h6>
                </div>
                <div class="panel-body">
                    <div class="alert_class alert-info d-flex align-items-center justify-content-between flex-wrap gap-2">
                        <div>
                            <strong>API URL (GET &amp; POST) </strong> : <span id="url_single_sms">https://sms.softcents.com/api/smsapi?api_key=(APIKEY)&amp;type=text&amp;number=(NUMBER)&amp;senderid=(Approved Sender ID)&amp;message=(Message Content)</span>
                        </div>
                        <button class="copy-inline-btn" onclick="copyText('https://sms.softcents.com/api/smsapi?api_key=(APIKEY)&type=text&number=(NUMBER)&senderid=(Approved Sender ID)&message=(Message Content)')">
                            <i class="far fa-copy me-1"></i> Copy URL
                        </button>
                    </div>
                </div>
            </div>

            <!-- Panel 3: Many SMS API -->
            <div class="panel">
                <div class="panel-heading">
                    <h6><i class="fas fa-mail-bulk text-info me-2"></i> Many SMS API</h6>
                </div>
                <div class="panel-body">
                    <div class="alert_class alert-info d-flex align-items-center justify-content-between flex-wrap gap-2">
                        <div>
                            <strong>API URL (GET &amp; POST) </strong> : <span id="url_many_sms">https://sms.softcents.com/api/smsapi?api_key=(APIKEY)&amp;senderid=(Approved Sender ID)&amp;messages=(Message Content)</span>
                        </div>
                        <button class="copy-inline-btn" onclick="copyText('https://sms.softcents.com/api/smsapi?api_key=(APIKEY)&senderid=(Approved Sender ID)&messages=(Message Content)')">
                            <i class="far fa-copy me-1"></i> Copy URL
                        </button>
                    </div>
                </div>
            </div>

            <!-- Table 1: Parameter Name Meaning/Value -->
            <div class="table-responsive">
                <table class="table table-bordered table-striped">
                    <thead>
                        <tr>
                            <th>Parameter Name</th>
                            <th>Meaning/Value</th>
                            <th>Required</th>
                            <th>Description</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr>
                            <td><code>api_key</code></td>
                            <td>API Key</td>
                            <td><span class="badge bg-danger">Yes</span></td>
                            <td>Your Softcents API Key (Secret Key) <span style="color: green; font-weight: bold;" class="api_key_single">XXXXXXXXXXXX</span></td>
                        </tr>
                        <tr>
                            <td><code>senderid</code></td>
                            <td>Approved Sender ID</td>
                            <td><span class="badge bg-danger">Yes</span></td>
                            <td>Your Approved Sender ID or Virtual Number <span style="color: green; font-weight: bold;" class="api_key_single">01XXXXXXXX</span></td>
                        </tr>
                        <tr>
                            <td><code>number</code></td>
                            <td>mobile number</td>
                            <td><span class="badge bg-danger">Yes</span></td>
                            <td>Exp: <code>88017XXXXXXXX,88018XXXXXXXX,88019XXXXXXXX...</code> (Single or comma-separated)</td>
                        </tr>
                        <tr>
                            <td><code>message</code></td>
                            <td>SMS body</td>
                            <td><span class="badge bg-danger">Yes</span></td>
                            <td>Please use URL encoding to send special characters like &amp;, $, @, % etc.</td>
                        </tr>
                        <tr>
                            <td><code>messages</code></td>
                            <td>SMS body (for Many SMS API)</td>
                            <td><span class="badge bg-danger">Yes</span></td>
                            <td>Mixed Phone Number and Message according to the JSON format <code>[{"to":"88017...","message":"..."}]</code></td>
                        </tr>
                        <tr>
                            <td><code>type</code></td>
                            <td>SMS Type</td>
                            <td><span class="badge bg-secondary">Optional</span></td>
                            <td><code>text</code> (Default English GSM) or <code>unicode</code> (Bengali / UTF-8)</td>
                        </tr>
                    </tbody>
                </table>
            </div>

            <hr class="my-4">

            <!-- Panel 4: Credit Balance API -->
            <div class="panel">
                <div class="panel-heading">
                    <h6>
                        <span><i class="fas fa-wallet text-warning me-2"></i> Credit Balance API</span>
                        <strong>
                            <span class="warning-link" data-bs-toggle="modal" data-bs-target="#modal_credit_balance_php" data-toggle="modal" data-target="#modal_credit_balance_php">PHP Source Code</span>
                        </strong>
                    </h6>
                </div>
                <div class="panel-body">
                    <div class="alert_class alert-info d-flex align-items-center justify-content-between flex-wrap gap-2">
                        <div>
                            <strong>API URL (GET &amp; POST) </strong> : <span>https://sms.softcents.com/api/getBalanceApi?api_key=(APIKEY)</span>
                        </div>
                        <button class="copy-inline-btn" onclick="copyText('https://sms.softcents.com/api/getBalanceApi?api_key=(APIKEY)')">
                            <i class="far fa-copy me-1"></i> Copy URL
                        </button>
                    </div>
                </div>
            </div>

            <!-- Panel 5: Delivery Report API (Bonus Feature) -->
            <div class="panel">
                <div class="panel-heading">
                    <h6>
                        <span><i class="fas fa-clipboard-check text-success me-2"></i> Delivery Report API</span>
                    </h6>
                </div>
                <div class="panel-body">
                    <div class="alert_class alert-info d-flex align-items-center justify-content-between flex-wrap gap-2">
                        <div>
                            <strong>API URL (GET &amp; POST) </strong> : <span>https://sms.softcents.com/api/getDeliveryReportApi?api_key=(APIKEY)&amp;message_id=(MESSAGE_ID)</span>
                        </div>
                        <button class="copy-inline-btn" onclick="copyText('https://sms.softcents.com/api/getDeliveryReportApi?api_key=(APIKEY)&message_id=(MESSAGE_ID)')">
                            <i class="far fa-copy me-1"></i> Copy URL
                        </button>
                    </div>
                </div>
            </div>

            <!-- Panel 6: Error / Success Code & Meaning Table -->
            <div class="panel">
                <div class="panel-heading">
                    <h6><i class="fas fa-exclamation-triangle text-danger me-2"></i> Error Success Code &amp; Meaning</h6>
                </div>
                <div class="panel-body p-0">
                    <div class="table-responsive m-0 border-0">
                        <table class="table table-bordered table-striped mb-0">
                            <thead>
                                <tr>
                                    <th style="width: 120px;">Code</th>
                                    <th>Meaning &amp; Description</th>
                                    <th style="width: 140px;">Status</th>
                                </tr>
                            </thead>
                            <tbody>
                                <tr class="table-success">
                                    <td><strong>202</strong></td>
                                    <td>SMS Submitted Successfully</td>
                                    <td><span class="badge bg-success">Success</span></td>
                                </tr>
                                <tr>
                                    <td><code>1002</code></td>
                                    <td>sender id not correct/sender id is disabled</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1003</code></td>
                                    <td>Please Required all fields/Contact Your System Administrator</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1005</code></td>
                                    <td>Internal Error</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1006</code></td>
                                    <td>Balance Validity Not Available</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1007</code></td>
                                    <td>Balance Insufficient</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1011</code></td>
                                    <td>User Id not found / Invalid API key</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1012</code></td>
                                    <td>Masking SMS must be sent in Bengali</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1013</code></td>
                                    <td>Sender Id has not found Gateway by api key</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1014</code></td>
                                    <td>Sender Type Name not found using this sender by api key</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1015</code></td>
                                    <td>Sender Id has not found Any Valid Gateway by api key</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1016</code></td>
                                    <td>Sender Type Name Active Price Info not found by this sender id</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1017</code></td>
                                    <td>Sender Type Name Price Info not found by this sender id</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1018</code></td>
                                    <td>The Owner of this (username) Account is disabled</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1019</code></td>
                                    <td>The (sender type name) Price of this (username) Account is disabled</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1020</code></td>
                                    <td>The parent of this account is not found.</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1021</code></td>
                                    <td>The parent active (sender type name) price of this account is not found.</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1031</code></td>
                                    <td>Your Account Not Verified, Please Contact Administrator..</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                                <tr>
                                    <td><code>1032</code></td>
                                    <td>ip Not whitelisted</td>
                                    <td><span class="badge bg-danger">Error</span></td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>

            <!-- PREVIOUS API VS NEW API ARCHITECTURAL COMPARISON -->
            <div class="panel border-primary mb-4 shadow-sm overflow-hidden">
                <div class="panel-heading bg-primary bg-opacity-10 d-flex justify-content-between align-items-center flex-wrap gap-2">
                    <h6 class="text-primary fw-bold m-0">
                        <i class="fas fa-balance-scale me-2"></i> আগের API (Softcents Native API) বনাম নতুন API (BulkSMSBD Compatibility API) তুলনামূলক বিবরণ
                    </h6>
                    <span class="badge bg-success text-white px-2 py-1"><i class="fas fa-check-circle me-1"></i>উভয় API-ই ১০০% সক্রিয় ও লাইভ</span>
                </div>
                <div class="panel-body p-0">
                    <div class="table-responsive m-0 border-0">
                        <table class="table table-bordered table-striped align-middle mb-0" style="font-size: 13.5px;">
                            <thead class="table-light">
                                <tr>
                                    <th style="width: 180px;">ফিচার / বিষয়</th>
                                    <th style="width: 320px;" class="text-primary"><i class="fas fa-server me-1"></i>আগের API (Softcents Native REST API)</th>
                                    <th style="width: 340px;" class="text-warning"><i class="fas fa-exchange-alt me-1"></i>নতুন API (BulkSMSBD Compatibility)</th>
                                    <th>মন্তব্য ও ব্যবহার ক্ষেত্র</th>
                                </tr>
                            </thead>
                            <tbody>
                                <tr>
                                    <td><strong>মূল উদ্দেশ্য (Target)</strong></td>
                                    <td>Softcents-এর নিজস্ব আধুনিক REST API (নতুন প্রজেক্ট বা অ্যাপের জন্য)</td>
                                    <td>BulkSMSBD থেকে Softcents-এ সহজে কোনো কোড পরিবর্তন ছাড়া সুইচ করার জন্য</td>
                                    <td><span class="badge bg-info text-dark">উদ্দেশ্যভিত্তিক ভিন্নতা</span></td>
                                </tr>
                                <tr>
                                    <td><strong>কোড পরিবর্তন (Code Changes)</strong></td>
                                    <td>Softcents-এর ফরম্যাট অনুযায়ী নতুন কোড লিখতে হয়</td>
                                    <td><strong>জিরো কোড পরিবর্তন</strong> (শুধু URL, API Key ও Sender ID বদলালেই চলে)</td>
                                    <td><span class="badge bg-success text-white">100% Drop-in</span></td>
                                </tr>
                                <tr>
                                    <td><strong>Send SMS Endpoint</strong></td>
                                    <td><code>POST https://sms.softcents.com/api/v1/send-sms</code></td>
                                    <td><code>GET/POST https://sms.softcents.com/api/smsapi</code><br><small class="text-muted">বা <code>/smsapi</code></small></td>
                                    <td><span class="badge bg-secondary">আলাদা রাউট</span></td>
                                </tr>
                                <tr>
                                    <td><strong>Balance Check Endpoint</strong></td>
                                    <td><code>GET/POST https://sms.softcents.com/api/v1/check-balance</code></td>
                                    <td><code>GET/POST https://sms.softcents.com/api/getBalanceApi</code><br><small class="text-muted">বা <code>/getBalanceApi</code></small></td>
                                    <td><span class="badge bg-secondary">আলাদা রাউট</span></td>
                                </tr>
                                <tr>
                                    <td><strong>Delivery Report Endpoint</strong></td>
                                    <td>ড্যাশবোর্ড রিপোর্ট ও ওয়েবহুক (Webhook)</td>
                                    <td><code>GET/POST https://sms.softcents.com/api/getDeliveryReportApi</code></td>
                                    <td><span class="badge bg-secondary">API রিপোর্ট</span></td>
                                </tr>
                                <tr>
                                    <td><strong>Authentication প্যারামিটার</strong></td>
                                    <td><code>clientId</code> + <code>clientSecret</code> (উভয় প্যারামিটার প্রয়োজন)</td>
                                    <td>শুধু <code>api_key</code> (Softcents Client Secret পেস্ট করলেই চলে)</td>
                                    <td><span class="badge bg-primary">সহজ অথেন্টিকেশন</span></td>
                                </tr>
                                <tr>
                                    <td><strong>মোবাইল নম্বর প্যারামিটার</strong></td>
                                    <td><code>mobile</code> (বা <code>phone</code>)</td>
                                    <td><code>number</code></td>
                                    <td>প্যারামিটার ফিল্ড ম্যাপড</td>
                                </tr>
                                <tr>
                                    <td><strong>মেসেজ টেক্সট প্যারামিটার</strong></td>
                                    <td><code>message</code></td>
                                    <td><code>message</code> (Single) / <code>messages</code> (Many SMS JSON)</td>
                                    <td>প্যারামিটার ফিল্ড ম্যাপড</td>
                                </tr>
                                <tr>
                                    <td><strong>Sender ID প্যারামিটার</strong></td>
                                    <td><code>senderId</code> (বা <code>sender_id</code>)</td>
                                    <td><code>senderid</code></td>
                                    <td>প্যারামিটার ফিল্ড ম্যাপড</td>
                                </tr>
                                <tr>
                                    <td><strong>সাকসেস রেসপন্স (Success JSON)</strong></td>
                                    <td><code>{"status": 200, "response_code": 1000, "success": true}</code></td>
                                    <td><code>{"response_code": 202, "message_id": 123456, "success": "SMS Sent Successfully"}</code></td>
                                    <td>পূর্বের স্ক্রিপ্ট রেসপন্স পার্সিং অক্ষত থাকে</td>
                                </tr>
                                <tr>
                                    <td><strong>ব্যালেন্স রেসপন্স (Balance JSON)</strong></td>
                                    <td><code>{"status": 200, "response_code": 1000, "balance": 150.00}</code></td>
                                    <td><code>{"response_code": 200, "balance": 150, "status": "success"}</code></td>
                                    <td>BulkSMSBD ফরম্যাট রেসপন্স</td>
                                </tr>
                                <tr>
                                    <td><strong>রেসপন্স কোড ফরম্যাট</strong></td>
                                    <td>Softcents নিজস্ব কোড (<code>1000</code> থেকে <code>1008</code>)</td>
                                    <td>BulkSMSBD কোড (<code>202</code>, <code>1002</code>, <code>1003</code>, <code>1007</code>, <code>1011</code>, <code>1032</code>)</td>
                                    <td>সফটওয়্যার নির্ভর সামঞ্জস্যতা</td>
                                </tr>
                                <tr>
                                    <td><strong>বর্তমান অবস্থা (Current Status)</strong></td>
                                    <td><span class="badge bg-success">১০০% অ্যাক্টিভ ও অপরিবর্তিত</span></td>
                                    <td><span class="badge bg-success">১০০% অ্যাক্টিভ ও লাইভ</span></td>
                                    <td>উভয় এপিআই সমান্তরালে সচল</td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>

            <!-- CODE SAMPLES SECTION (TABS) -->
            <div class="mt-4 pt-3">
                <h4 class="fw-bold mb-3"><i class="fas fa-laptop-code text-primary me-2"></i> Ready-to-use Code Snippets</h4>
                <ul class="nav nav-pills mb-3" id="snippetTabs" role="tablist">
                    <li class="nav-item" role="presentation">
                        <button class="nav-link active" id="tab-curl" data-bs-toggle="pill" data-bs-target="#content-curl" type="button" role="tab">cURL</button>
                    </li>
                    <li class="nav-item" role="presentation">
                        <button class="nav-link" id="tab-php" data-bs-toggle="pill" data-bs-target="#content-php" type="button" role="tab">PHP</button>
                    </li>
                    <li class="nav-item" role="presentation">
                        <button class="nav-link" id="tab-python" data-bs-toggle="pill" data-bs-target="#content-python" type="button" role="tab">Python</button>
                    </li>
                    <li class="nav-item" role="presentation">
                        <button class="nav-link" id="tab-nodejs" data-bs-toggle="pill" data-bs-target="#content-nodejs" type="button" role="tab">Node.js</button>
                    </li>
                    <li class="nav-item" role="presentation">
                        <button class="nav-link" id="tab-csharp" data-bs-toggle="pill" data-bs-target="#content-csharp" type="button" role="tab">C# (.NET)</button>
                    </li>
                </ul>

                <div class="tab-content" id="snippetTabsContent">
                    <!-- cURL -->
                    <div class="tab-pane fade show active" id="content-curl" role="tabpanel">
                        <div class="code-container">
                            <button class="code-copy-btn" onclick="copySnippet('code-curl')"><i class="far fa-copy me-1"></i> Copy</button>
                            <pre class="m-0"><code id="code-curl">curl -X POST "https://sms.softcents.com/api/smsapi" \
     -d "api_key=YOUR_SOFTCENTS_API_KEY" \
     -d "senderid=YOUR_APPROVED_SENDER_ID" \
     -d "number=8801700000000" \
     -d "message=Hello! Your OTP is 591823"</code></pre>
                        </div>
                    </div>
                    <!-- PHP -->
                    <div class="tab-pane fade" id="content-php" role="tabpanel">
                        <div class="code-container">
                            <button class="code-copy-btn" onclick="copySnippet('code-php')"><i class="far fa-copy me-1"></i> Copy</button>
                            <pre class="m-0"><code id="code-php">&lt;?php
$ch = curl_init();
curl_setopt($ch, CURLOPT_URL, "https://sms.softcents.com/api/smsapi");
curl_setopt($ch, CURLOPT_POST, 1);
curl_setopt($ch, CURLOPT_POSTFIELDS, http_build_query([
    'api_key'  => 'YOUR_SOFTCENTS_API_KEY',
    'senderid' => 'YOUR_APPROVED_SENDER_ID',
    'number'   => '8801700000000',
    'message'  => 'Hello! Your OTP is 591823'
]));
curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
$response = curl_exec($ch);
curl_close($ch);

$result = json_decode($response, true);
if ($result['response_code'] == 202) {
    echo "SMS Sent Successfully! ID: " . $result['message_id'];
}
?&gt;</code></pre>
                        </div>
                    </div>
                    <!-- Python -->
                    <div class="tab-pane fade" id="content-python" role="tabpanel">
                        <div class="code-container">
                            <button class="code-copy-btn" onclick="copySnippet('code-python')"><i class="far fa-copy me-1"></i> Copy</button>
                            <pre class="m-0"><code id="code-python">import requests

url = "https://sms.softcents.com/api/smsapi"
payload = {
    "api_key": "YOUR_SOFTCENTS_API_KEY",
    "senderid": "YOUR_APPROVED_SENDER_ID",
    "number": "8801700000000",
    "message": "Hello! Your OTP is 591823"
}
response = requests.post(url, data=payload)
print(response.json())</code></pre>
                        </div>
                    </div>
                    <!-- Node.js -->
                    <div class="tab-pane fade" id="content-nodejs" role="tabpanel">
                        <div class="code-container">
                            <button class="code-copy-btn" onclick="copySnippet('code-nodejs')"><i class="far fa-copy me-1"></i> Copy</button>
                            <pre class="m-0"><code id="code-nodejs">const axios = require('axios');

axios.post('https://sms.softcents.com/api/smsapi', {
    api_key: 'YOUR_SOFTCENTS_API_KEY',
    senderid: 'YOUR_APPROVED_SENDER_ID',
    number: '8801700000000',
    message: 'Hello! Your OTP is 591823'
}).then(response => {
    console.log(response.data);
}).catch(error => {
    console.error(error);
});</code></pre>
                        </div>
                    </div>
                    <!-- C# -->
                    <div class="tab-pane fade" id="content-csharp" role="tabpanel">
                        <div class="code-container">
                            <button class="code-copy-btn" onclick="copySnippet('code-csharp')"><i class="far fa-copy me-1"></i> Copy</button>
                            <pre class="m-0"><code id="code-csharp">using RestSharp;

var client = new RestClient("https://sms.softcents.com/api/smsapi");
var request = new RestRequest("", Method.Post);
request.AddParameter("api_key", "YOUR_SOFTCENTS_API_KEY");
request.AddParameter("senderid", "YOUR_APPROVED_SENDER_ID");
request.AddParameter("number", "8801700000000");
request.AddParameter("message", "Hello! Your OTP is 591823");

var response = await client.ExecuteAsync(request);
Console.WriteLine(response.Content);</code></pre>
                        </div>
                    </div>
                </div>
            </div>

            <!-- LIVE TEST SANDBOX -->
            <div id="sandbox" class="sandbox-card">
                <h4><i class="fas fa-vial text-primary me-2"></i> Live API Interactive Sandbox</h4>
                <p class="text-muted" style="font-size: 14px;">Test your Softcents BulkSMSBD API endpoint directly from this browser console.</p>
                <form id="sandboxForm" onsubmit="runSandboxTest(event)">
                    <div class="row g-3">
                        <div class="col-md-4">
                            <label class="form-label fw-semibold" style="font-size: 13px;">API Key (Client Secret)</label>
                            <input type="text" id="sb_api_key" class="form-control" placeholder="e.g. sec_xxxxxxxx" required>
                        </div>
                        <div class="col-md-4">
                            <label class="form-label fw-semibold" style="font-size: 13px;">Sender ID</label>
                            <input type="text" id="sb_senderid" class="form-control" placeholder="e.g. 017xxxxxxxx or Approved Brand" required>
                        </div>
                        <div class="col-md-4">
                            <label class="form-label fw-semibold" style="font-size: 13px;">Phone Number</label>
                            <input type="text" id="sb_number" class="form-control" placeholder="88017XXXXXXXX" required>
                        </div>
                        <div class="col-12">
                            <label class="form-label fw-semibold" style="font-size: 13px;">Message Content</label>
                            <textarea id="sb_message" rows="2" class="form-control" placeholder="Testing Softcents BulkSMSBD API compatibility..."></textarea>
                        </div>
                        <div class="col-12 d-flex gap-2">
                            <button type="submit" class="btn btn-primary btn-sm fw-bold">
                                <i class="fas fa-paper-plane me-1"></i> Send Test SMS (/smsapi)
                            </button>
                            <button type="button" onclick="runBalanceCheck()" class="btn btn-warning btn-sm fw-bold text-dark">
                                <i class="fas fa-wallet me-1"></i> Check Balance (/getBalanceApi)
                            </button>
                        </div>
                    </div>
                </form>

                <div id="sandboxResultBox" class="mt-3" style="display: none;">
                    <label class="form-label fw-semibold" style="font-size: 13px;">API Live Response:</label>
                    <div class="code-container p-3" style="border-radius: 8px;">
                        <pre id="sandboxResult" class="m-0" style="color: #38bdf8;"></pre>
                    </div>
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
function copyText(text) {
    if (navigator.clipboard && window.isSecureContext) {
        navigator.clipboard.writeText(text).then(() => {
            alert('URL copied to clipboard: ' + text);
        }).catch(() => fallbackCopy(text));
    } else {
        fallbackCopy(text);
    }
}

function copyModalCode(elementId) {
    const el = document.getElementById(elementId);
    if (!el) return;
    const text = el.innerText || el.textContent;
    copyText(text);
}

function copySnippet(elementId) {
    const el = document.getElementById(elementId);
    if (!el) return;
    const text = el.innerText || el.textContent;
    copyText(text);
}

function fallbackCopy(text) {
    const textArea = document.createElement("textarea");
    textArea.value = text;
    textArea.style.position = "fixed";
    textArea.style.left = "-999999px";
    document.body.appendChild(textArea);
    textArea.focus();
    textArea.select();
    try {
        document.execCommand('copy');
        alert('Copied to clipboard!');
    } catch (err) {
        prompt('Copy this text manually:', text);
    }
    document.body.removeChild(textArea);
}

function runSandboxTest(e) {
    e.preventDefault();
    const apiKey = document.getElementById('sb_api_key').value.trim();
    const senderid = document.getElementById('sb_senderid').value.trim();
    const number = document.getElementById('sb_number').value.trim();
    const message = document.getElementById('sb_message').value.trim();
    const resBox = document.getElementById('sandboxResultBox');
    const resEl = document.getElementById('sandboxResult');

    resBox.style.display = 'block';
    resEl.textContent = 'Calling https://sms.softcents.com/api/smsapi ...';

    fetch('/api/smsapi', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/x-www-form-urlencoded',
            'X-Requested-With': 'XMLHttpRequest'
        },
        body: new URLSearchParams({
            api_key: apiKey,
            senderid: senderid,
            number: number,
            message: message
        })
    })
    .then(r => r.json())
    .then(data => {
        resEl.textContent = JSON.stringify(data, null, 2);
    })
    .catch(err => {
        resEl.textContent = 'Request failed: ' + err.message;
    });
}

function runBalanceCheck() {
    const apiKey = document.getElementById('sb_api_key').value.trim();
    const resBox = document.getElementById('sandboxResultBox');
    const resEl = document.getElementById('sandboxResult');

    if (!apiKey) {
        alert('Please enter your API Key to check balance.');
        document.getElementById('sb_api_key').focus();
        return;
    }

    resBox.style.display = 'block';
    resEl.textContent = 'Calling https://sms.softcents.com/api/getBalanceApi ...';

    fetch('/api/getBalanceApi?api_key=' + encodeURIComponent(apiKey), {
        headers: { 'X-Requested-With': 'XMLHttpRequest' }
    })
    .then(r => r.json())
    .then(data => {
        resEl.textContent = JSON.stringify(data, null, 2);
    })
    .catch(err => {
        resEl.textContent = 'Request failed: ' + err.message;
    });
}

// Back to Top Handler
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
