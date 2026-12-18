<?php

namespace App\Services;

use App\Models\Senderid;
use App\Models\Sms;
use App\Models\Transaction;
use App\Models\User;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Log;

class ResellerProfitService
{
    public static function isMasking($senderid): bool
    {
        $type = $senderid->type ?? 'Non-Masking';

        return stripos($type, 'masking') !== false && stripos($type, 'non') === false;
    }

    public static function rateFor(User $user, bool $isMasking): float
    {
        return $isMasking ? (float) ($user->masking_rate ?: 0) : (float) ($user->non_masking_rate ?: 0);
    }

    public static function buyRateFor(User $reseller, bool $isMasking): float
    {
        $rate = self::rateFor($reseller, $isMasking);
        if ($rate > 0) {
            return $rate;
        }
        if ($reseller->role === 'sp') {
            return $isMasking ? 0.55 : 0.28;
        }
        if ($reseller->role === 'ssp') {
            return $isMasking ? 0.62 : 0.32;
        }

        return 0.0;
    }

    /**
     * Build profit credits for a send.
     * Customer -> parent reseller margin, and SSP -> SP margin for sub-resellers.
     *
     * @return array<int, array{0: User, 1: float}>
     */
    public static function computeCredits(User $sender, bool $isMasking, int $parts): array
    {
        $credits = [];
        $parts = max(0, $parts);
        if ($parts === 0) {
            return $credits;
        }

        $senderRate = self::rateFor($sender, $isMasking);

        $parent = $sender->parent_id ? User::find($sender->parent_id) : null;
        if (! $parent || ! in_array($parent->role, ['sp', 'ssp'], true)) {
            return $credits;
        }

        if ($parent->role === 'sp') {
            $margin = $senderRate - self::buyRateFor($parent, $isMasking);
            if ($margin > 0) {
                $credits[] = [$parent, round($margin * $parts, 4)];
            }
        } elseif ($parent->role === 'ssp') {
            $sspRate = self::buyRateFor($parent, $isMasking);
            $margin = $senderRate - $sspRate;
            if ($margin > 0) {
                $credits[] = [$parent, round($margin * $parts, 4)];
            }

            $sp = $parent->parent_id ? User::find($parent->parent_id) : null;
            if ($sp && $sp->role === 'sp') {
                $spMargin = $sspRate - self::buyRateFor($sp, $isMasking);
                if ($spMargin > 0) {
                    $credits[] = [$sp, round($spMargin * $parts, 4)];
                }
            }
        }

        return $credits;
    }

    /**
     * Credit reseller profit when SMS is used (sent). Safe: never throws.
     */
    public static function creditForSend($sender, $senderid, int $parts): void
    {
        try {
            if (! $sender || ! $senderid || $parts <= 0) {
                return;
            }

            $isMasking = self::isMasking($senderid);
            $credits = self::computeCredits($sender, $isMasking, $parts);

            foreach ($credits as [$reseller, $amount]) {
                if ($amount <= 0) {
                    continue;
                }

                DB::transaction(function () use ($reseller, $amount, $sender, $parts, $isMasking) {
                    User::whereKey($reseller->id)->increment('balance', $amount);

                    Transaction::create([
                        'type' => 'credit',
                        'user_id' => $reseller->id,
                        'amount' => $amount,
                        'charge' => 0,
                        'reason' => substr(
                            'Reseller profit: ' . $parts . ' SMS of ' . ($sender->username ?: $sender->name)
                            . ' (' . ($isMasking ? 'Masking' : 'Non-Masking') . ')',
                            0,
                            190
                        ),
                    ]);
                });
            }
        } catch (\Throwable $e) {
            Log::error('Reseller profit credit failed: ' . $e->getMessage());
        }
    }

    /**
     * Reverse reseller profit when an SMS fails and the customer is refunded. Safe: never throws.
     */
    public static function reverseForSms(Sms $sms): void
    {
        try {
            $sender = User::find($sms->user_id);
            $senderid = $sms->senderid_id ? Senderid::find($sms->senderid_id) : null;
            $parts = (int) ($sms->total_sms ?: 1);

            if (! $sender || ! $senderid || $parts <= 0) {
                return;
            }

            $credits = self::computeCredits($sender, self::isMasking($senderid), $parts);

            foreach ($credits as [$reseller, $amount]) {
                if ($amount <= 0) {
                    continue;
                }

                DB::transaction(function () use ($reseller, $amount, $sms) {
                    $fresh = User::whereKey($reseller->id)->lockForUpdate()->first();
                    if ($fresh) {
                        $fresh->balance = max(0, (float) $fresh->balance - $amount);
                        $fresh->save();
                    }

                    Transaction::create([
                        'type' => 'debit',
                        'user_id' => $reseller->id,
                        'amount' => $amount,
                        'charge' => 0,
                        'reason' => substr('Reseller profit reversed: SMS #' . $sms->id, 0, 190),
                    ]);
                });
            }
        } catch (\Throwable $e) {
            Log::error('Reseller profit reversal failed: ' . $e->getMessage());
        }
    }
}
