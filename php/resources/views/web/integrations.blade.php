@extends('layouts.web.master')

@section('title', 'SMS Integration for Website & Applications | Softcents SMS')

@push('css')
<style>
    .header_section {
        background: #0948b3;
        background: linear-gradient(120deg, #0948b3 15% 50%, #0948b3f7 47% 100%);
        padding: 60px 0;
    }
    .header_section h1 {
        font-size: 2.8rem;
        font-weight: 700;
        color: #ffffff;
        line-height: 1.2;
    }
    .header_section p.lead {
        font-size: 1.15rem;
        color: rgba(255, 255, 255, 0.95);
        line-height: 1.7;
    }
    .single-service {
        margin-top: 30px;
        border-radius: 1rem;
        border: 1px solid #eeeeee !important;
        background: #ffffff;
    }
    .single-service h4, .single-service h2 {
        font-size: 1.8rem;
        font-weight: 700;
        color: #204666;
    }
    .trnsparent-shadow {
        -webkit-filter: drop-shadow(10px 10px 5px rgba(0, 0, 0, 0.25));
        filter: drop-shadow(10px 10px 5px rgba(0, 0, 0, 0.25));
    }
    .feature-section .link, .feature-section .link:hover {
        color: #204666;
        text-decoration: none;
    }
    .feature-section .icon-area img {
        height: 75px;
        width: 75px;
        object-fit: contain;
    }
    .intro-area .feature_list li, .service-section-wrap .feature_list li {
        line-height: 2;
        list-style: none;
    }
    .intro-area .feature_list li i {
        color: #f7a200;
    }
    .service-section-wrap .feature_list li i {
        color: #34d058;
    }
    .btn-brand-03 {
        background: #f7a200;
        border-color: #f7a200;
        color: #ffffff !important;
        font-weight: 600;
        padding: 10px 24px;
        border-radius: 6px;
        text-decoration: none;
        display: inline-block;
        transition: all 0.2s;
    }
    .btn-brand-03:hover {
        background: #e09400;
        border-color: #e09400;
        color: #ffffff !important;
    }
    .btn-brand-02 {
        background: #0948b3;
        border-color: #0948b3;
        color: #ffffff !important;
        font-weight: 600;
        padding: 9px 20px;
        border-radius: 6px;
        text-decoration: none;
        display: inline-block;
        transition: all 0.2s;
    }
    .btn-brand-02:hover {
        background: #073a91;
        border-color: #073a91;
        color: #ffffff !important;
    }
    .btn-outline-brand-02 {
        border: 2px solid #0948b3;
        color: #0948b3 !important;
        font-weight: 600;
        padding: 8px 18px;
        border-radius: 6px;
        text-decoration: none;
        display: inline-block;
        transition: all 0.2s;
    }
    .btn-outline-brand-02:hover {
        background: #0948b3;
        color: #ffffff !important;
    }
    .primary-bg {
        background: #0948b3 !important;
    }
    .ptb-60 {
        padding: 60px 0;
    }
    .secondary_color {
        color: #0948b3;
    }
    .support-cta {
        background: #ffffff;
    }
    .footer-cta {
        background: #0948b3;
    }
    .color-accent {
        color: #f7a200;
    }
</style>
@endpush

@section('main_content')
<!-- Header Banner Section (sms.bd style) -->
<section class="header_section page-banner">
    <div class="container">
        <div class="row align-items-center">
            <div class="col-lg-7">
                <div class="text-white">
                    <h1 class="display-3 fw-bold text-white">SMS Integration on your Application</h1>
                    <p class="lead py-3 text-justify">
                        Your business probably uses many different systems and tools. Our integrations make it easy for you to use Softcents SMS services in the tools you like. This helps you start quickly and without any hassle.
                    </p>
                    <div class="d-flex flex-wrap gap-2">
                        <a href="{{ route('register') }}" class="btn btn-brand-03 me-2">Get Started For Free</a>
                        <a href="{{ route('docs.index') }}" class="btn btn-outline-light">Explore REST Docs</a>
                    </div>
                </div>
            </div>
            <div class="col-lg-5">
                <div class="text-center d-none d-lg-block">
                    <img class="img-fluid trnsparent-shadow" src="{{ asset('assets/images/integrations/tech.svg') }}" alt="SMS Integration" width="400" height="500" title="SMS Integration on your Application" loading="lazy">
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Integration Cards Grid -->
<section class="feature-section py-5">
    <div class="container py-4">
        <div class="row justify-content-center">
            <div class="col-md-10">
                <div class="section-heading text-center mb-4">
                    <h2 class="fw-bold" style="color: #204666;">Integrate SMS On Your Application Easily</h2>
                    <p class="text-muted">Explore our awesome plugins, drop-in gateways, and SDKs to fasten your development experience</p>
                </div>
            </div>
        </div>
        <div class="row justify-content-center g-4">
            <!-- 1. REST API -->
            <div class="col-md-6 col-lg-4">
                <div class="border p-4 rounded h-100 d-flex flex-column justify-content-between single-service m-0">
                    <div>
                        <div class="mb-3 icon-area">
                            <img class="img-fluid" src="{{ asset('assets/images/integrations/rest-api.svg') }}" alt="REST API" width="75" height="75" loading="lazy">
                        </div>
                        <a href="{{ route('docs.index') }}" class="link"><h5 class="fw-bold">REST API</h5></a>
                        <p class="text-muted small">Easily add SMS features to your apps with our REST API. Send &amp; receive messages effortlessly for smoother communication in your projects.</p>
                    </div>
                    <div>
                        <a href="{{ route('docs.index') }}" class="btn btn-outline-secondary mt-3">Learn More <i class="fas fa-arrow-right ms-1"></i></a>
                    </div>
                </div>
            </div>

            <!-- 2. BulkSMSBD Gateway (Dedicated Page) -->
            <div class="col-md-6 col-lg-4">
                <div class="border p-4 rounded h-100 d-flex flex-column justify-content-between single-service m-0">
                    <div>
                        <div class="mb-3 icon-area">
                            <img class="img-fluid" src="{{ asset('assets/images/integrations/bulksmsbd.svg') }}" alt="BulkSMSBD Gateway" width="75" height="75" loading="lazy">
                        </div>
                        <a href="{{ route('bulksmsbd.doc') }}" class="link"><h5 class="fw-bold">BulkSMSBD Gateway (Dedicated)</h5></a>
                        <p class="text-muted small">100% drop-in alternative for bulksmsbd.net. Keep existing code unchanged, just update the API endpoint and connect instantly.</p>
                    </div>
                    <div>
                        <a href="{{ route('bulksmsbd.doc') }}" class="btn btn-outline-secondary mt-3">Open Dedicated Docs <i class="fas fa-arrow-right ms-1"></i></a>
                    </div>
                </div>
            </div>

            <!-- 3. SMSPanel Gateway (Dedicated Page) -->
            <div class="col-md-6 col-lg-4">
                <div class="border p-4 rounded h-100 d-flex flex-column justify-content-between single-service m-0">
                    <div>
                        <div class="mb-3 icon-area">
                            <img class="img-fluid" src="{{ asset('assets/images/integrations/smspanel.svg') }}" alt="SMSPanel Gateway" width="75" height="75" loading="lazy">
                        </div>
                        <a href="{{ route('smspanel.doc') }}" class="link"><h5 class="fw-bold">SMSPanel Gateway (Dedicated)</h5></a>
                        <p class="text-muted small">100% ASP.NET &amp; REST replica of smspanel.softcents.com. Supports single/bulk SMS, Masking/Non-Masking balance, and Swagger UI.</p>
                    </div>
                    <div>
                        <a href="{{ route('smspanel.doc') }}" class="btn btn-outline-secondary mt-3">Open Dedicated Docs <i class="fas fa-arrow-right ms-1"></i></a>
                    </div>
                </div>
            </div>

            <!-- 4. WordPress Plugin -->
            <div class="col-md-6 col-lg-4">
                <div class="border p-4 rounded h-100 d-flex flex-column justify-content-between single-service m-0">
                    <div>
                        <div class="mb-3 icon-area">
                            <img class="img-fluid" src="{{ asset('assets/images/integrations/wordpress.svg') }}" alt="WordPress Plugin" width="75" height="75" loading="lazy">
                        </div>
                        <a href="{{ route('public.modules.download', 'wordpress') }}" class="link"><h5 class="fw-bold">WordPress &amp; WooCommerce</h5></a>
                        <p class="text-muted small">Boost your WordPress site with our SMS plugin. Order alerts, OTP verification, customer notifications, and automated status triggers.</p>
                    </div>
                    <div>
                        <a href="{{ route('public.modules.download', 'wordpress') }}" class="btn btn-outline-secondary mt-3">Download Plugin <i class="fas fa-download ms-1"></i></a>
                    </div>
                </div>
            </div>

            <!-- 5. Laravel Package -->
            <div class="col-md-6 col-lg-4">
                <div class="border p-4 rounded h-100 d-flex flex-column justify-content-between single-service m-0">
                    <div>
                        <div class="mb-3 icon-area">
                            <img class="img-fluid" src="{{ asset('assets/images/integrations/laravel.svg') }}" alt="Laravel Package" width="75" height="75" loading="lazy">
                        </div>
                        <a href="{{ route('docs.index') }}#sdks" class="link"><h5 class="fw-bold">Laravel Package</h5></a>
                        <p class="text-muted small">Make SMS a breeze in your Laravel projects. Clean Facade, notifications channel, and queue worker integration.</p>
                    </div>
                    <div>
                        <a href="{{ route('docs.index') }}#sdks" class="btn btn-outline-secondary mt-3">Learn More <i class="fas fa-arrow-right ms-1"></i></a>
                    </div>
                </div>
            </div>

            <!-- 6. WHMCS Module -->
            <div class="col-md-6 col-lg-4">
                <div class="border p-4 rounded h-100 d-flex flex-column justify-content-between single-service m-0">
                    <div>
                        <div class="mb-3 icon-area">
                            <img class="img-fluid" src="{{ asset('assets/images/integrations/whmcs.svg') }}" alt="WHMCS Module" width="75" height="75" loading="lazy">
                        </div>
                        <a href="{{ route('public.modules.download', 'whmcs') }}" class="link"><h5 class="fw-bold">WHMCS Module</h5></a>
                        <p class="text-muted small">Improve message delivery in WHMCS with our addon. Automated invoice due reminders, ticket updates, and client welcome SMS.</p>
                    </div>
                    <div>
                        <a href="{{ route('public.modules.download', 'whmcs') }}" class="btn btn-outline-secondary mt-3">Download Addon <i class="fas fa-download ms-1"></i></a>
                    </div>
                </div>
            </div>

            <!-- 6b. WHMCS Provisioning Server Module -->
            <div class="col-md-6 col-lg-4">
                <div class="border p-4 rounded h-100 d-flex flex-column justify-content-between single-service m-0">
                    <div>
                        <div class="mb-3 icon-area">
                            <img class="img-fluid" src="{{ asset('assets/images/integrations/whmcs.svg') }}" alt="WHMCS Provisioning Module" width="75" height="75" loading="lazy">
                        </div>
                        <a href="{{ route('public.modules.download', 'whmcs-provisioning') }}" class="link"><h5 class="fw-bold">WHMCS Provisioning Module</h5></a>
                        <p class="text-muted small">Sell Bulk SMS packages, resellers, Sender IDs &amp; wallet top-ups directly through WHMCS with auto-provisioning, renewal credits &amp; SSO.</p>
                    </div>
                    <div>
                        <a href="{{ route('public.modules.download', 'whmcs-provisioning') }}" class="btn btn-outline-secondary mt-3">Download Server Module <i class="fas fa-download ms-1"></i></a>
                    </div>
                </div>
            </div>

            <!-- 7. NopCommerce Plugin -->
            <div class="col-md-6 col-lg-4">
                <div class="border p-4 rounded h-100 d-flex flex-column justify-content-between single-service m-0">
                    <div>
                        <div class="mb-3 icon-area">
                            <img class="img-fluid" src="{{ asset('assets/images/integrations/nopcommerce.svg') }}" alt="NopCommerce Plugin" width="75" height="75" loading="lazy">
                        </div>
                        <span class="link"><h5 class="fw-bold">NopCommerce Plugin</h5></span>
                        <p class="text-muted small">Upgrade your nopCommerce site with real-time SMS notifications. Enhance user interaction with automated order and delivery alerts.</p>
                    </div>
                    <div>
                        <a href="{{ route('docs.index') }}#crm-modules" class="btn btn-outline-secondary mt-3">Learn More <i class="fas fa-arrow-right ms-1"></i></a>
                    </div>
                </div>
            </div>

            <!-- 8. Interactive Swagger UI -->
            <div class="col-md-6 col-lg-4">
                <div class="border p-4 rounded h-100 d-flex flex-column justify-content-between single-service m-0">
                    <div>
                        <div class="mb-3 icon-area">
                            <img class="img-fluid" src="{{ asset('assets/images/integrations/development.svg') }}" alt="Interactive Swagger" width="75" height="75" loading="lazy">
                        </div>
                        <a href="{{ route('swagger.html') }}" class="link"><h5 class="fw-bold">Interactive Swagger UI</h5></a>
                        <p class="text-muted small">Live interactive OpenAPI documentation. Test endpoints, review request bodies, and check carrier responses directly from your browser.</p>
                    </div>
                    <div>
                        <a href="{{ route('swagger.html') }}" target="_blank" class="btn btn-outline-secondary mt-3">Open Swagger UI <i class="fas fa-bolt ms-1"></i></a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Why Integrate Section (sms.bd style) -->
<section class="py-5 bg-light intro-area">
    <div class="container">
        <div class="align-items-center justify-content-between px-3 py-4 row">
            <div class="col-md-12 col-lg-7">
                <div class="section-heading">
                    <h2 class="fw-bold"><span class="secondary_color">Why Integrate</span> with Softcents SMS?</h2>
                    <p class="text-muted">
                        Integrating with Softcents SMS unlocks lots of benefits, enhancing your communication strategy and providing a seamless experience for your users. Here are compelling reasons to integrate with us:
                    </p>
                    <ul class="p-0 feature_list">
                        <li><i class="fas fa-bullhorn me-2"></i> Powerful SMS gateway capable of delivering thousands of messages within seconds.</li>
                        <li><i class="fas fa-bullhorn me-2"></i> RESTful API ensures seamless integration with clean RFC JSON responses.</li>
                        <li><i class="fas fa-bullhorn me-2"></i> 100% BulkSMSBD and SMSPanel compatibility with dedicated documentation.</li>
                        <li><i class="fas fa-bullhorn me-2"></i> Simplify SMS functionality on your WordPress and WooCommerce sites with one click.</li>
                        <li><i class="fas fa-bullhorn me-2"></i> Supercharge your Laravel applications with purpose-built SDKs and Queue workers.</li>
                        <li><i class="fas fa-bullhorn me-2"></i> WHMCS SMS Notification Module ensures instant alerts between staff and clients.</li>
                    </ul>
                    <a href="{{ route('register') }}" class="btn btn-outline-brand-02 mt-3"><i class="fas fa-user-plus me-1"></i> Free Signup Bonus</a>
                </div>
            </div>
            <div class="col-md-12 col-lg-5">
                <div class="text-center text-md-start d-none d-lg-block">
                    <img src="{{ asset('assets/images/integrations/development.svg') }}" alt="Why Integrate" class="img-fluid" width="400" height="400" title="Why Integrate with Softcents SMS?" loading="lazy">
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Primary BG CTA Strip (sms.bd style) -->
<section class="primary-bg py-5 text-white" style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;">
    <div class="container">
        <div class="text-center">
            <h3 class="fw-bold text-white mb-2">Try Softcents SMS Gateway Now For Free</h3>
            <p class="lead text-white-50 mb-4">Join us today to begin your SMS journey. No contracts, no setup fees, and no credit card required. Get started hassle-free!</p>
            <a href="{{ route('register') }}" class="btn btn-brand-03">Register Now</a>
        </div>
    </div>
</section>

<!-- Detail Section 1: REST API -->
<section class="ptb-60 service-section-wrap bg-light">
    <div class="container">
        <div class="align-items-center row">
            <div class="col-md-5">
                <div class="text-center">
                    <img class="img-fluid mb-3" src="{{ asset('assets/images/integrations/rest-api.svg') }}" alt="REST API" width="300" height="250" loading="lazy">
                </div>
            </div>
            <div class="col-md-7">
                <div class="single-service p-4">
                    <div class="service-header mb-3">
                        <h2 class="fw-bold">REST API For Easy Integration</h2>
                    </div>
                    <p class="text-justify text-muted">Our SMS API is the easiest to use and comes with clear instructions. Find out how to send and receive text messages through API using Curl, PHP, C#, Java, Python, Javascript and more. Just sign up to get your API key and read our guide to start using it.</p>
                    <ul class="p-0 feature_list">
                        <li><i class="fas fa-check me-2"></i> Easily send SMS messages from your application with instant delivery.</li>
                        <li><i class="fas fa-check me-2"></i> Schedule SMS messages for future delivery and recurring reminders.</li>
                        <li><i class="fas fa-check me-2"></i> Check your account balance through the API in real time.</li>
                        <li><i class="fas fa-check me-2"></i> Send SMS in bulk with comma-separated recipients for efficient communication.</li>
                        <li><i class="fas fa-check me-2"></i> Choose between masking and non-masking options for sender identification.</li>
                    </ul>
                    <div class="mt-4 d-flex gap-2 flex-wrap">
                        <a href="{{ route('docs.index') }}" class="btn btn-brand-02"><i class="fas fa-file-alt me-1"></i> Read REST API Docs</a>
                        <a href="{{ route('swagger.html') }}" target="_blank" class="btn btn-outline-brand-02"><i class="fas fa-bolt me-1"></i> Interactive Swagger UI</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Detail Section 2: BulkSMSBD Drop-In Gateway (Dedicated Page) -->
<section class="ptb-60 service-section-wrap">
    <div class="container">
        <div class="row flex-md-row-reverse align-items-center">
            <div class="col-md-5">
                <div class="text-center">
                    <img class="img-fluid mb-3" src="{{ asset('assets/images/integrations/bulksmsbd.svg') }}" alt="BulkSMSBD" width="260" height="260" loading="lazy">
                </div>
            </div>
            <div class="col-md-7">
                <div class="single-service p-4">
                    <div class="service-header mb-3">
                        <span class="badge bg-warning text-dark px-2 py-1 mb-2">Dedicated Documentation Page</span>
                        <h2 class="fw-bold">100% BulkSMSBD Drop-In Gateway</h2>
                    </div>
                    <p class="text-justify text-muted">Migrate from <code>bulksmsbd.net</code> to Softcents SMS in under 60 seconds with zero code rewriting. Parameters, responses, and status codes are 100% identical. Works instantly with existing plugins (WP SMS, Digits, Forminator, custom ERPs).</p>
                    <ul class="p-0 feature_list">
                        <li><i class="fas fa-check me-2"></i> Single SMS: <code>https://sms.softcents.com/api/smsapi</code></li>
                        <li><i class="fas fa-check me-2"></i> Bulk SMS: <code>https://sms.softcents.com/api/smsapimany</code></li>
                        <li><i class="fas fa-check me-2"></i> Balance Check: <code>https://sms.softcents.com/api/getBalanceApi</code></li>
                        <li><i class="fas fa-check me-2"></i> Delivery Report: <code>https://sms.softcents.com/api/getDeliveryReportApi</code></li>
                    </ul>
                    <div class="mt-4 d-flex gap-2 flex-wrap">
                        <a href="{{ route('bulksmsbd.doc') }}" class="btn btn-brand-02"><i class="fas fa-external-link-alt me-1"></i> View Dedicated BulkSMSBD Docs</a>
                        <a href="{{ route('public.modules.download', 'bulksmsbd') }}" class="btn btn-outline-brand-02"><i class="fas fa-download me-1"></i> Download Plugin (.zip)</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Detail Section 3: SMSPanel Gateway (Dedicated Page) -->
<section class="ptb-60 service-section-wrap bg-light">
    <div class="container">
        <div class="align-items-center row">
            <div class="col-md-5">
                <div class="text-center">
                    <img class="img-fluid mb-3" src="{{ asset('assets/images/integrations/smspanel.svg') }}" alt="SMSPanel Gateway" width="260" height="260" loading="lazy">
                </div>
            </div>
            <div class="col-md-7">
                <div class="single-service p-4">
                    <div class="service-header mb-3">
                        <span class="badge bg-info text-dark px-2 py-1 mb-2">Dedicated Documentation Page</span>
                        <h2 class="fw-bold">SMSPanel Gateway (smspanel.softcents.com Replica)</h2>
                    </div>
                    <p class="text-justify text-muted">100% Drop-In replacement for <code>smspanel.softcents.com</code> and ASP.NET SMS gateways. Unified credentials allow your ClientId and ApiKey to authenticate seamlessly across all gateways.</p>
                    <ul class="p-0 feature_list">
                        <li><i class="fas fa-check me-2"></i> Single SMS: <code>https://sms.softcents.com/api/v2/SendSMS</code></li>
                        <li><i class="fas fa-check me-2"></i> Bulk SMS: <code>https://sms.softcents.com/api/v2/SendBulkSMS</code></li>
                        <li><i class="fas fa-check me-2"></i> Balance: <code>https://sms.softcents.com/api/v2/Balance</code></li>
                        <li><i class="fas fa-check me-2"></i> Dedicated Swagger UI at <code>https://sms.softcents.com/swagger/index.html</code></li>
                    </ul>
                    <div class="mt-4 d-flex gap-2 flex-wrap">
                        <a href="{{ route('smspanel.doc') }}" class="btn btn-brand-02"><i class="fas fa-external-link-alt me-1"></i> View Dedicated SMSPanel Docs</a>
                        <a href="{{ route('swagger.html') }}" target="_blank" class="btn btn-brand-03"><i class="fas fa-bolt me-1"></i> Swagger UI</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Detail Section 4: WordPress -->
<section class="ptb-60 service-section-wrap">
    <div class="container">
        <div class="row flex-md-row-reverse align-items-center">
            <div class="col-md-5">
                <div class="text-center">
                    <img class="img-fluid mb-3" src="{{ asset('assets/images/integrations/wordpress.svg') }}" width="300" height="260" alt="WordPress" loading="lazy">
                </div>
            </div>
            <div class="col-md-7">
                <div class="single-service p-4">
                    <div class="service-header mb-3">
                        <h2 class="fw-bold">One Click WordPress &amp; WooCommerce Plugin Setup</h2>
                    </div>
                    <p class="text-justify text-muted">Easily integrate SMS capabilities into your WordPress site using the Softcents SMS WordPress Plugin. Seamlessly enhance communication on your WordPress and WooCommerce platforms. Send individual order notifications or broadcast bulk SMS with ease.</p>
                    <ul class="p-0 feature_list">
                        <li><i class="fas fa-check me-2"></i> Seamlessly integrate SMS notifications with WooCommerce for real-time order updates.</li>
                        <li><i class="fas fa-check me-2"></i> Instantly notify store administrator on new order creation to enhance customer service.</li>
                        <li><i class="fas fa-check me-2"></i> Launch targeted marketing campaigns to your customer lists with just one click.</li>
                        <li><i class="fas fa-check me-2"></i> Send automated SMS OTP verification for logins and customer registrations.</li>
                    </ul>
                    <div class="mt-4 d-flex gap-2 flex-wrap">
                        <a href="{{ route('public.modules.download', 'wordpress') }}" class="btn btn-brand-02"><i class="fab fa-wordpress me-1"></i> Download Plugin (.zip)</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Detail Section 5: Laravel -->
<section class="ptb-60 service-section-wrap bg-light">
    <div class="container">
        <div class="align-items-center row">
            <div class="col-md-5">
                <div class="text-center">
                    <img class="img-fluid mb-3" src="{{ asset('assets/images/integrations/laravel.svg') }}" alt="Laravel Package" width="300" height="260" loading="lazy">
                </div>
            </div>
            <div class="col-md-7">
                <div class="single-service p-4">
                    <div class="service-header mb-3">
                        <h2 class="fw-bold">Seamless Laravel Package Installation</h2>
                    </div>
                    <p class="text-justify text-muted">Supercharge your Laravel applications by seamlessly integrating with Softcents SMS! Effortlessly send SMS messages, notifications, and alerts, enhancing user engagement and overall user experience.</p>
                    <ul class="p-0 feature_list">
                        <li><i class="fas fa-check me-2"></i> Easily integrate into your Laravel application with minimal effort.</li>
                        <li><i class="fas fa-check me-2"></i> Send SMS messages from anywhere using <code>SoftcentsSms::send()</code> Facade.</li>
                        <li><i class="fas fa-check me-2"></i> Configure and customize SMS settings effortlessly in your <code>.env</code> file.</li>
                        <li><i class="fas fa-check me-2"></i> Native support for Laravel Queue workers for asynchronous fast delivery.</li>
                    </ul>
                    <div class="mt-4 d-flex gap-2 flex-wrap">
                        <a href="{{ route('public.sdks.download', 'laravel') }}" class="btn btn-brand-02"><i class="fas fa-download me-1"></i> Download Laravel SDK (.zip)</a>
                        <a href="{{ route('public.sdks.download', 'php') }}" class="btn btn-outline-brand-02"><i class="fab fa-php me-1"></i> PHP SDK</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Detail Section 6: WHMCS -->
<section class="ptb-60 service-section-wrap">
    <div class="container">
        <div class="row flex-md-row-reverse align-items-center">
            <div class="col-md-5">
                <div class="text-center">
                    <img class="img-fluid mb-3" src="{{ asset('assets/images/integrations/whmcs.svg') }}" alt="WHMCS Module" width="300" height="260" loading="lazy">
                </div>
            </div>
            <div class="col-md-7">
                <div class="single-service p-4">
                    <div class="service-header mb-3">
                        <h2 class="fw-bold">Simplified WHMCS Module Integration</h2>
                    </div>
                    <p class="text-justify text-muted">The WHMCS SMS Notification Module by Softcents revolutionizes communication within WHMCS. Tailored to seamlessly integrate with WHMCS, this versatile module keeps clients and administrators informed at every crucial juncture.</p>
                    <ul class="p-0 feature_list">
                        <li><i class="fas fa-check me-2"></i> Automated Invoice Creation &amp; Payment Reminder SMS alerts.</li>
                        <li><i class="fas fa-check me-2"></i> Hosting Account Setup &amp; Package Change Notifications.</li>
                        <li><i class="fas fa-check me-2"></i> Domain Registration and Renewal Alerts.</li>
                        <li><i class="fas fa-check me-2"></i> Support Ticket Opened, Answered and Closed Alerts.</li>
                    </ul>
                    <div class="mt-4 d-flex gap-2 flex-wrap">
                        <a href="{{ route('public.modules.download', 'whmcs') }}" class="btn btn-brand-02"><i class="fas fa-download me-1"></i> Download WHMCS Addon (.zip)</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</section>

<!-- Support CTA (sms.bd style) -->
<section class="ptb-60 support-cta bg-white">
    <div class="container">
        <div class="row justify-content-center">
            <div class="col-lg-8 col-xl-9">
                <div class="support-cta-wrapper text-center">
                    <div class="mb-3">
                        <img src="{{ asset('assets/images/integrations/support.svg') }}" alt="Support" width="100" height="100">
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
@endsection
