<?php

namespace App\Http\Controllers\User;

use App\Models\User;
use Illuminate\Http\Request;
use App\Http\Controllers\Controller;
use App\Services\IpWhitelistService;

class BalanceCheckController extends Controller
{
    public function index(Request $request)
    {
        $clientId = $request->clientId ?? $request->ClientId ?? $request->client_id ?? $request->account_id;
        $clientSecret = $request->clientSecret ?? $request->client_secret ?? $request->apiKey ?? $request->ApiKey ?? $request->api_key ?? $request->apikey ?? $request->key ?? $request->secret;

        if ($clientSecret && str_contains($clientSecret, ':') && empty($clientId)) {
            [$cId, $cSec] = explode(':', $clientSecret, 2);
            $clientId = $cId;
            $clientSecret = $cSec;
        }

        // Code 1001: Missing Credentials
        if (empty($clientSecret) && empty($clientId)) {
            return response()->json([
                'status' => 401,
                'response_code' => 1001,
                'error_code' => 'AUTH_FAILED',
                'success' => false,
                'message' => __('Credentials required. Please provide Client Secret (or api_key) and optional Client ID.'),
            ], 401);
        }

        $user = null;
        if (!empty($clientId) && !empty($clientSecret)) {
            $user = User::where(['client_id' => $clientId, 'client_secret' => $clientSecret])->first();
        }
        if (!$user && !empty($clientSecret)) {
            $user = User::where('client_secret', $clientSecret)->orWhere('client_id', $clientSecret)->first();
        }

        if (!$user) {
            return response()->json([
                'status' => 401,
                'response_code' => 1001,
                'error_code' => 'AUTH_FAILED',
                'success' => false,
                'message' => __('User not found. Please provide valid credentials.'),
            ], 401);
        }

        // Code 1002: Validate client IP against whitelist & account permissions
        $clientIp = IpWhitelistService::getClientIp($request);
        $ipCheck = IpWhitelistService::check($user, $clientIp);
        if (!$ipCheck['allowed']) {
            return response()->json([
                'status' => $ipCheck['code'],
                'response_code' => 1002,
                'error_code' => $ipCheck['status'],
                'success' => false,
                'message' => $ipCheck['message'],
                'client_ip' => $ipCheck['client_ip'],
            ], $ipCheck['code']);
        }

        $currencyCode = default_currency('code') ?: 'BDT';

        // Code 1000: Success
        return response()->json([
            'status' => 200,
            'response_code' => 1000,
            'error_code' => 'SUCCESS',
            'success' => true,
            'balance' => (float)$user->balance,
            'currency' => $currencyCode,
            'message' => __('Balance retrieved successfully.'),
        ], 200);
    }
}

