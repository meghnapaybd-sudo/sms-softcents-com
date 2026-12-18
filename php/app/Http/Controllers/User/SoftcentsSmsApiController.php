<?php

namespace App\Http\Controllers\User;

use App\Models\Sms;
use App\Models\User;
use App\Models\Senderid;
use App\Models\Smsgateway;
use App\Services\IpWhitelistService;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\Validator;
use App\Http\Controllers\Controller;
use App\Jobs\SendSmsJob;

class SoftcentsSmsApiController extends Controller
{
    public function index(Request $request)
    {
        // Support standard parameters, SMSPanel parameters, BulkSMSBD parameters, and enterprise aliases
        $clientId = $request->clientId ?? $request->ClientId ?? $request->client_id ?? $request->account_id;
        $clientSecret = $request->clientSecret ?? $request->client_secret ?? $request->apiKey ?? $request->ApiKey ?? $request->api_key ?? $request->apikey ?? $request->key ?? $request->secret;
        $numbers = $request->numbers ?? $request->mobile ?? $request->MobileNumbers ?? $request->msisdn ?? $request->phone;
        $contents = $request->contents ?? $request->message ?? $request->Message ?? $request->msg ?? $request->sms;
        $senderId = $request->senderId ?? $request->SenderId ?? $request->sender_id ?? $request->senderid ?? $request->masking;

        // If clientSecret contains clientId:clientSecret format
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

        // Code 1001: Invalid Credentials
        if (!$user) {
            return response()->json([
                'status' => 401,
                'response_code' => 1001,
                'error_code' => 'AUTH_FAILED',
                'success' => false,
                'message' => __('User not found or invalid credentials.'),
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

        $request->merge([
            'clientId' => $clientId,
            'clientSecret' => $clientSecret,
            'numbers' => $numbers,
            'contents' => $contents,
            'senderId' => $senderId,
        ]);

        // Code 1003: Validation Error (Missing required fields)
        $validator = Validator::make($request->all(), [
            'numbers' => 'required',
            'contents' => 'required',
            'schedule' => 'nullable',
            'schedule_type' => 'nullable',
            'senderId' => 'required|string',
        ]);

        if ($validator->fails()) {
            return response()->json([
                'status' => 422,
                'response_code' => 1003,
                'error_code' => 'VALIDATION_ERROR',
                'success' => false,
                'message' => $validator->errors()->first(),
                'errors' => $validator->errors(),
            ], 422);
        }

        $reqSender = trim((string) $request->senderId);
        $senderCandidates = [$reqSender];

        // Support both 880XXXXXXXXXX and 0XXXXXXXXXX virtual sender IDs
        if (preg_match('/^880\d+$/', $reqSender)) {
            $senderCandidates[] = substr($reqSender, 2);
        } elseif (preg_match('/^0\d+$/', $reqSender)) {
            $senderCandidates[] = '88' . $reqSender;
        }

        $sender_id_info = Senderid::where('user_id', $user->id)
            ->whereIn('sender', $senderCandidates)
            ->where('gateway_id', '!=', 0)
            ->first();

        // Code 1004: Sender ID not found or not assigned
        if (!$sender_id_info) {
            return response()->json([
                'status' => 404,
                'response_code' => 1004,
                'error_code' => 'SENDER_ID_NOT_FOUND',
                'success' => false,
                'message' => __('Sender id not found or not assigned to your account.'),
            ], 404);
        }

        $gateway_details = Smsgateway::where('id', $sender_id_info->gateway_id)->where('status', 1)->first();

        // Code 1007: Gateway unavailable or disabled
        if (!$gateway_details) {
            return response()->json([
                'status' => 503,
                'response_code' => 1007,
                'error_code' => 'GATEWAY_UNAVAILABLE',
                'success' => false,
                'message' => __("The SMS gateway associated with the selected sender ID is currently unavailable. Please contact support."),
            ], 503);
        }

        $isUnicode = didITypeUnicode($request->contents);
        $total_sms = wordCountDown($isUnicode, $request->contents);
        
        $rawNumbers = explode(',', (string) $request->numbers);
        $numbersArr = array_values(array_filter(array_map('trim', $rawNumbers)));
        $total_numbers = count($numbersArr);

        // Code 1006: Invalid Numbers
        if ($total_numbers === 0) {
            return response()->json([
                'status' => 400,
                'response_code' => 1006,
                'error_code' => 'INVALID_PHONE_NUMBER',
                'success' => false,
                'message' => __('Please enter at least one valid recipient phone number.'),
            ], 400);
        }

        $grand_total_sms = $total_numbers * $total_sms;
        $total_charges = calculateCharge($grand_total_sms, $sender_id_info, $user);

        // Code 1005: Insufficient Balance
        if ($total_charges > $user->balance) {
            return response()->json([
                'status' => 402,
                'response_code' => 1005,
                'error_code' => 'INSUFFICIENT_BALANCE',
                'success' => false,
                'message' => __("You don't have enough balance. Please recharge now."),
                'required_balance' => (float)$total_charges,
                'current_balance' => (float)$user->balance,
            ], 402);
        }

        DB::beginTransaction();
        try {
            $gateway = Smsgateway::whereStatus(1)->exists();
            if (!$gateway) {
                return response()->json([
                    'status' => 503,
                    'response_code' => 1007,
                    'error_code' => 'GATEWAY_UNAVAILABLE',
                    'success' => false,
                    'message' => __("API gateway is not available, Please contact admin."),
                ], 503);
            }

            if (in_array(trim($gateway_details->driver), ['panelsms', 'whiteinfobd', 'anbernet'])) {
                // Queue each SMS instead of direct sending
                $params = is_array($gateway_details->params) ? $gateway_details->params : (json_decode($gateway_details->params, true) ?: []);
                $api_url = $params['api_url'] ?? $params['apiurl'] ?? '';
                $api_key = $params['api_key'] ?? $params['key'] ?? '';
                $client_id = $params['clientid'] ?? '';

                foreach ($numbersArr as $number) {
                    dispatch(new SendSmsJob(
                        $number,
                        $request->contents,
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
                $response = sendMessage($request->numbers, $request->contents, $sender_id_info);

                if (!$response) {
                    DB::rollBack();
                    return response()->json([
                        'status' => 400,
                        'response_code' => 1006,
                        'error_code' => 'INVALID_PHONE_NUMBER',
                        'success' => false,
                        'message' => __('Please enter a valid phone number or contact admin!'),
                    ], 400);
                }
            }

            $message_details = makeSms($request, $sender_id_info, $isUnicode, $user, $total_sms, 'api');
            foreach (array_chunk($message_details, 1000) as $chunk) {
                Sms::insert($chunk);
            }

            $remainingBalance = round(max(0, $user->balance - $total_charges), 2);
            $user->update([
                'balance' => $remainingBalance
            ]);

            session()->forget('gateway_id');

            DB::commit();
            \App\Services\ResellerProfitService::creditForSend($user, $sender_id_info, $grand_total_sms);

            // Code 1000: Success
            return response()->json([
                'status' => 200,
                'response_code' => 1000,
                'error_code' => 'SUCCESS',
                'success' => true,
                'message' => "Message sent successfully",
                'data' => [
                    'total_numbers' => $total_numbers,
                    'total_sms' => $grand_total_sms,
                    'charge' => (float)$total_charges,
                    'remaining_balance' => round((float)$remainingBalance, 2),
                ]
            ], 200);

        } catch (\Exception $e) {
            DB::rollback();
            Log::error('Send SMS API Error: ' . $e->getMessage());
            return response()->json([
                'status' => 500,
                'response_code' => 1008,
                'error_code' => 'SYSTEM_ERROR',
                'success' => false,
                'message' => __('Failed to process message: ') . $e->getMessage(),
            ], 500);
        }
    }
}

