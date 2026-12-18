<?php

declare(strict_types=1);

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Controller;
use App\Models\Gateway;
use App\Models\Plan;
use App\Models\PlanSubscribe;
use App\Models\Recharge;
use App\Models\SenderIp;
use App\Models\Senderid;
use App\Models\Smsgateway;
use App\Models\Transaction;
use App\Models\User;
use App\Services\IpWhitelistService;
use Illuminate\Http\Exceptions\HttpResponseException;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Validator;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;
use Spatie\Permission\Models\Role;
use Throwable;

final class WhmcsProvisioningController extends Controller
{
    public function ping(Request $request): JsonResponse
    {
        $operator = $this->authorizeOperator($request);

        return response()->json([
            'status' => 'success',
            'platform' => 'sms.softcents.com',
            'operator' => [
                'id' => $operator->id,
                'name' => $operator->name,
                'username' => $operator->username,
                'email' => $operator->email,
                'role' => $operator->role,
                'balance' => (float) $operator->balance,
            ],
            'plans_count' => Plan::where('status', true)->count(),
            'senderids_count' => Senderid::where('status', true)->distinct('sender')->count('sender'),
            'gateways_count' => Smsgateway::where('status', true)->count(),
        ]);
    }

    public function resources(Request $request): JsonResponse
    {
        $operator = $this->authorizeOperator($request);

        $plans = Plan::where('status', true)
            ->orderBy('price')
            ->orderBy('id')
            ->get(['id', 'title', 'price', 'duration', 'masking_rate', 'non_masking_rate', 'total_sms', 'allow_api']);

        // Return unique active sender IDs (preferring unassigned pool entries first)
        $senderids = Senderid::where('status', true)
            ->with('gateway:id,name')
            ->orderByRaw('CASE WHEN user_id IS NULL THEN 0 ELSE 1 END')
            ->orderBy('id')
            ->get(['id', 'user_id', 'sender', 'type', 'gateway_id', 'status'])
            ->unique('sender')
            ->values();

        $gateways = Smsgateway::where('status', true)
            ->orderBy('id')
            ->get(['id', 'name']);

        $accountTypes = $operator->isSuperAdmin()
            ? [
                ['value' => 'user', 'label' => 'Customer (user)'],
                ['value' => 'sp', 'label' => 'Reseller (sp)'],
                ['value' => 'ssp', 'label' => 'Sub-Reseller (ssp)'],
            ]
            : [
                ['value' => 'user', 'label' => 'Customer (user)'],
                ['value' => 'ssp', 'label' => 'Sub-Reseller (ssp)'],
            ];

        return response()->json([
            'status' => 'success',
            'plans' => $plans->map(fn (Plan $plan) => [
                'id' => $plan->id,
                'title' => $plan->title,
                'price' => (float) $plan->price,
                'duration' => $plan->duration,
                'masking_rate' => (float) $plan->masking_rate,
                'non_masking_rate' => (float) $plan->non_masking_rate,
                'total_sms' => (int) $plan->total_sms,
                'allow_api' => (bool) $plan->allow_api,
            ])->values(),
            'senderids' => $senderids->map(fn (Senderid $s) => [
                'id' => $s->id,
                'sender' => $s->sender,
                'type' => $s->type ?: 'Non-Masking',
                'gateway_id' => $s->gateway_id ? (int) $s->gateway_id : null,
                'gateway_name' => $s->gateway?->name ?: 'Unassigned',
                'is_pool' => $s->user_id === null,
                'label' => "{$s->sender} (" . ($s->type ?: 'Non-Masking') . ($s->gateway ? " - {$s->gateway->name}" : '') . ")",
            ])->values(),
            'gateways' => $gateways->map(fn (Smsgateway $g) => [
                'id' => $g->id,
                'name' => $g->name,
            ])->values(),
            'account_types' => $accountTypes,
        ]);
    }

    public function lookup(Request $request): JsonResponse
    {
        $operator = $this->authorizeOperator($request);

        $email = trim((string) $request->query('email', ''));
        $username = trim((string) $request->query('username', ''));

        if ($email === '' && $username === '') {
            return response()->json([
                'status' => 'error',
                'message' => 'Either email or username query parameter is required.',
            ], 422);
        }

        $query = User::query();
        if ($email !== '') {
            $query->whereRaw('LOWER(email) = ?', [strtolower($email)]);
        } else {
            $query->whereRaw('LOWER(username) = ?', [strtolower($username)]);
        }

        $target = $query->first();
        if (! $target) {
            return response()->json([
                'status' => 'error',
                'message' => 'Account not found.',
            ], 404);
        }

        $this->ensureCanManageTarget($operator, $target);

        return response()->json([
            'status' => 'success',
            'user' => $this->formatUserPayload($target),
        ]);
    }

    public function provision(Request $request): JsonResponse
    {
        $operator = $this->authorizeOperator($request);
        $allowedTypes = $this->allowedTargetTypes($operator);

        $validator = Validator::make($request->all(), [
            'name' => ['required', 'string', 'max:255'],
            'email' => ['required', 'email', 'max:255'],
            'phone' => ['nullable', 'string', 'max:30'],
            'company_name' => ['nullable', 'string', 'max:191'],
            'username' => ['nullable', 'string', 'max:191'],
            'password' => ['nullable', 'string', 'min:6', 'max:128'],
            'role' => ['nullable', 'string', Rule::in($allowedTypes)],
            'account_type' => ['nullable', 'string', Rule::in($allowedTypes)],
            'plan_id' => ['nullable', 'integer'],
            'masking_rate' => ['nullable', 'numeric', 'min:0'],
            'non_masking_rate' => ['nullable', 'numeric', 'min:0'],
            'initial_balance' => ['nullable', 'numeric', 'min:0'],
            'allow_api' => ['nullable', 'boolean'],
            'low_blnc_alrt' => ['nullable', 'numeric', 'min:0'],
            'sender_ids' => ['nullable'],
            'gateway_id' => ['nullable', 'integer'],
            'sender_mode' => ['nullable', 'string', Rule::in(['shared', 'exclusive'])],
            'existing_user_mode' => ['nullable', 'string', Rule::in(['reuse_and_credit', 'error'])],
            'reference' => ['nullable', 'string', 'max:120'],
            'whmcs_service_id' => ['nullable', 'string', 'max:64'],
            'whmcs_client_id' => ['nullable', 'string', 'max:64'],
            'update_password_if_exists' => ['nullable', 'boolean'],
        ]);

        if ($validator->fails()) {
            return response()->json([
                'status' => 'error',
                'message' => $validator->errors()->first(),
                'errors' => $validator->errors(),
            ], 422);
        }

        $data = $validator->validated();
        $email = strtolower(trim((string) $data['email']));
        $targetRole = (string) ($data['account_type'] ?? $data['role'] ?? 'user');
        $initialBalance = round((float) ($data['initial_balance'] ?? 0), 4);
        $existingMode = (string) ($data['existing_user_mode'] ?? 'reuse_and_credit');
        $reference = isset($data['reference']) ? trim((string) $data['reference']) : null;
        $senderMode = (string) ($data['sender_mode'] ?? 'shared');
        $gatewayId = ! empty($data['gateway_id']) ? (int) $data['gateway_id'] : null;

        $plan = null;
        if (! empty($data['plan_id']) && (int) $data['plan_id'] > 0) {
            $plan = Plan::find((int) $data['plan_id']);
            if (! $plan) {
                return response()->json([
                    'status' => 'error',
                    'message' => 'Selected SMS plan not found.',
                ], 422);
            }
        }

        $senderTemplates = $this->resolveSenderTemplates($data['sender_ids'] ?? null, $gatewayId);

        $existingUser = User::whereRaw('LOWER(email) = ?', [$email])->first();

        if ($existingUser) {
            if ($existingMode === 'error') {
                return response()->json([
                    'status' => 'error',
                    'message' => "An account with email {$email} already exists.",
                ], 409);
            }

            $this->ensureCanManageTarget($operator, $existingUser);

            $creditResult = null;
            DB::transaction(function () use (
                $operator,
                $existingUser,
                $data,
                $plan,
                $senderTemplates,
                $gatewayId,
                $senderMode,
                $initialBalance,
                $reference,
                &$creditResult
            ): void {
                $updates = [];
                if ($existingUser->status !== 'active') {
                    $updates['status'] = 'active';
                }
                if (array_key_exists('allow_api', $data)) {
                    $updates['allow_api'] = (bool) $data['allow_api'];
                }
                if ($plan) {
                    $updates['plan_id'] = $plan->id;
                    $updates['masking_rate'] = isset($data['masking_rate']) ? (float) $data['masking_rate'] : (float) $plan->masking_rate;
                    $updates['non_masking_rate'] = isset($data['non_masking_rate']) ? (float) $data['non_masking_rate'] : (float) $plan->non_masking_rate;
                } else {
                    if (isset($data['masking_rate'])) {
                        $updates['masking_rate'] = (float) $data['masking_rate'];
                    }
                    if (isset($data['non_masking_rate'])) {
                        $updates['non_masking_rate'] = (float) $data['non_masking_rate'];
                    }
                }
                if (! empty($data['password']) && ! empty($data['update_password_if_exists'])) {
                    $updates['password'] = Hash::make((string) $data['password']);
                }
                if (empty($existingUser->client_secret)) {
                    $updates['client_secret'] = Str::uuid()->toString();
                }

                if ($updates !== []) {
                    $existingUser->update($updates);
                }

                if ($senderTemplates !== []) {
                    $this->assignSendersToUser($existingUser, $senderTemplates, $gatewayId, $senderMode, false);
                }

                if ($initialBalance > 0) {
                    $svcNote = ! empty($data['whmcs_service_id']) ? " (WHMCS Service #{$data['whmcs_service_id']})" : '';
                    $creditResult = $this->performBalanceCredit(
                        operator: $operator,
                        target: $existingUser,
                        amount: $initialBalance,
                        reference: $reference,
                        description: 'WHMCS order balance credit' . $svcNote,
                        meta: [
                            'whmcs_service_id' => $data['whmcs_service_id'] ?? null,
                            'whmcs_client_id' => $data['whmcs_client_id'] ?? null,
                        ],
                    );
                }
            });

            $existingUser->refresh();

            return response()->json([
                'status' => 'success',
                'created' => false,
                'message' => 'Existing SMS account linked and updated.',
                'credit' => $creditResult,
                'user' => $this->formatUserPayload($existingUser),
                'portal_url' => url('/login'),
            ], 200);
        }

        $plainPassword = ! empty($data['password']) ? (string) $data['password'] : Str::random(12);
        $requestedUsername = ! empty($data['username']) ? preg_replace('/[^a-zA-Z0-9_-]/', '', strtolower((string) $data['username'])) : null;
        $username = $this->generateUniqueUsername($requestedUsername ?: (string) $data['name'], $email);

        $maskingRate = isset($data['masking_rate'])
            ? (float) $data['masking_rate']
            : ($plan ? (float) $plan->masking_rate : (float) ($operator->masking_rate > 0 ? $operator->masking_rate : 0.75));
        $nonMaskingRate = isset($data['non_masking_rate'])
            ? (float) $data['non_masking_rate']
            : ($plan ? (float) $plan->non_masking_rate : (float) ($operator->non_masking_rate > 0 ? $operator->non_masking_rate : 0.39));
        $allowApi = array_key_exists('allow_api', $data) ? (bool) $data['allow_api'] : ($plan ? (bool) $plan->allow_api : true);

        $createdUser = null;
        $creditResult = null;

        DB::transaction(function () use (
            $operator,
            $data,
            $email,
            $username,
            $plainPassword,
            $targetRole,
            $plan,
            $maskingRate,
            $nonMaskingRate,
            $allowApi,
            $senderTemplates,
            $gatewayId,
            $senderMode,
            $initialBalance,
            $reference,
            &$createdUser,
            &$creditResult
        ): void {
            $createdUser = User::create([
                'name' => trim((string) $data['name']),
                'username' => $username,
                'email' => $email,
                'phone' => $data['phone'] ?? null,
                'company_name' => $data['company_name'] ?? null,
                'password' => Hash::make($plainPassword),
                'role' => $targetRole,
                'status' => 'active',
                'balance' => 0,
                'plan_id' => $plan?->id,
                'masking_rate' => $maskingRate,
                'non_masking_rate' => $nonMaskingRate,
                'allow_api' => $allowApi,
                'low_blnc_alrt' => isset($data['low_blnc_alrt']) ? (float) $data['low_blnc_alrt'] : 0,
                'will_expire' => now()->addYears(10)->toDateString(),
                'client_secret' => Str::uuid()->toString(),
                'parent_id' => $operator->isSP() ? $operator->id : null,
                'notes' => ! empty($data['whmcs_service_id']) ? "Provisioned via WHMCS (Service #{$data['whmcs_service_id']})" : 'Provisioned via WHMCS',
            ]);

            if ($targetRole !== 'user') {
                $spatieRole = Role::where('name', $targetRole)->first();
                if ($spatieRole) {
                    $createdUser->roles()->sync([$spatieRole->id]);
                }
            }

            if ($plan) {
                $durationDays = match ($plan->duration) {
                    'yearly' => 365,
                    '6_monthly' => 180,
                    '3_monthly' => 90,
                    'monthly' => 30,
                    '15_days' => 15,
                    'weekly' => 7,
                    default => 365,
                };
                PlanSubscribe::create([
                    'plan_id' => $plan->id,
                    'user_id' => $createdUser->id,
                    'price' => $plan->price,
                    'total_sms' => $plan->total_sms,
                    'masking_rate' => $maskingRate,
                    'non_masking_rate' => $nonMaskingRate,
                    'status' => 'approved',
                    'will_expire' => now()->addDays($durationDays)->toDateString(),
                    'plan_data' => $plan->toArray(),
                ]);
            }

            if ($senderTemplates !== []) {
                $this->assignSendersToUser($createdUser, $senderTemplates, $gatewayId, $senderMode, false);
            }

            if ($initialBalance > 0) {
                $svcNote = ! empty($data['whmcs_service_id']) ? " (WHMCS Service #{$data['whmcs_service_id']})" : '';
                $creditResult = $this->performBalanceCredit(
                    operator: $operator,
                    target: $createdUser,
                    amount: $initialBalance,
                    reference: $reference,
                    description: 'WHMCS initial order balance credit' . $svcNote,
                    meta: [
                        'whmcs_service_id' => $data['whmcs_service_id'] ?? null,
                        'whmcs_client_id' => $data['whmcs_client_id'] ?? null,
                    ],
                );
            }
        });

        $createdUser->refresh();

        return response()->json([
            'status' => 'success',
            'created' => true,
            'message' => 'SMS account provisioned successfully.',
            'credit' => $creditResult,
            'user' => $this->formatUserPayload($createdUser),
            'portal_url' => url('/login'),
        ], 201);
    }

    public function show(Request $request, int $userId): JsonResponse
    {
        $operator = $this->authorizeOperator($request);
        $target = $this->resolveTargetUser($operator, $userId);

        return response()->json([
            'status' => 'success',
            'user' => $this->formatUserPayload($target),
        ]);
    }

    public function credit(Request $request, int $userId): JsonResponse
    {
        $operator = $this->authorizeOperator($request);
        $target = $this->resolveTargetUser($operator, $userId);

        $validator = Validator::make($request->all(), [
            'amount' => ['required', 'numeric', 'min:0.01'],
            'reference' => ['nullable', 'string', 'max:120'],
            'description' => ['nullable', 'string', 'max:255'],
            'whmcs_service_id' => ['nullable', 'string', 'max:64'],
            'whmcs_invoice_id' => ['nullable', 'string', 'max:64'],
        ]);

        if ($validator->fails()) {
            return response()->json([
                'status' => 'error',
                'message' => $validator->errors()->first(),
                'errors' => $validator->errors(),
            ], 422);
        }

        $data = $validator->validated();
        $amount = round((float) $data['amount'], 4);
        $reference = isset($data['reference']) ? trim((string) $data['reference']) : null;
        $description = isset($data['description']) ? trim((string) $data['description']) : 'WHMCS renewal / balance credit';

        $creditResult = null;
        DB::transaction(function () use ($operator, $target, $amount, $reference, $description, $data, &$creditResult): void {
            $creditResult = $this->performBalanceCredit(
                operator: $operator,
                target: $target,
                amount: $amount,
                reference: $reference,
                description: $description,
                meta: [
                    'whmcs_service_id' => $data['whmcs_service_id'] ?? null,
                    'whmcs_invoice_id' => $data['whmcs_invoice_id'] ?? null,
                ],
            );
        });

        $target->refresh();

        return response()->json([
            'status' => 'success',
            'message' => ($creditResult['idempotent'] ?? false)
                ? 'Credit already applied for this reference.'
                : 'Balance credited successfully.',
            'credit' => $creditResult,
            'user' => $this->formatUserPayload($target),
        ]);
    }

    public function suspend(Request $request, int $userId): JsonResponse
    {
        $operator = $this->authorizeOperator($request);
        $target = $this->resolveTargetUser($operator, $userId);

        $updates = ['status' => 'suspend'];
        if ($request->filled('reason')) {
            $updates['notes'] = trim((string) $request->input('reason'));
        }
        $target->update($updates);

        return response()->json([
            'status' => 'success',
            'message' => 'Account suspended successfully.',
            'user' => $this->formatUserPayload($target->fresh()),
        ]);
    }

    public function unsuspend(Request $request, int $userId): JsonResponse
    {
        $operator = $this->authorizeOperator($request);
        $target = $this->resolveTargetUser($operator, $userId);

        $target->update(['status' => 'active']);

        return response()->json([
            'status' => 'success',
            'message' => 'Account unsuspended successfully.',
            'user' => $this->formatUserPayload($target->fresh()),
        ]);
    }

    public function terminate(Request $request, int $userId): JsonResponse
    {
        $operator = $this->authorizeOperator($request);
        $target = $this->resolveTargetUser($operator, $userId);

        DB::transaction(function () use ($target): void {
            $target->tokens()->delete();
            $target->update([
                'status' => 'suspend',
                'allow_api' => false,
                'notes' => 'Terminated via WHMCS on ' . now()->toDateTimeString(),
            ]);
        });

        return response()->json([
            'status' => 'success',
            'message' => 'Account terminated successfully.',
        ]);
    }

    public function changePackage(Request $request, int $userId): JsonResponse
    {
        $operator = $this->authorizeOperator($request);
        $target = $this->resolveTargetUser($operator, $userId);
        $allowedTypes = $this->allowedTargetTypes($operator);

        $validator = Validator::make($request->all(), [
            'role' => ['nullable', 'string', Rule::in($allowedTypes)],
            'account_type' => ['nullable', 'string', Rule::in($allowedTypes)],
            'plan_id' => ['nullable', 'integer'],
            'masking_rate' => ['nullable', 'numeric', 'min:0'],
            'non_masking_rate' => ['nullable', 'numeric', 'min:0'],
            'allow_api' => ['nullable', 'boolean'],
            'sender_ids' => ['nullable'],
            'gateway_id' => ['nullable', 'integer'],
            'sender_mode' => ['nullable', 'string', Rule::in(['shared', 'exclusive'])],
            'sync_senders' => ['nullable', 'boolean'],
        ]);

        if ($validator->fails()) {
            return response()->json([
                'status' => 'error',
                'message' => $validator->errors()->first(),
                'errors' => $validator->errors(),
            ], 422);
        }

        $data = $validator->validated();
        $plan = null;
        if (! empty($data['plan_id']) && (int) $data['plan_id'] > 0) {
            $plan = Plan::find((int) $data['plan_id']);
            if (! $plan) {
                return response()->json([
                    'status' => 'error',
                    'message' => 'Selected SMS plan not found.',
                ], 422);
            }
        }

        $gatewayId = ! empty($data['gateway_id']) ? (int) $data['gateway_id'] : null;
        $senderMode = (string) ($data['sender_mode'] ?? 'shared');
        $senderTemplates = $this->resolveSenderTemplates($data['sender_ids'] ?? null, $gatewayId);

        DB::transaction(function () use ($target, $data, $plan, $senderTemplates, $gatewayId, $senderMode): void {
            $updates = [];
            $newRole = $data['account_type'] ?? $data['role'] ?? null;
            if (! empty($newRole)) {
                $updates['role'] = $newRole;
                if ($newRole !== 'user') {
                    $spatieRole = Role::where('name', $newRole)->first();
                    if ($spatieRole) {
                        $target->roles()->sync([$spatieRole->id]);
                    }
                } else {
                    $target->roles()->sync([]);
                }
            }
            if (array_key_exists('allow_api', $data)) {
                $updates['allow_api'] = (bool) $data['allow_api'];
            }
            if ($plan) {
                $updates['plan_id'] = $plan->id;
                $updates['masking_rate'] = isset($data['masking_rate']) ? (float) $data['masking_rate'] : (float) $plan->masking_rate;
                $updates['non_masking_rate'] = isset($data['non_masking_rate']) ? (float) $data['non_masking_rate'] : (float) $plan->non_masking_rate;
            } else {
                if (isset($data['masking_rate'])) {
                    $updates['masking_rate'] = (float) $data['masking_rate'];
                }
                if (isset($data['non_masking_rate'])) {
                    $updates['non_masking_rate'] = (float) $data['non_masking_rate'];
                }
            }

            if ($updates !== []) {
                $target->update($updates);
            }

            if (array_key_exists('sender_ids', $data) || $gatewayId !== null) {
                $this->assignSendersToUser($target, $senderTemplates, $gatewayId, $senderMode, ! empty($data['sync_senders']));
            }
        });

        return response()->json([
            'status' => 'success',
            'message' => 'Package updated successfully.',
            'user' => $this->formatUserPayload($target->fresh()),
        ]);
    }

    public function changePassword(Request $request, int $userId): JsonResponse
    {
        $operator = $this->authorizeOperator($request);
        $target = $this->resolveTargetUser($operator, $userId);

        $validator = Validator::make($request->all(), [
            'password' => ['required', 'string', 'min:6', 'max:128'],
        ]);

        if ($validator->fails()) {
            return response()->json([
                'status' => 'error',
                'message' => $validator->errors()->first(),
                'errors' => $validator->errors(),
            ], 422);
        }

        $target->update([
            'password' => Hash::make((string) $validator->validated()['password']),
        ]);

        return response()->json([
            'status' => 'success',
            'message' => 'Password updated successfully.',
        ]);
    }

    /* ----------------------------------------------------------------------
     * Helpers
     * ---------------------------------------------------------------------- */

    private function authorizeOperator(Request $request): User
    {
        $operator = $request->user();
        if (! $operator) {
            throw new HttpResponseException(response()->json([
                'status' => 'error',
                'message' => 'Unauthenticated.',
            ], 401));
        }

        if (! $operator->isSuperAdmin() && ! $operator->isSP()) {
            throw new HttpResponseException(response()->json([
                'status' => 'error',
                'message' => 'Only Admin or Reseller (sp) accounts may use WHMCS provisioning endpoints.',
            ], 403));
        }

        if ($operator->status === 'suspend') {
            throw new HttpResponseException(response()->json([
                'status' => 'error',
                'message' => 'Operator account is suspended.',
            ], 403));
        }

        if ($operator->isSP() && $operator->status !== 'active') {
            throw new HttpResponseException(response()->json([
                'status' => 'error',
                'message' => 'Reseller account is not active.',
            ], 403));
        }

        // Enforce API IP whitelist if configured in sender_ips for operator
        $whitelistedIps = SenderIp::where('user_id', $operator->id)
            ->where('status', true)
            ->pluck('ip_address')
            ->map(fn ($ip) => trim((string) $ip))
            ->filter()
            ->values();

        if ($whitelistedIps->isNotEmpty()) {
            $clientIp = IpWhitelistService::getClientIp($request);
            $matched = false;
            foreach ($whitelistedIps as $rule) {
                if (IpWhitelistService::matches($clientIp, $rule)) {
                    $matched = true;
                    break;
                }
            }

            if (! $matched) {
                throw new HttpResponseException(response()->json([
                    'status' => 'error',
                    'code' => 2003,
                    'message' => "Your IP address ({$clientIp}) is not whitelisted in your SMS portal API whitelist.",
                ], 403));
            }
        }

        return $operator;
    }

    private function allowedTargetTypes(User $operator): array
    {
        return $operator->isSuperAdmin()
            ? ['user', 'sp', 'ssp']
            : ['user', 'ssp'];
    }

    private function resolveTargetUser(User $operator, int $userId): User
    {
        $target = User::find($userId);
        if (! $target) {
            throw new HttpResponseException(response()->json([
                'status' => 'error',
                'message' => "Account #{$userId} not found.",
            ], 404));
        }

        $this->ensureCanManageTarget($operator, $target);

        return $target;
    }

    private function ensureCanManageTarget(User $operator, User $target): void
    {
        if ($target->isSuperAdmin()) {
            throw new HttpResponseException(response()->json([
                'status' => 'error',
                'message' => 'Administrator accounts cannot be modified via WHMCS provisioning.',
            ], 403));
        }

        if (! $operator->isSuperAdmin()) {
            $sspIds = User::where('parent_id', $operator->id)
                ->where('role', 'ssp')
                ->pluck('id')
                ->toArray();
            $allowedParents = array_merge([$operator->id], $sspIds);

            if (! in_array((int) $target->parent_id, $allowedParents, true)) {
                throw new HttpResponseException(response()->json([
                    'status' => 'error',
                    'message' => 'You do not have permission to manage this account.',
                ], 403));
            }
        }
    }

    /**
     * @return array<int, Senderid>
     */
    private function resolveSenderTemplates(mixed $rawSenderIds, ?int $gatewayId): array
    {
        $ids = [];
        if (is_array($rawSenderIds)) {
            $ids = array_values(array_unique(array_filter(array_map('intval', $rawSenderIds))));
        } elseif (is_string($rawSenderIds) && trim($rawSenderIds) !== '') {
            $parts = preg_split('/[\s,;]+/', trim($rawSenderIds), -1, PREG_SPLIT_NO_EMPTY) ?: [];
            $ids = array_values(array_unique(array_filter(array_map('intval', $parts))));
        } elseif (is_int($rawSenderIds) && $rawSenderIds > 0) {
            $ids = [$rawSenderIds];
        }

        if ($ids !== []) {
            return Senderid::where('status', true)
                ->whereIn('id', $ids)
                ->orderBy('id')
                ->get()
                ->all();
        }

        if ($gatewayId !== null && $gatewayId > 0) {
            $fallback = Senderid::where('status', true)
                ->where('gateway_id', $gatewayId)
                ->orderByRaw('CASE WHEN user_id IS NULL THEN 0 ELSE 1 END')
                ->orderBy('id')
                ->first();
            return $fallback ? [$fallback] : [];
        }

        return [];
    }

    /**
     * @param array<int, Senderid> $templates
     */
    private function assignSendersToUser(
        User $target,
        array $templates,
        ?int $overrideGatewayId,
        string $mode,
        bool $sync
    ): void {
        $desiredSenders = [];
        $hasDefault = Senderid::where('user_id', $target->id)->where('is_default', true)->exists();

        foreach ($templates as $index => $tpl) {
            $desiredSenders[] = $tpl->sender;
            $existing = Senderid::where('user_id', $target->id)
                ->where('sender', $tpl->sender)
                ->first();

            $gwId = ($overrideGatewayId && $overrideGatewayId > 0)
                ? $overrideGatewayId
                : (int) ($tpl->gateway_id ?? 0);

            if ($existing) {
                $existing->update([
                    'status' => true,
                    'gateway_id' => $gwId ?: $existing->gateway_id,
                ]);
                continue;
            }

            if ($mode === 'exclusive' && $tpl->user_id === null) {
                $tpl->update([
                    'user_id' => $target->id,
                    'gateway_id' => $gwId ?: $tpl->gateway_id,
                    'is_default' => ! $hasDefault && $index === 0,
                    'status' => true,
                ]);
                if (! $hasDefault && $index === 0) {
                    $hasDefault = true;
                }
                continue;
            }

            Senderid::create([
                'user_id' => $target->id,
                'sender' => $tpl->sender,
                'type' => $tpl->type ?: 'Non-Masking',
                'gateway_id' => $gwId,
                'status' => true,
                'is_default' => ! $hasDefault && $index === 0,
            ]);
            if (! $hasDefault && $index === 0) {
                $hasDefault = true;
            }
        }

        if ($sync && $desiredSenders !== []) {
            Senderid::where('user_id', $target->id)
                ->whereNotIn('sender', $desiredSenders)
                ->update(['status' => false]);
        }
    }

    private function performBalanceCredit(
        User $operator,
        User $target,
        float $amount,
        ?string $reference,
        string $description,
        array $meta = []
    ): array {
        $whmcsRef = ($reference !== null && $reference !== '')
            ? 'whmcs_' . $operator->id . '_' . $reference
            : null;

        if ($whmcsRef !== null) {
            $existing = Recharge::where('whmcs_reference', $whmcsRef)->first();
            if ($existing) {
                return [
                    'credited' => false,
                    'idempotent' => true,
                    'recharge_id' => $existing->id,
                    'invoice_no' => $existing->invoice_no,
                    'amount' => (float) $existing->amount,
                    'balance' => (float) $target->fresh()->balance,
                ];
            }
        }

        $lockedOperator = User::whereKey($operator->id)->lockForUpdate()->firstOrFail();
        $lockedTarget = User::whereKey($target->id)->lockForUpdate()->firstOrFail();

        if ($lockedOperator->isSP()) {
            if ((float) $lockedOperator->balance < $amount) {
                throw new HttpResponseException(response()->json([
                    'status' => 'error',
                    'message' => "Insufficient reseller balance. Required: {$amount} BDT, Available: {$lockedOperator->balance} BDT.",
                ], 422));
            }

            $lockedOperator->decrement('balance', $amount);

            Transaction::create([
                'user_id' => $lockedOperator->id,
                'amount' => $amount,
                'charge' => 0,
                'reason' => "WHMCS customer credit: {$lockedTarget->username} ({$lockedTarget->email})",
                'type' => 'debit',
            ]);
        }

        $lockedTarget->increment('balance', $amount);
        $lockedTarget->refresh();

        $defaultGateway = Gateway::where('is_manual', true)->first() ?? Gateway::first();
        $gatewayId = $defaultGateway?->id;

        $trx = Transaction::create([
            'user_id' => $lockedTarget->id,
            'gateway_id' => $gatewayId,
            'amount' => $amount,
            'charge' => 0,
            'reason' => $description,
            'type' => 'credit',
        ]);

        try {
            $recharge = Recharge::create([
                'user_id' => $lockedTarget->id,
                'reseller_id' => $lockedOperator->isSP() ? $lockedOperator->id : null,
                'gateway_id' => $gatewayId,
                'amount' => $amount,
                'status' => 'approved',
                'notes' => $description,
                'whmcs_reference' => $whmcsRef,
                'manual_data' => array_merge($meta, [
                    'method' => 'WHMCS Provisioning',
                    'trxid' => $trx->invoice_no,
                    'operator_id' => $lockedOperator->id,
                    'operator_email' => $lockedOperator->email,
                    'whmcs_ref' => $whmcsRef,
                ]),
            ]);
        } catch (Throwable $e) {
            if ($whmcsRef !== null && ($existing = Recharge::where('whmcs_reference', $whmcsRef)->first())) {
                return [
                    'credited' => false,
                    'idempotent' => true,
                    'recharge_id' => $existing->id,
                    'invoice_no' => $existing->invoice_no,
                    'amount' => (float) $existing->amount,
                    'balance' => (float) $lockedTarget->balance,
                ];
            }
            throw $e;
        }

        return [
            'credited' => true,
            'idempotent' => false,
            'recharge_id' => $recharge->id,
            'invoice_no' => $recharge->invoice_no,
            'transaction_id' => $trx->id,
            'amount' => $amount,
            'balance' => (float) $lockedTarget->balance,
        ];
    }

    private function generateUniqueUsername(string $seed, string $email): string
    {
        $base = preg_replace('/[^a-zA-Z0-9_-]/', '', strtolower($seed));
        if ($base === '') {
            $emailPart = explode('@', $email)[0] ?? 'user';
            $base = preg_replace('/[^a-zA-Z0-9_-]/', '', strtolower($emailPart)) ?: 'user';
        }
        $base = substr($base, 0, 28);
        $candidate = $base;
        $counter = 1;

        while (User::whereRaw('LOWER(username) = ?', [strtolower($candidate)])->exists()) {
            $suffix = '-' . $counter++;
            $candidate = substr($base, 0, 32 - strlen($suffix)) . $suffix;
        }

        return $candidate;
    }

    /**
     * The domain a customer should open the portal on: its reseller's own
     * white-label domain when one is set, otherwise null (platform domain).
     */
    private function portalHostFor(User $user): ?string
    {
        $owner = $user;
        $hops = 0;
        while ($owner && $hops++ < 6) {
            $host = strtolower(trim((string) ($owner->custom_domain ?? '')));
            if ($host !== '') {
                return $host;
            }
            $owner = $owner->parent_id ? User::find($owner->parent_id) : null;
        }

        return null;
    }

    private function formatUserPayload(User $user): array
    {
        $user->loadMissing('plan:id,title,duration,masking_rate,non_masking_rate');
        $senders = Senderid::where('user_id', $user->id)
            ->where('status', true)
            ->with('gateway:id,name')
            ->get(['id', 'sender', 'type', 'gateway_id', 'is_default']);

        return [
            'id' => $user->id,
            'name' => $user->name,
            'username' => $user->username,
            'email' => $user->email,
            'phone' => $user->phone,
            'company_name' => $user->company_name,
            'role' => $user->role,
            'status' => $user->status,
            'balance' => (float) $user->balance,
            'masking_rate' => (float) $user->masking_rate,
            'non_masking_rate' => (float) $user->non_masking_rate,
            'allow_api' => (bool) $user->allow_api,
            'client_id' => $user->client_id,
            'client_secret' => $user->client_secret,
            'plan_id' => $user->plan_id,
            'plan' => $user->plan ? [
                'id' => $user->plan->id,
                'title' => $user->plan->title,
                'duration' => $user->plan->duration,
                'masking_rate' => (float) $user->plan->masking_rate,
                'non_masking_rate' => (float) $user->plan->non_masking_rate,
            ] : null,
            'senderids' => $senders->map(fn (Senderid $s) => [
                'id' => $s->id,
                'sender' => $s->sender,
                'type' => $s->type ?: 'Non-Masking',
                'gateway_name' => $s->gateway?->name,
                'is_default' => (bool) $s->is_default,
            ])->values(),
            'parent_id' => $user->parent_id,
            'portal_host' => $this->portalHostFor($user),
            'created_at' => $user->created_at?->toIso8601String(),
        ];
    }
}
