@extends('layouts.users.master')

@section('title')
    {{ $ticket->ticket_no }} - {{ $ticket->subject }}
@endsection

@section('main_content')
<div class="erp-table-section">
    <div class="container-fluid">
        <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
            <div>
                <a href="{{ route('users.tickets.index') }}" class="text-decoration-none small text-muted">
                    <i class="fas fa-arrow-left me-1"></i>{{ __('Back to Tickets') }}
                </a>
                <h4 class="fw-bold mb-0 mt-1">
                    <span class="text-primary font-monospace">{{ $ticket->ticket_no }}</span> · {{ $ticket->subject }}
                </h4>
                <div class="mt-1 d-flex flex-wrap gap-2">
                    <span class="badge bg-light text-dark border">{{ $ticket->department }}</span>
                    <span class="badge bg-info text-dark">{{ ucfirst($ticket->priority) }}</span>
                    <span class="badge bg-primary">{{ ucfirst(str_replace('_', ' ', $ticket->status)) }}</span>
                </div>
            </div>
            @if(!in_array($ticket->status, ['closed', 'resolved']))
                <form action="{{ route('users.tickets.close', $ticket->id) }}" method="POST">
                    @csrf
                    <button type="submit" class="btn btn-sm btn-outline-secondary">
                        <i class="fas fa-check-circle me-1"></i>{{ __('Close Ticket') }}
                    </button>
                </form>
            @endif
        </div>

        @if(session('success'))
            <div class="alert alert-success">{{ session('success') }}</div>
        @endif

        <div class="card shadow-sm border-0 mb-3" style="border-radius:10px;">
            <div class="card-header bg-light d-flex justify-content-between small text-muted">
                <strong>{{ auth()->user()->name ?? 'You' }} ({{ __('Original Request') }})</strong>
                <span>{{ \Carbon\Carbon::parse($ticket->created_at)->format('d M Y, h:i A') }}</span>
            </div>
            <div class="card-body">
                {!! nl2br(e($ticket->message)) !!}
            </div>
        </div>

        @foreach($replies as $rep)
            @php $isStaff = $rep->sender_type === 'agent'; @endphp
            <div class="card shadow-sm border-0 mb-3 {{ $isStaff ? 'border-start border-4 border-primary' : '' }}" style="border-radius:10px;">
                <div class="card-header {{ $isStaff ? 'bg-primary bg-opacity-10' : 'bg-light' }} d-flex justify-content-between small">
                    <strong>{{ $rep->sender_name ?: ($isStaff ? 'Support Staff' : 'You') }} @if($isStaff)<span class="badge bg-primary ms-1">Staff</span>@endif</strong>
                    <span class="text-muted">{{ \Carbon\Carbon::parse($rep->created_at)->format('d M Y, h:i A') }}</span>
                </div>
                <div class="card-body">
                    {!! nl2br(e($rep->message)) !!}
                </div>
            </div>
        @endforeach

        <div class="card shadow-sm border-0" style="border-radius:10px;">
            <div class="card-body">
                <form action="{{ route('users.tickets.reply', $ticket->id) }}" method="POST">
                    @csrf
                    <label class="form-label fw-semibold">{{ __('Send Reply') }}</label>
                    <textarea name="message" rows="4" class="form-control mb-3" required placeholder="{{ __('Write your reply here...') }}"></textarea>
                    <button type="submit" class="btn btn-primary fw-bold">
                        <i class="fas fa-paper-plane me-1"></i>{{ __('Post Reply') }}
                    </button>
                </form>
            </div>
        </div>
    </div>
</div>
@endsection
