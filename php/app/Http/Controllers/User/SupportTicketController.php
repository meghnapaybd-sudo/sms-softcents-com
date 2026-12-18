<?php

declare(strict_types=1);

namespace App\Http\Controllers\User;

use App\Http\Controllers\Controller;
use App\Services\CbTicketSyncService;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\DB;

class SupportTicketController extends Controller
{
    public function index()
    {
        $userId = Auth::id();
        $tickets = DB::table('support_tickets')
            ->where('user_id', $userId)
            ->orderByDesc('id')
            ->paginate(20);

        $stats = [
            'open' => DB::table('support_tickets')->where('user_id', $userId)->whereIn('status', ['open', 'in_progress', 'pending'])->count(),
            'answered' => DB::table('support_tickets')->where('user_id', $userId)->where('status', 'answered')->count(),
            'closed' => DB::table('support_tickets')->where('user_id', $userId)->whereIn('status', ['resolved', 'closed'])->count(),
        ];

        return view('users.tickets.index', compact('tickets', 'stats'));
    }

    public function store(Request $request)
    {
        $validated = $request->validate([
            'subject' => 'required|string|max:255',
            'department' => 'required|string|max:100',
            'priority' => 'required|in:low,medium,high,urgent',
            'message' => 'required|string|max:5000',
        ]);

        $user = Auth::user();
        $nextNum = 1001 + (int) DB::table('support_tickets')->max('id');
        $ticketNo = 'SMS-' . $nextNum;

        $id = DB::table('support_tickets')->insertGetId([
            'ticket_no' => $ticketNo,
            'user_id' => $user->id,
            'department' => $validated['department'],
            'subject' => trim($validated['subject']),
            'message' => trim($validated['message']),
            'priority' => $validated['priority'],
            'status' => 'open',
            'last_reply_at' => now(),
            'created_at' => now(),
            'updated_at' => now(),
        ]);

        $ticket = DB::table('support_tickets')->where('id', $id)->first();
        CbTicketSyncService::pushNewTicket($ticket, $user);

        return redirect()->route('users.tickets.show', $id)->with('success', "Support Ticket {$ticketNo} created successfully.");
    }

    public function show($id)
    {
        $ticket = DB::table('support_tickets')
            ->where('id', (int) $id)
            ->where('user_id', Auth::id())
            ->first();
        abort_unless($ticket, 404);

        $replies = DB::table('support_ticket_replies')
            ->where('ticket_id', $ticket->id)
            ->orderBy('id')
            ->get();

        return view('users.tickets.show', compact('ticket', 'replies'));
    }

    public function reply(Request $request, $id)
    {
        $ticket = DB::table('support_tickets')
            ->where('id', (int) $id)
            ->where('user_id', Auth::id())
            ->first();
        abort_unless($ticket, 404);

        $validated = $request->validate([
            'message' => 'required|string|max:5000',
        ]);

        $user = Auth::user();
        $msg = trim($validated['message']);

        DB::table('support_ticket_replies')->insert([
            'ticket_id' => $ticket->id,
            'user_id' => $user->id,
            'sender_type' => 'customer',
            'sender_name' => $user->name ?: $user->username,
            'message' => $msg,
            'created_at' => now(),
            'updated_at' => now(),
        ]);

        DB::table('support_tickets')->where('id', $ticket->id)->update([
            'status' => 'open',
            'last_reply_at' => now(),
            'updated_at' => now(),
        ]);

        CbTicketSyncService::pushReply($ticket, $user, $msg);

        return back()->with('success', 'Reply sent to support team.');
    }

    public function close($id)
    {
        $ticket = DB::table('support_tickets')
            ->where('id', (int) $id)
            ->where('user_id', Auth::id())
            ->first();
        abort_unless($ticket, 404);

        DB::table('support_tickets')->where('id', $ticket->id)->update([
            'status' => 'closed',
            'updated_at' => now(),
        ]);

        CbTicketSyncService::pushStatus($ticket, 'closed');

        return back()->with('success', 'Ticket closed.');
    }
}
