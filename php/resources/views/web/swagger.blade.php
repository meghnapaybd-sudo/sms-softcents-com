@php
    $isSmsPanelSwagger = request()->is('swagger*');
@endphp
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta http-equiv="X-UA-Compatible" content="IE=edge">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ $isSmsPanelSwagger ? 'SMSPanel API Documentation | smspanel.softcents.com Swagger Replica' : 'Interactive Swagger REST API Documentation | Softcents SMS' }}</title>
    <link rel="shortcut icon" type="image/x-icon" href="{{ asset('assets/images/logo/favicon.png') }}">

    <!-- FontAwesome & Google Fonts -->
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=Fira+Code:wght@400;500&display=swap" rel="stylesheet">

    <!-- Swagger UI CSS (Local with CDN fallback) -->
    <link rel="stylesheet" href="{{ asset('assets/swagger/swagger-ui.min.css') }}" onerror="this.onerror=null;this.href='https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/5.11.0/swagger-ui.min.css';">

    <style>
        * {
            box-sizing: border-box;
        }
        body {
            margin: 0;
            padding: 0;
            background: #fafafa;
            font-family: 'Inter', -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            color: #1e293b;
        }

        /* Top Brand Navigation Bar */
        .swagger-topbar {
            background: #0f172a;
            border-bottom: 2px solid #2563eb;
            color: #ffffff;
            padding: 12px 24px;
            display: flex;
            align-items: center;
            justify-content: space-between;
            position: sticky;
            top: 0;
            z-index: 1000;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
        }
        .swagger-brand {
            display: flex;
            align-items: center;
            gap: 12px;
            text-decoration: none;
            color: #ffffff;
        }
        .swagger-brand img {
            height: 34px;
            display: block;
        }
        .swagger-brand-title {
            font-size: 17px;
            font-weight: 700;
            letter-spacing: -0.2px;
            color: #ffffff;
        }
        .swagger-brand-badge {
            background: rgba(37, 99, 235, 0.35);
            color: #60a5fa;
            border: 1px solid rgba(96, 165, 250, 0.4);
            font-size: 11.5px;
            padding: 2px 8px;
            border-radius: 20px;
            font-weight: 600;
            text-transform: uppercase;
        }
        .swagger-nav-links {
            display: flex;
            align-items: center;
            gap: 10px;
            flex-wrap: wrap;
        }
        .swagger-nav-btn {
            background: rgba(255, 255, 255, 0.1);
            color: #e2e8f0;
            border: 1px solid rgba(255, 255, 255, 0.2);
            padding: 6px 14px;
            border-radius: 6px;
            font-size: 13px;
            font-weight: 600;
            text-decoration: none;
            transition: all 0.2s ease;
            display: inline-flex;
            align-items: center;
            gap: 6px;
        }
        .swagger-nav-btn:hover {
            background: rgba(255, 255, 255, 0.25);
            color: #ffffff;
            border-color: rgba(255, 255, 255, 0.4);
        }
        .swagger-nav-btn.primary {
            background: #2563eb;
            border-color: #2563eb;
            color: #ffffff;
        }
        .swagger-nav-btn.primary:hover {
            background: #1d4ed8;
        }
        .swagger-nav-btn.warning {
            background: #f59e0b;
            border-color: #f59e0b;
            color: #0f172a;
        }
        .swagger-nav-btn.warning:hover {
            background: #d97706;
            color: #ffffff;
        }

        /* Announcement strip */
        .swagger-announcement {
            background: linear-gradient(90deg, #1e3a8a 0%, #2563eb 100%);
            color: #ffffff;
            padding: 10px 24px;
            font-size: 13.5px;
            display: flex;
            align-items: center;
            justify-content: space-between;
            flex-wrap: wrap;
            gap: 10px;
        }
        .swagger-announcement a {
            color: #fde047;
            font-weight: 700;
            text-decoration: underline;
        }

        /* Swagger UI Overrides & Styling */
        #swagger-ui {
            max-width: 1380px;
            margin: 0 auto;
            padding: 20px 24px 60px 24px;
        }
        .swagger-ui .topbar {
            display: none !important;
        }
        .swagger-ui .info {
            margin: 25px 0 30px 0;
        }
        .swagger-ui .info .title {
            font-family: 'Inter', sans-serif;
            font-weight: 800;
            color: #0f172a;
            font-size: 32px;
        }
        .swagger-ui .opblock.opblock-post {
            border-color: #2563eb;
            background: rgba(37, 99, 235, 0.04);
        }
        .swagger-ui .opblock.opblock-post .opblock-summary-method {
            background: #2563eb;
        }
        .swagger-ui .opblock.opblock-get {
            border-color: #059669;
            background: rgba(5, 150, 105, 0.04);
        }
        .swagger-ui .opblock.opblock-get .opblock-summary-method {
            background: #059669;
        }
        .swagger-ui .btn.execute {
            background-color: #2563eb;
            border-color: #2563eb;
            color: #fff;
            font-weight: 700;
            border-radius: 6px;
        }
        .swagger-ui .btn.execute:hover {
            background-color: #1d4ed8;
        }
        .swagger-ui .btn.authorize {
            border-color: #059669;
            color: #059669;
            border-radius: 6px;
            font-weight: 700;
        }
        .swagger-ui .btn.authorize svg {
            fill: #059669;
        }

        @media (max-width: 768px) {
            .swagger-topbar {
                padding: 10px 14px;
                flex-direction: column;
                align-items: flex-start;
                gap: 10px;
            }
            .swagger-nav-links {
                width: 100%;
                justify-content: flex-start;
            }
            .swagger-nav-btn {
                font-size: 11.5px;
                padding: 5px 10px;
            }
            #swagger-ui {
                padding: 10px 12px 40px 12px;
            }
        }
    </style>
</head>
<body>

    <!-- Top Navigation Header -->
    <header class="swagger-topbar">
        <a href="{{ route('home.index') }}" class="swagger-brand">
            <img src="{{ asset(get_option('general')['front_logo'] ?? 'web/img/logo.svg') }}" alt="Softcents SMS">
            <span class="swagger-brand-title">Softcents API</span>
            <span class="swagger-brand-badge">OpenAPI 3.0</span>
        </a>
        <div class="swagger-nav-links">
            <a href="{{ route('docs.index') }}" class="swagger-nav-btn">
                <i class="fas fa-book"></i> REST Docs
            </a>
            <a href="{{ route('bulksmsbd.doc') }}" class="swagger-nav-btn warning">
                <i class="fas fa-exchange-alt"></i> BulkSMSBD Doc
            </a>
            <a href="{{ route('smspanel.doc') }}" class="swagger-nav-btn info" style="background: rgba(2, 132, 199, 0.2); color: #38bdf8; border-color: rgba(56, 189, 248, 0.4);">
                <i class="fas fa-server"></i> SMSPanel Doc
            </a>
            <a href="{{ $isSmsPanelSwagger ? route('public.modules.download', 'smspanel') : route('public.modules.download', 'bulksmsbd') }}" class="swagger-nav-btn primary">
                <i class="fas fa-download"></i> {{ $isSmsPanelSwagger ? 'SMSPanel Plugin (.zip)' : 'BulkSMSBD Plugin (.zip)' }}
            </a>
            <a href="{{ route('login') }}" class="swagger-nav-btn">
                <i class="fas fa-sign-in-alt"></i> Console Login
            </a>
        </div>
    </header>

    <!-- Drop-In Banner -->
    <div class="swagger-announcement">
        <div>
            <i class="fas fa-check-circle me-1"></i>
            @if ($isSmsPanelSwagger)
                <strong>smspanel.softcents.com 100% Swagger Replica:</strong> Customer শুধু <code>API Base URL: https://sms.softcents.com/api/v2/SendSMS</code>, <code>ApiKey</code>, <code>ClientId</code> এবং <code>SenderId</code> ব্যবহার করবেন!
            @else
                <strong>100% Drop-In Compatible:</strong> Customer শুধু <code>API URL</code>, <code>ApiKey</code>/<code>api_key</code> এবং <code>SenderId</code> পরিবর্তন করবেন!
            @endif
        </div>
        <div>
            @if ($isSmsPanelSwagger)
                <a href="{{ route('smspanel.doc') }}" class="fw-bold text-white me-2"><i class="fas fa-book me-1"></i> SMSPanel Dedicated Documentation</a>
                <a href="{{ route('public.modules.download', 'smspanel') }}">
                    <i class="fab fa-wordpress me-1"></i> Download SMSPanel Plugin (.zip)
                </a>
            @else
                <a href="{{ route('bulksmsbd.doc') }}" class="fw-bold text-white me-2"><i class="fas fa-book me-1"></i> BulkSMSBD Dedicated Documentation</a>
                <a href="{{ route('public.modules.download', 'bulksmsbd') }}">
                    <i class="fab fa-wordpress me-1"></i> Download BulkSMSBD Plugin (.zip)
                </a>
            @endif
        </div>
    </div>

    <!-- Swagger UI Container -->
    <div id="swagger-ui"></div>

    <!-- Swagger UI Scripts (Local with CDN fallback) -->
    <script src="{{ asset('assets/swagger/swagger-ui-bundle.min.js') }}" onerror="loadSwaggerCdn()"></script>
    <script src="{{ asset('assets/swagger/swagger-ui-standalone-preset.min.js') }}"></script>

    <script>
        function loadSwaggerCdn() {
            var s1 = document.createElement('script');
            s1.src = 'https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/5.11.0/swagger-ui-bundle.min.js';
            s1.onload = function() {
                var s2 = document.createElement('script');
                s2.src = 'https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/5.11.0/swagger-ui-standalone-preset.min.js';
                s2.onload = initSwaggerUI;
                document.head.appendChild(s2);
            };
            document.head.appendChild(s1);
        }

        function initSwaggerUI() {
            window.ui = SwaggerUIBundle({
                @if ($isSmsPanelSwagger)
                urls: [
                    { url: "{{ url('/swagger/v1/swagger.json') }}", name: "SMSPanel v2 & v3 API (smspanel.softcents.com Replica)" },
                    { url: "{{ url('/api-docs/openapi.json') }}", name: "Softcents All-in-One API (REST + BulkSMSBD + Gateway)" }
                ],
                "urls.primaryName": "SMSPanel v2 & v3 API (smspanel.softcents.com Replica)",
                @else
                urls: [
                    { url: "{{ url('/api-docs/openapi.json') }}", name: "Softcents All-in-One API (REST + BulkSMSBD + Gateway)" },
                    { url: "{{ url('/swagger/v1/swagger.json') }}", name: "SMSPanel v2 & v3 API (smspanel.softcents.com Replica)" }
                ],
                "urls.primaryName": "Softcents All-in-One API (REST + BulkSMSBD + Gateway)",
                @endif
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout",
                displayRequestDuration: true,
                filter: true,
                docExpansion: "list",
                defaultModelsExpandDepth: 1,
                showExtensions: true,
                showCommonExtensions: true,
                tryItOutEnabled: true,
                persistAuthorization: true
            });
        }

        window.addEventListener('DOMContentLoaded', function() {
            if (typeof SwaggerUIBundle !== 'undefined') {
                initSwaggerUI();
            } else {
                loadSwaggerCdn();
            }
        });
    </script>
</body>
</html>
