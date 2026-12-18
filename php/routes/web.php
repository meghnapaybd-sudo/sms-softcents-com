<?php

use App\Library\PipraPay;
use App\Http\Controllers as Web;
use App\Models\Gateway;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\Route;

require __DIR__ . '/auth.php';

Route::get('/', [Web\WebController::class, 'index'])->name('home.index');

// Single Sign-On (SSO) receiver for WHMCS
Route::get('/sso', [Web\SsoController::class, 'login'])->name('sso.login');
Route::post('/newsletter', [WEB\WebController::class, 'newsletter'])->name('home.newsletter');

Route::get('/about-us', [Web\SoftcentsAboutController::class, 'index'])->name('about.index');
Route::resource('blogs', Web\SoftcentsBlogController::class)->only('index', 'show', 'store');

Route::get('/contact-us', [Web\SoftcentsContactController::class, 'index'])->name('contact.index');
Route::post('/contact/store', [Web\SoftcentsContactController::class, 'store'])->name('contact.store');
Route::get('/term/services', [Web\SoftcentsServiceController::class, 'index'])->name('services.index');
Route::get('/services/{id}', [Web\SoftcentsServiceController::class, 'show'])->name('services.show');

Route::get('/privacy', [Web\SoftcentsPolicyController::class, 'privacy'])->name('privacy.index');

Route::get('/refund', [Web\SoftcentsPolicyController::class, 'refund'])->name('refund.index');

// Public Developer API Documentation & Swagger UI
Route::get('/docs', [Web\SoftcentsDocsController::class, 'index'])->name('docs.index');
Route::get('/documentation', [Web\SoftcentsDocsController::class, 'index'])->name('documentation.index');
Route::get('/developer-options', [Web\SoftcentsDocsController::class, 'index'])->name('public.developer-options');
Route::get('/integrations', [Web\SoftcentsDocsController::class, 'integrations'])->name('integrations.index');

// Interactive Swagger Documentation URLs
Route::get('/api-docs', [Web\SoftcentsDocsController::class, 'swagger'])->name('api-docs.swagger');
Route::get('/swagger', [Web\SoftcentsDocsController::class, 'swagger'])->name('swagger.index');
Route::get('/swagger/index.html', [Web\SoftcentsDocsController::class, 'swagger'])->name('swagger.html');
Route::get('/api-docs/openapi.json', [Web\SoftcentsDocsController::class, 'openapiJson'])->name('api-docs.json');
Route::get('/swagger.json', [Web\SoftcentsDocsController::class, 'openapiJson']);
Route::get('/swagger/v1/swagger.json', [Web\SoftcentsDocsController::class, 'smspanelSwaggerJson'])->name('smspanel.swagger.json');

// SMSPanel v2 & v3 Compatibility Routes (smspanel.softcents.com replica)
Route::match(['get', 'post'], '/api/v2/SendSMS', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'sendSms']);
Route::match(['get', 'post'], '/api/v2/SendBulkSMS', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'sendBulkSms']);
Route::match(['get', 'post'], '/api/v3/SendSMS', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'sendSms']);
Route::match(['get', 'post'], '/api/v3/SendBulkSMS', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'sendBulkSms']);
Route::match(['get', 'post'], '/api/v2/Balance', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'balance']);
Route::get('/api/v2/SenderId', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'senderIds']);
Route::get('/api/v2/SMS/Status', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'smsStatus']);
Route::get('/api/v2/MessageStatus', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'smsStatus']);

Route::get('/download-module/{type}', [Web\SoftcentsDocsController::class, 'downloadModule'])->name('public.modules.download');
Route::get('/download-sdk/{type}', [Web\SoftcentsDocsController::class, 'downloadSdk'])->name('public.sdks.download');
Route::get('/download-extension/{browser}', [Web\SoftcentsDocsController::class, 'downloadExtension'])->name('public.extensions.download');

// BulkSMSBD 100% Documentation Replica
Route::match(['get', 'post'], '/bulksms-api-bangladesh.php', [Web\SoftcentsDocsController::class, 'bulksmsbdDoc'])->name('bulksmsbd.doc');
Route::match(['get', 'post'], '/bulksms-api-bangladesh', [Web\SoftcentsDocsController::class, 'bulksmsbdDoc'])->name('bulksmsbd.doc.slug');

// SMSPanel 100% Documentation Replica
Route::match(['get', 'post'], '/smspanel-api-bangladesh.php', [Web\SoftcentsDocsController::class, 'smspanelDoc'])->name('smspanel.doc');
Route::match(['get', 'post'], '/smspanel-api-bangladesh', [Web\SoftcentsDocsController::class, 'smspanelDoc'])->name('smspanel.doc.slug');
Route::match(['get', 'post'], '/smspanel-api', [Web\SoftcentsDocsController::class, 'smspanelDoc']);

// Root BulkSMSBD API Compatibility Aliases
Route::match(['get', 'post'], '/smsapi', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'smsApi']);
Route::match(['get', 'post'], '/smsapimany', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'smsApi']);
Route::match(['get', 'post'], '/getBalanceApi', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'getBalanceApi']);
Route::match(['get', 'post'], '/getDeliveryReportApi', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'getDeliveryReportApi']);

Route::get('/send-sms', function () {
    return response()->json(['success' => false, 'message' => 'The feature is disabled.']);
});

Route::post('/pipra-pay/webhook', [PipraPay::class, 'webhook'])->name('pipra-pay.webhook');
Route::post('/pipra-pay/webhook/plan', [PipraPay::class, 'webhookPlan'])->name('pipra-pay.webhook.plan');
Route::post('/pipra-pay/webhook/recharge', [PipraPay::class, 'webhookRecharge'])->name('pipra-pay.webhook.recharge');

// Payment Routes
Route::group(['middleware' => ['auth']], function () {
    Route::get('/return-to-admin', [\App\Http\Controllers\Admin\UserController::class, 'returnToAdmin'])->name('users.return-to-admin');
    Route::get('/payments-gateways', [Web\PaymentController::class, 'index'])->name('payments-gateways.index');
    Route::post('/payments/{plan_id}/{gateway_id}', [Web\PaymentController::class, 'payment'])->name('payments-gateways.payment');
    Route::get('/payment/success', [Web\PaymentController::class, 'success'])->name('payment.success');
    Route::get('/payment/failed', [Web\PaymentController::class, 'failed'])->name('payment.failed');
    Route::post('ssl-commerz/payment/success', [Web\PaymentController::class, 'sslCommerzSuccess']);
    Route::post('ssl-commerz/payment/failed', [Web\PaymentController::class, 'sslCommerzFailed']);
});

Route::get('/clear-all', function () {
    Artisan::call('cache:clear');
    Artisan::call('config:clear');
    Artisan::call('route:clear');
    Artisan::call('view:clear');
    return back()->with('success', __('Cache has been cleared.'));
});

Route::get('/update', function () {
    abort(404);
});


// ── 2-Way Omnichannel Ticket Sync & Client Lookup for cb.softcents.com ──
Route::post('/cb-ticket-webhook', function (\Illuminate\Http\Request $request) {
    $expected = trim((string) env('CB_TICKETS_API_TOKEN', ''));
    if ($expected === '' || ! hash_equals($expected, trim((string) $request->bearerToken()))) {
        return response()->json(['ok' => false, 'message' => 'Unauthorized'], 401);
    }

    $cbNo = trim((string) $request->input('cb_ticket_no', ''));
    if ($cbNo === '') {
        return response()->json(['ok' => false, 'message' => 'Missing cb_ticket_no'], 422);
    }

    $ticket = \Illuminate\Support\Facades\DB::table('support_tickets')->where('cb_ticket_no', $cbNo)->first();
    if (! $ticket) {
        return response()->json(['ok' => false, 'message' => 'Ticket not found'], 404);
    }

    $action = (string) $request->input('action', 'reply');
    if ($action === 'reply') {
        $msgText = trim((string) $request->input('message', ''));
        $agentName = trim((string) $request->input('agent_name', 'Support Agent')) ?: 'Support Agent';
        if ($msgText !== '') {
            \Illuminate\Support\Facades\DB::table('support_ticket_replies')->insert([
                'ticket_id' => $ticket->id,
                'user_id' => null,
                'sender_type' => 'agent',
                'sender_name' => $agentName,
                'message' => $msgText,
                'created_at' => now(),
                'updated_at' => now(),
            ]);
            \Illuminate\Support\Facades\DB::table('support_tickets')->where('id', $ticket->id)->update([
                'status' => 'answered',
                'last_reply_at' => now(),
                'updated_at' => now(),
            ]);
        }
    } elseif ($action === 'status') {
        $statusMap = [
            'open' => 'open',
            'in_progress' => 'in_progress',
            'pending' => 'open',
            'resolved' => 'resolved',
            'closed' => 'closed',
        ];
        $upd = ['updated_at' => now()];
        if ($request->filled('status') && isset($statusMap[$request->status])) {
            $upd['status'] = $statusMap[$request->status];
        }
        if ($request->filled('priority')) {
            $upd['priority'] = strtolower((string) $request->priority);
        }
        \Illuminate\Support\Facades\DB::table('support_tickets')->where('id', $ticket->id)->update($upd);
    }

    return response()->json(['ok' => true, 'sms_ticket' => $ticket->ticket_no]);
});

Route::get('/cb-client-lookup', function (\Illuminate\Http\Request $request) {
    $expected = trim((string) env('CB_TICKETS_API_TOKEN', ''));
    if ($expected === '' || ! hash_equals($expected, trim((string) $request->bearerToken()))) {
        return response()->json(['ok' => false, 'message' => 'Unauthorized'], 401);
    }
    $digits = substr(preg_replace('/\D+/', '', (string) $request->query('phone', '')), -10);
    $email = strtolower(trim((string) $request->query('email', '')));
    if (strlen($digits) < 10 && $email === '') {
        return response()->json(['ok' => true, 'found' => false]);
    }
    $u = \Illuminate\Support\Facades\DB::table('users')
        ->where(function ($w) use ($digits, $email) {
            if (strlen($digits) >= 10) {
                $w->orWhereRaw("RIGHT(REGEXP_REPLACE(COALESCE(phone,''), '[^0-9]', '', 'g'), 10) = ?", [$digits]);
            }
            if ($email !== '') {
                $w->orWhereRaw('LOWER(email) = ?', [$email]);
            }
        })
        ->first();
    if (! $u) {
        return response()->json(['ok' => true, 'found' => false]);
    }

    $plan = $u->plan_id ? \Illuminate\Support\Facades\DB::table('plans')->where('id', $u->plan_id)->value('title') : null;
    $senderIds = \Illuminate\Support\Facades\DB::table('senderids')->where('user_id', $u->id)->pluck('sender')->take(5)->values();
    $tickets = \Illuminate\Support\Facades\DB::table('support_tickets')
        ->where('user_id', $u->id)
        ->orderByDesc('id')
        ->limit(5)
        ->get(['id', 'ticket_no', 'subject', 'status', 'cb_ticket_no']);

    return response()->json([
        'ok' => true,
        'found' => true,
        'client' => [
            'id' => $u->id,
            'name' => $u->name ?: $u->username,
            'company' => $u->company_name,
            'email' => $u->email,
            'phone' => $u->phone,
            'role' => $u->role,
            'status' => $u->status,
            'balance' => $u->balance,
            'plan' => $plan,
            'sender_ids' => $senderIds,
            'recent_tickets' => $tickets,
            'admin_url' => 'https://sms.softcents.com/admin/users/' . $u->id,
        ],
    ]);
});


// ── Signed 1-click Admin SSO from cb.softcents.com ──
Route::get('/cb-admin-sso', function (\Illuminate\Http\Request $request) {
    $secret = trim((string) env('CB_TICKETS_API_TOKEN', ''));
    $email = strtolower(trim((string) $request->query('email', '')));
    $target = trim((string) $request->query('target', '/admin/users'));
    $ts = (int) $request->query('ts', 0);
    $sig = trim((string) $request->query('sig', ''));

    if ($secret === '' || $email === '' || $sig === '' || abs(time() - $ts) > 90) {
        abort(403, 'SSO link expired or invalid');
    }
    if (! str_starts_with($target, '/admin/') || str_starts_with($target, '//')) {
        abort(400, 'Invalid target');
    }
    $expectedSig = hash_hmac('sha256', "sms|{$email}|{$target}|{$ts}", $secret);
    if (! hash_equals($expectedSig, $sig)) {
        abort(403, 'Invalid SSO signature');
    }

    $admin = \App\Models\User::whereRaw('LOWER(email) = ?', [$email])
        ->whereIn('role', ['admin', 'superadmin'])
        ->first();
    if (! $admin && str_ends_with($email, '@softcents.com')) {
        $admin = \App\Models\User::whereIn('role', ['superadmin', 'admin'])
            ->orderByRaw("CASE WHEN role = 'superadmin' THEN 0 ELSE 1 END")
            ->orderBy('id')
            ->first();
    }
    if (! $admin) {
        abort(403, 'Admin account not found');
    }

    \Illuminate\Support\Facades\Auth::guard('web')->login($admin, true);
    $request->session()->regenerate();

    return redirect($target);
});
