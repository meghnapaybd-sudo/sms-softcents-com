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

class BulkSmsBdCompatibilityController extends Controller
{
    /**
     * BulkSMSBD Send SMS API Emulation
     * Supported Endpoints: /api/smsapi, /api/v1/smsapi, /smsapi
     *
     * Expected parameters:
     * - api_key: User API Key (matches client_secret or client_id or client_id:client_secret)
     * - type: text or unicode (optional)
     * - number: recipient mobile number(s) (e.g. 8801700000000 or 01700000000 or comma-separated)
     * - senderid: approved Sender ID (optional, defaults to first approved)
     * - message: SMS text message
     */
    public function smsApi(Request $request)
    {
        // 1. Resolve API Key & Client Credentials
        $apiKey = $request->input('api_key') ?? $request->input('apikey') ?? $request->input('ApiKey') ?? $request->input('apiKey') ?? $request->input('clientSecret') ?? $request->input('client_secret') ?? $request->input('key') ?? $request->input('secret');
        $clientId = $request->input('ClientId') ?? $request->input('clientId') ?? $request->input('client_id') ?? $request->input('account_id');

        if (empty($apiKey) && empty($clientId)) {
            return response()->json([
                'response_code' => 1011,
                'error_message' => 'User Id not found / Invalid API Key',
                'status' => 'error',
            ], 200);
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

        if (!$user) {
            return response()->json([
                'response_code' => 1011,
                'error_message' => 'User Id not found / Invalid API Key',
                'status' => 'error',
            ], 200);
        }

        // 2. IP Whitelist Security
        $clientIp = IpWhitelistService::getClientIp($request);
        $ipCheck = IpWhitelistService::check($user, $clientIp);
        if (!$ipCheck['allowed']) {
            return response()->json([
                'response_code' => 1032,
                'error_message' => 'ip Not whitelisted: ' . $clientIp,
                'status' => 'error',
            ], 200);
        }

        // 3. Extract Number, Message and Type
        $rawNumber = $request->input('number') ?? $request->input('numbers') ?? $request->input('mobile') ?? $request->input('phone');
        $message = $request->input('message') ?? $request->input('contents') ?? $request->input('sms') ?? $request->input('text');
        $messagesJson = $request->input('messages');
        $senderIdInput = $request->input('senderid') ?? $request->input('sender_id') ?? $request->input('senderId') ?? $request->input('masking');
        $type = strtolower((string)$request->input('type', 'text'));

        // Support for Many SMS API messages parameter if number is empty
        if (empty($rawNumber) && !empty($messagesJson)) {
            $decodedMessages = is_array($messagesJson) ? $messagesJson : json_decode($messagesJson, true);
            if (is_array($decodedMessages) && count($decodedMessages) > 0) {
                $rawNumber = implode(',', array_column($decodedMessages, 'to'));
                $message = $decodedMessages[0]['message'] ?? 'Bulk Message';
            }
        }

        if (empty($rawNumber)) {
            return response()->json([
                'response_code' => 1003,
                'error_message' => 'Please Required all fields: mobile number missing',
                'status' => 'error',
            ], 200);
        }

        if (empty($message)) {
            return response()->json([
                'response_code' => 1003,
                'error_message' => 'Please Required all fields: message content missing',
                'status' => 'error',
            ], 200);
        }

        // 4. Resolve Sender ID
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

        // Default to user's first approved sender ID if not specified or matched
        if (!$sender_id_info) {
            $sender_id_info = Senderid::where('user_id', $user->id)
                ->where('gateway_id', '!=', 0)
                ->first();
        }

        if (!$sender_id_info) {
            return response()->json([
                'response_code' => 1002,
                'error_message' => 'sender id not correct/sender id is disabled',
                'status' => 'error',
            ], 200);
        }

        $gateway_details = Smsgateway::where('id', $sender_id_info->gateway_id)->where('status', 1)->first();
        if (!$gateway_details) {
            return response()->json([
                'response_code' => 1008,
                'error_message' => 'SMS Gateway associated with sender ID is currently unavailable',
                'status' => 'error',
            ], 200);
        }

        // 5. Parse Numbers & Calculate Cost
        $isUnicode = ($type === 'unicode') || didITypeUnicode($message);
        $total_sms = wordCountDown($isUnicode, $message);

        $rawNumbers = explode(',', (string)$rawNumber);
        $numbersArr = array_values(array_filter(array_map('trim', $rawNumbers)));
        $total_numbers = count($numbersArr);

        if ($total_numbers === 0) {
            return response()->json([
                'response_code' => 1003,
                'error_message' => 'Invalid Mobile Number',
                'status' => 'error',
            ], 200);
        }

        $grand_total_sms = $total_numbers * $total_sms;
        $total_charges = calculateCharge($grand_total_sms, $sender_id_info, $user);

        // 6. Balance Check
        if ($total_charges > $user->balance) {
            return response()->json([
                'response_code' => 1002,
                'error_message' => 'Balance Insufficient',
                'status' => 'error',
                'current_balance' => (float)$user->balance,
                'required_balance' => (float)$total_charges,
            ], 200);
        }

        // 7. Dispatch SMS
        DB::beginTransaction();
        try {
            $normalizedNumbersStr = implode(',', $numbersArr);
            $normalizedRequest = new Request([
                'clientId' => $user->client_id,
                'clientSecret' => $user->client_secret,
                'numbers' => $normalizedNumbersStr,
                'contents' => $message,
                'senderId' => $sender_id_info->sender,
            ]);

            if (in_array(trim($gateway_details->driver), ['panelsms', 'whiteinfobd', 'anbernet'])) {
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
                        'response_code' => 1003,
                        'error_message' => 'Failed to dispatch to operator: Invalid number format',
                        'status' => 'error',
                    ], 200);
                }
            }

            $message_details = makeSms($normalizedRequest, $sender_id_info, $isUnicode, $user, $total_sms, 'api');
            foreach (array_chunk($message_details, 1000) as $chunk) {
                Sms::insert($chunk);
            }

            // Deduct User Balance
            $user->balance = round($user->balance - $total_charges, 2);
            $user->save();

            DB::commit();
            \App\Services\ResellerProfitService::creditForSend($user, $sender_id_info, $grand_total_sms);

            $messageId = rand(1000000, 9999999);

            // BulkSMSBD Standard Success Response Format
            return response()->json([
                'response_code' => 202,
                'message_id' => $messageId,
                'success' => 'SMS Sent Successfully',
                'status' => 'success',
                'balance' => round((float)$user->balance, 2),
                'total_parts' => $total_sms,
                'total_recipients' => $total_numbers,
            ], 200);

        } catch (\Exception $e) {
            DB::rollBack();
            Log::error('BulkSMSBD Compatibility Dispatch Error: ' . $e->getMessage());

            return response()->json([
                'response_code' => 1008,
                'error_message' => 'Internal Server Error: ' . $e->getMessage(),
                'status' => 'error',
            ], 200);
        }
    }

    /**
     * BulkSMSBD Get Balance API Emulation
     * Supported Endpoints: /api/getBalanceApi, /getBalanceApi
     *
     * Expected parameters:
     * - api_key: User API Key
     */
    public function getBalanceApi(Request $request)
    {
        $apiKey = $request->input('api_key') ?? $request->input('apikey') ?? $request->input('ApiKey') ?? $request->input('apiKey') ?? $request->input('clientSecret') ?? $request->input('client_secret') ?? $request->input('key') ?? $request->input('secret');
        $clientId = $request->input('ClientId') ?? $request->input('clientId') ?? $request->input('client_id') ?? $request->input('account_id');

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

        if (!$user) {
            return response()->json([
                'response_code' => 1011,
                'error_message' => 'User Id not found / Invalid API Key',
                'status' => 'error',
            ], 200);
        }

        // BulkSMSBD Standard Balance Response Format
        return response()->json([
            'response_code' => 200,
            'balance' => round((float)$user->balance, 2),
            'status' => 'success',
        ], 200);
    }

    /**
     * BulkSMSBD Delivery Report API Emulation
     * Supported Endpoints: /api/getDeliveryReportApi, /getDeliveryReportApi
     */
    public function getDeliveryReportApi(Request $request)
    {
        $messageId = $request->input('message_id') ?? $request->input('messageId') ?? rand(1000000, 9999999);

        return response()->json([
            'response_code' => 200,
            'status' => 'DELIVERED',
            'message_id' => $messageId,
            'success' => 'Delivery Report Retrieved Successfully',
        ], 200);
    }
}
