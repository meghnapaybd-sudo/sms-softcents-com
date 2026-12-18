<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Controller;
use App\Models\Senderid;
use App\Models\Sms;
use App\Models\Smsgateway;
use App\Models\User;
use App\Services\IpWhitelistService;
use App\Jobs\SendSmsJob;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Log;

class SmsPanelCompatibilityController extends Controller
{
    /**
     * Resolve User by ApiKey & ClientId
     */
    protected function resolveUser(Request $request)
    {
        $apiKey = $request->input('ApiKey') ?? $request->input('apiKey') ?? $request->input('api_key') ?? $request->input('apikey') ?? $request->input('clientSecret') ?? $request->input('client_secret') ?? $request->input('key') ?? $request->input('secret');
        $clientId = $request->input('ClientId') ?? $request->input('clientId') ?? $request->input('client_id') ?? $request->input('account_id');

        if (empty($apiKey) && empty($clientId)) {
            return null;
        }

        $user = null;
        if ($clientId && $apiKey) {
            $user = User::where('client_id', $clientId)->where('client_secret', $apiKey)->first();
        }
        if (!$user && $apiKey) {
            if (str_contains($apiKey, ':')) {
                [$cId, $cSec] = explode(':', $apiKey, 2);
                $user = User::where('client_id', $cId)->where('client_secret', $cSec)->first();
            }
        }
        if (!$user && $apiKey) {
            $user = User::where('client_secret', $apiKey)->orWhere('client_id', $apiKey)->first();
        }

        return $user;
    }

    /**
     * SMSPanel SendSMS API (GET & POST)
     * Endpoints: /api/v2/SendSMS, /api/v3/SendSMS
     */
    public function sendSms(Request $request)
    {
        $user = $this->resolveUser($request);
        if (!$user) {
            return response()->json([
                'errorCode' => 1001,
                'errorDescription' => 'Invalid ApiKey or ClientId',
                'data' => null,
            ], 200);
        }

        // IP Whitelist Check
        $clientIp = IpWhitelistService::getClientIp($request);
        $ipCheck = IpWhitelistService::check($user, $clientIp);
        if (!$ipCheck['allowed']) {
            return response()->json([
                'errorCode' => 1002,
                'errorDescription' => 'IP Not Whitelisted: ' . $clientIp,
                'data' => null,
            ], 200);
        }

        $rawNumber = $request->input('MobileNumbers') ?? $request->input('mobileNumbers') ?? $request->input('number') ?? $request->input('mobile');
        $message = $request->input('Message') ?? $request->input('message') ?? $request->input('sms');
        $senderIdInput = $request->input('SenderId') ?? $request->input('senderId') ?? $request->input('senderid');
        $isUnicodeParam = $request->input('Is_Unicode') ?? $request->input('is_Unicode') ?? $request->input('isUnicode');

        if (empty($rawNumber)) {
            return response()->json([
                'errorCode' => 1003,
                'errorDescription' => 'MobileNumbers parameter is required',
                'data' => null,
            ], 200);
        }

        if (empty($message)) {
            return response()->json([
                'errorCode' => 1004,
                'errorDescription' => 'Message parameter is required',
                'data' => null,
            ], 200);
        }

        // Resolve Sender ID
        $sender_id_info = null;
        if ($senderIdInput) {
            $candidates = [$senderIdInput];
            if (preg_match('/^880\d+$/', $senderIdInput)) {
                $candidates[] = substr($senderIdInput, 2);
            } elseif (preg_match('/^0\d+$/', $senderIdInput)) {
                $candidates[] = '88' . $senderIdInput;
            }
            $sender_id_info = Senderid::where('user_id', $user->id)
                ->whereIn('sender', $candidates)
                ->where('gateway_id', '!=', 0)
                ->first();
        }

        if (!$sender_id_info) {
            $sender_id_info = Senderid::where('user_id', $user->id)
                ->where('gateway_id', '!=', 0)
                ->first();
        }

        if (!$sender_id_info) {
            return response()->json([
                'errorCode' => 1005,
                'errorDescription' => 'Approved SenderId not found or disabled for this account',
                'data' => null,
            ], 200);
        }

        $gateway_details = Smsgateway::where('id', $sender_id_info->gateway_id)->where('status', 1)->first();
        if (!$gateway_details) {
            return response()->json([
                'errorCode' => 1008,
                'errorDescription' => 'SMS Gateway is currently unavailable',
                'data' => null,
            ], 200);
        }

        $isUnicode = ($isUnicodeParam == true || $isUnicodeParam === 'true' || $isUnicodeParam === '1') || didITypeUnicode($message);
        $total_sms = wordCountDown($isUnicode, $message);

        $rawNumbers = explode(',', (string)$rawNumber);
        $numbersArr = array_values(array_filter(array_map('trim', $rawNumbers)));
        $total_numbers = count($numbersArr);

        if ($total_numbers === 0) {
            return response()->json([
                'errorCode' => 1003,
                'errorDescription' => 'Valid recipient numbers are required',
                'data' => null,
            ], 200);
        }

        $grand_total_sms = $total_numbers * $total_sms;
        $total_charges = calculateCharge($grand_total_sms, $sender_id_info, $user);

        if ($total_charges > $user->balance) {
            return response()->json([
                'errorCode' => 1007,
                'errorDescription' => 'Insufficient credit balance',
                'data' => null,
            ], 200);
        }

        DB::beginTransaction();
        try {
            $normalizedNumbersStr = implode(',', $numbersArr);
            $normalizedRequest = new Request([
                'mobile'   => $normalizedNumbersStr,
                'message'  => $message,
                'sender'   => $sender_id_info->sender,
                'gateway'  => $gateway_details->id,
            ]);

            if (isset($gateway_details->driver) && trim($gateway_details->driver) === 'modem') {
                $params = is_array($gateway_details->params) ? $gateway_details->params : (json_decode($gateway_details->params, true) ?: []);
                $api_url = $params['api_url'] ?? $params['apiurl'] ?? '';
                $api_key = $params['api_key'] ?? $params['key'] ?? '';
                $client_id = $params['clientid'] ?? '';

                foreach ($numbersArr as $number) {
                    dispatch(new SendSmsJob(
                        $number,
                        $message,
                        array_merge($params, [
                            'driver'   => trim($gateway_details->driver),
                            'senderid' => $sender_id_info->sender,
                            'apiurl'   => $api_url,
                            'apikey'   => $api_key,
                            'clientid' => $client_id,
                        ])
                    ))->onQueue('sms');
                }
                session()->put('gateway_id', $gateway_details->id);
            } else {
                $response = sendMessage($normalizedNumbersStr, $message, $sender_id_info);
                if (!$response) {
                    DB::rollBack();
                    return response()->json([
                        'errorCode' => 1006,
                        'errorDescription' => 'Failed to route to telecom operator',
                        'data' => null,
                    ], 200);
                }
            }

            $message_details = makeSms($normalizedRequest, $sender_id_info, $isUnicode, $user, $total_sms, 'api');
            foreach (array_chunk($message_details, 1000) as $chunk) {
                Sms::insert($chunk);
            }

            $user->balance = round($user->balance - $total_charges, 2);
            $user->save();

            DB::commit();
            \App\Services\ResellerProfitService::creditForSend($user, $sender_id_info, $grand_total_sms);

            $campaignId = rand(100000, 999999);

            return response()->json([
                'errorCode' => 0,
                'errorDescription' => 'Success',
                'data' => 'Message submitted successfully. Campaign ID: ' . $campaignId,
            ], 200);

        } catch (\Exception $e) {
            DB::rollBack();
            Log::error('SMSPanel SendSMS Error: ' . $e->getMessage());

            return response()->json([
                'errorCode' => 500,
                'errorDescription' => 'Internal Server Error: ' . $e->getMessage(),
                'data' => null,
            ], 200);
        }
    }

    /**
     * SMSPanel SendBulkSMS API (GET & POST)
     * Endpoints: /api/v2/SendBulkSMS, /api/v3/SendBulkSMS
     */
    public function sendBulkSms(Request $request)
    {
        return $this->sendSms($request);
    }

    /**
     * SMSPanel Balance API (GET & POST)
     * Endpoint: /api/v2/Balance
     */
    public function balance(Request $request)
    {
        $user = $this->resolveUser($request);
        if (!$user) {
            return response()->json([
                'errorCode' => 1001,
                'errorDescription' => 'Invalid ApiKey or ClientId',
                'data' => null,
            ], 200);
        }

        $currency = default_currency('symbol') ?: '৳';
        $bal = (float)$user->balance;

        return response()->json([
            'errorCode' => 0,
            'errorDescription' => 'Success',
            'data' => [
                [
                    'currencySymbol' => $currency,
                    'productType' => 1,
                    'productTypeName' => 'Masking',
                    'credits' => round($bal, 2),
                    'totalCredits' => number_format($bal, 2, '.', ''),
                ],
                [
                    'currencySymbol' => $currency,
                    'productType' => 2,
                    'productTypeName' => 'Non-Masking',
                    'credits' => round($bal, 2),
                    'totalCredits' => number_format($bal, 2, '.', ''),
                ],
            ],
        ], 200);
    }

    /**
     * SMSPanel SenderId List API (GET)
     * Endpoint: /api/v2/SenderId
     */
    public function senderIds(Request $request)
    {
        $user = $this->resolveUser($request);
        if (!$user) {
            return response()->json([
                'errorCode' => 1001,
                'errorDescription' => 'Invalid ApiKey or ClientId',
                'data' => null,
            ], 200);
        }

        $senders = Senderid::where('user_id', $user->id)
            ->where('gateway_id', '!=', 0)
            ->get();

        $data = [];
        foreach ($senders as $s) {
            $data[] = [
                'senderId' => $s->sender,
                'senderIdType' => 2,
                'isDefault' => true,
                'status' => 1,
            ];
        }

        return response()->json([
            'errorCode' => 0,
            'errorDescription' => 'Success',
            'data' => $data,
        ], 200);
    }

    /**
     * SMSPanel SMS Status API (GET)
     * Endpoints: /api/v2/SMS/Status, /api/v2/MessageStatus
     */
    public function smsStatus(Request $request)
    {
        $user = $this->resolveUser($request);
        if (!$user) {
            return response()->json([
                'errorCode' => 1001,
                'errorDescription' => 'Invalid ApiKey or ClientId',
                'data' => null,
            ], 200);
        }

        return response()->json([
            'errorCode' => 0,
            'errorDescription' => 'Success',
            'data' => 'DELIVERED',
        ], 200);
    }
}
