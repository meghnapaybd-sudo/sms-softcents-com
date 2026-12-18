<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\User;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Str;

final class SsoController extends Controller
{
    /**
     * Generate a one-time Single Sign-On (SSO) token.
     * Called by WHMCS backend using Bearer API Token.
     */
    public function generateToken(Request $request): JsonResponse
    {
        $authUser = $request->user();
        if (! $authUser) {
            return response()->json([
                'status' => 'error',
                'message' => 'Unauthenticated.',
            ], 401);
        }

        $targetUser = $authUser;
        $requestedTarget = $request->filled('user_id') || $request->filled('username') || $request->filled('email');

        if ($requestedTarget) {
            if (! $authUser->isSuperAdmin() && ! $authUser->isSP()) {
                return response()->json([
                    'status' => 'error',
                    'message' => 'Only Admin or Reseller accounts can generate SSO links for other users.',
                ], 403);
            }

            $query = User::query();
            if ($request->filled('user_id')) {
                $query->where('id', (int) $request->input('user_id'));
            } elseif ($request->filled('username')) {
                $query->whereRaw('LOWER(username) = ?', [strtolower(trim((string) $request->input('username')))]);
            } elseif ($request->filled('email')) {
                $query->whereRaw('LOWER(email) = ?', [strtolower(trim((string) $request->input('email')))]);
            }

            $found = $query->first();
            if (! $found) {
                return response()->json([
                    'status' => 'error',
                    'message' => 'Target user account not found.',
                ], 404);
            }

            if (! $authUser->isSuperAdmin() && $found->id !== $authUser->id) {
                $sspIds = User::where('parent_id', $authUser->id)->where('role', 'ssp')->pluck('id')->toArray();
                $allowedParents = array_merge([$authUser->id], $sspIds);
                if (! in_array((int) $found->parent_id, $allowedParents, true)) {
                    return response()->json([
                        'status' => 'error',
                        'message' => 'You are not authorized to access this user account.',
                    ], 403);
                }
            }

            $targetUser = $found;
        }

        if ($targetUser->status === 'suspend') {
            return response()->json([
                'status' => 'error',
                'message' => 'Target user account is suspended.',
            ], 403);
        }

        $token = Str::random(64);
        Cache::put('sms_sso_' . $token, [
            'user_id' => $targetUser->id,
            'created_at' => now()->timestamp,
        ], 120);

        // White-label: a reseller's customer opens the portal on the
        // reseller's own domain, not on the platform's.
        $portalHost = null;
        $owner = $targetUser;
        $hops = 0;
        while ($owner && $hops++ < 6) {
            if (! empty($owner->custom_domain)) {
                $portalHost = strtolower(trim((string) $owner->custom_domain));
                break;
            }
            $owner = $owner->parent_id ? User::find($owner->parent_id) : null;
        }
        $ssoUrl = $portalHost !== null && $portalHost !== ''
            ? 'https://' . $portalHost . '/sso?token=' . $token
            : url('/sso?token=' . $token);

        return response()->json([
            'status' => 'success',
            'portal_host' => $portalHost,
            'user' => [
                'id' => $targetUser->id,
                'name' => $targetUser->name,
                'username' => $targetUser->username,
                'email' => $targetUser->email,
                'role' => $targetUser->role,
            ],
            'sso_url' => $ssoUrl,
            'expires_in' => 120,
        ]);
    }

    /**
     * Single Sign-On Receiver.
     * Consumes one-time token, logs in user, and redirects to dashboard.
     */
    public function login(Request $request): RedirectResponse
    {
        $token = (string) ($request->query('token') ?? $request->query('key') ?? '');
        if ($token === '' || strlen($token) < 32) {
            return redirect('/login')->with('error', 'Invalid SSO token.');
        }

        $data = Cache::pull('sms_sso_' . $token);
        if (! $data || empty($data['user_id'])) {
            return redirect('/login')->with('error', 'SSO token has expired or has already been used.');
        }

        $user = User::find($data['user_id']);
        if (! $user || $user->status === 'suspend') {
            return redirect('/login')->with('error', 'User account not found or suspended.');
        }

        if (Auth::guard('web')->check()) {
            Auth::guard('web')->logout();
            $request->session()->invalidate();
            $request->session()->regenerateToken();
        }

        Auth::guard('web')->login($user, true);
        $request->session()->regenerate();

        $redirectUrl = match (true) {
            $user->isSuperAdmin() => '/admin',
            $user->isSP() => '/sp/dashboard',
            $user->isSSP() => '/ssp/dashboard',
            default => '/users/dashboard',
        };

        return redirect($redirectUrl);
    }
}
