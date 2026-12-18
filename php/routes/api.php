<?php

use App\Http\Controllers\Admin\SmsGatewayController;
use Illuminate\Support\Facades\Route;

/*
|--------------------------------------------------------------------------
| API Routes
|--------------------------------------------------------------------------
|
| Here is where you can register API routes for your application. These
| routes are loaded by the RouteServiceProvider and all of them will
| be assigned to the "api" middleware group. Make something great!
|
*/

// BulkSMSBD API Compatibility Routes
Route::match(['get', 'post'], '/smsapi', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'smsApi'])->name('bulksmsbd.smsapi');
Route::match(['get', 'post'], '/smsapimany', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'smsApi'])->name('bulksmsbd.smsapimany');
Route::match(['get', 'post'], '/getBalanceApi', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'getBalanceApi'])->name('bulksmsbd.balance');
Route::match(['get', 'post'], '/getDeliveryReportApi', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'getDeliveryReportApi'])->name('bulksmsbd.dlr');

Route::prefix('v1')->group(function () {
    Route::match(['get', 'post'], '/smsapi', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'smsApi'])->name('api.v1.bulksmsbd.smsapi');
    Route::match(['get', 'post'], '/smsapimany', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'smsApi'])->name('api.v1.bulksmsbd.smsapimany');
    Route::match(['get', 'post'], '/getBalanceApi', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'getBalanceApi'])->name('api.v1.bulksmsbd.balance');
    Route::match(['get', 'post'], '/getDeliveryReportApi', [\App\Http\Controllers\Api\BulkSmsBdCompatibilityController::class, 'getDeliveryReportApi'])->name('api.v1.bulksmsbd.dlr');
    Route::get('/gateways/balances', [SmsGatewayController::class, 'checkAllBalances']);
    Route::get('/gateways/{id}/balance', [SmsGatewayController::class, 'checkBalance']);
    Route::match(['get', 'post'], '/send-sms', [\App\Http\Controllers\User\SoftcentsSmsApiController::class, 'index'])->name('api.v1.send-sms');
    Route::match(['get', 'post'], '/check-balance', [\App\Http\Controllers\User\BalanceCheckController::class, 'index'])->name('api.v1.check-balance');
    Route::match(['get', 'post'], '/incoming-sms', [\App\Http\Controllers\Api\IncomingSmsController::class, 'handle'])->name('api.v1.incoming-sms');
    Route::match(['get', 'post'], '/inbox/webhook', [\App\Http\Controllers\Api\IncomingSmsController::class, 'handle'])->name('api.v1.inbox.webhook');
});

// SMSPanel v2 & v3 Compatibility Routes (smspanel.softcents.com replica)
Route::prefix('v2')->group(function () {
    Route::match(['get', 'post'], '/SendSMS', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'sendSms']);
    Route::match(['get', 'post'], '/SendBulkSMS', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'sendBulkSms']);
    Route::match(['get', 'post'], '/Balance', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'balance']);
    Route::get('/SenderId', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'senderIds']);
    Route::get('/SMS/Status', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'smsStatus']);
    Route::get('/MessageStatus', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'smsStatus']);
});

Route::prefix('v3')->group(function () {
    Route::match(['get', 'post'], '/SendSMS', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'sendSms']);
    Route::match(['get', 'post'], '/SendBulkSMS', [\App\Http\Controllers\Api\SmsPanelCompatibilityController::class, 'sendBulkSms']);
});

// WHMCS Provisioning & SSO Routes (Sanctum Bearer Auth)
Route::middleware(['auth:sanctum'])->group(function () {
    Route::prefix('whmcs')->name('whmcs.')->group(function () {
        Route::get('/ping', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'ping'])->name('ping');
        Route::get('/resources', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'resources'])->name('resources');
        Route::get('/accounts/lookup', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'lookup'])->name('accounts.lookup');
        Route::post('/accounts', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'provision'])->name('accounts.provision');
        Route::get('/accounts/{userId}', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'show'])->whereNumber('userId')->name('accounts.show');
        Route::post('/accounts/{userId}/credit', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'credit'])->whereNumber('userId')->name('accounts.credit');
        Route::post('/accounts/{userId}/suspend', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'suspend'])->whereNumber('userId')->name('accounts.suspend');
        Route::post('/accounts/{userId}/unsuspend', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'unsuspend'])->whereNumber('userId')->name('accounts.unsuspend');
        Route::post('/accounts/{userId}/terminate', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'terminate'])->whereNumber('userId')->name('accounts.terminate');
        Route::put('/accounts/{userId}/package', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'changePackage'])->whereNumber('userId')->name('accounts.package');
        Route::put('/accounts/{userId}/password', [\App\Http\Controllers\Api\WhmcsProvisioningController::class, 'changePassword'])->whereNumber('userId')->name('accounts.password');
    });

    Route::post('/sso/token', [\App\Http\Controllers\SsoController::class, 'generateToken'])->name('api.sso.token');
});
