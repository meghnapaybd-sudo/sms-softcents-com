<?php

declare(strict_types=1);

namespace App\Services;

use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Log;

class CbTicketSyncService
{
    private static function baseUrl(): string
    {
        return rtrim((string) env('CB_TICKETS_API_URL', ''), '/');
    }

    private static function token(): string
    {
        return trim((string) env('CB_TICKETS_API_TOKEN', ''));
    }

    public static function pushNewTicket(object $ticket, object $user): ?string
    {
        if (self::baseUrl() === '' || self::token() === '') {
            return null;
        }
        try {
            $phone = '';
            if (! empty($user->phone)) {
                $raw = preg_replace('/\D+/', '', (string) $user->phone);
                if (str_starts_with($raw, '0') && strlen($raw) === 11) {
                    $phone = '+88' . $raw;
                } elseif (strlen($raw) >= 10) {
                    $phone = '+' . $raw;
                }
            }

            $res = Http::timeout(6)
                ->withToken(self::token())
                ->acceptJson()
                ->post(self::baseUrl() . '/tickets', [
                    'subject' => mb_substr('[SMS #' . $ticket->ticket_no . '] ' . trim((string) $ticket->subject), 0, 250),
                    'description' => strip_tags((string) $ticket->message),
                    'department' => $ticket->department ?: 'Technical Support',
                    'priority' => $ticket->priority ?: 'medium',
                    'channel' => 'sms',
                    'customer_name' => trim((string) ($user->name ?: $user->username ?: 'eSMS Customer')),
                    'customer_email' => $user->email ?: null,
                    'customer_phone' => $phone !== '' ? $phone : null,
                ]);

            if ($res->successful() && $res->json('ok')) {
                $cbNo = (string) $res->json('data.ticket_no');
                if ($cbNo !== '') {
                    DB::table('support_tickets')->where('id', $ticket->id)->update(['cb_ticket_no' => $cbNo]);
                    return $cbNo;
                }
            }
        } catch (\Throwable $e) {
            Log::warning('SMS CbTicketSyncService::pushNewTicket error: ' . $e->getMessage());
        }

        return null;
    }

    public static function pushReply(object $ticket, object $user, string $message): void
    {
        if (self::baseUrl() === '' || self::token() === '') {
            return;
        }
        try {
            $cbNo = $ticket->cb_ticket_no ?: self::pushNewTicket($ticket, $user);
            if (! $cbNo) {
                return;
            }
            Http::timeout(6)
                ->withToken(self::token())
                ->acceptJson()
                ->post(self::baseUrl() . '/tickets/' . urlencode((string) $cbNo) . '/replies', [
                    'sender_type' => 'customer',
                    'sender_name' => trim((string) ($user->name ?: 'eSMS Customer')),
                    'sender_email' => $user->email ?: null,
                    'message' => strip_tags($message),
                ]);
        } catch (\Throwable $e) {
            Log::warning('SMS CbTicketSyncService::pushReply error: ' . $e->getMessage());
        }
    }

    public static function pushStatus(object $ticket, string $status): void
    {
        if (self::baseUrl() === '' || self::token() === '' || empty($ticket->cb_ticket_no)) {
            return;
        }
        try {
            Http::timeout(5)
                ->withToken(self::token())
                ->acceptJson()
                ->patch(self::baseUrl() . '/tickets/' . urlencode((string) $ticket->cb_ticket_no), [
                    'status' => $status,
                ]);
        } catch (\Throwable $e) {
            Log::warning('SMS CbTicketSyncService::pushStatus error: ' . $e->getMessage());
        }
    }
}
