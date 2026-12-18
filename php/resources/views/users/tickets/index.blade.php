@extends('layouts.users.master')

@section('title')
    {{ __('Support Tickets') }}
@endsection

@section('main_content')
<div class="erp-table-section">
    <div class="container-fluid">
        <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
            <div>
                <h4 class="fw-bold mb-0"><i class="fas fa-ticket-alt text-primary me-2"></i>{{ __('Support Tickets') }}</h4>
                <small class="text-muted">{{ __('Get direct support from our SoftCents team.') }}</small>
            </div>
            <button type="button" class="btn btn-primary btn-sm fw-bold px-3" data-bs-toggle="modal" data-bs-target="#newTicketModal">
                <i class="fas fa-plus me-1"></i> {{ __('Open New Ticket') }}
            </button>
        </div>

        @if(session('success'))
            <div class="alert alert-success alert-dismissible fade show" role="alert">
                {{ session('success') }}
                <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
            </div>
        @endif
        @if($errors->any())
            <div class="alert alert-danger">{{ $errors->first() }}</div>
        @endif

        <div class="row g-3 mb-4">
            <div class="col-4">
                <div class="card shadow-sm border-0" style="border-radius:10px;">
                    <div class="card-body p-3">
                        <span class="text-muted small fw-semibold">{{ __('Open / Pending') }}</span>
                        <h3 class="fw-bold mb-0 text-primary mt-1">{{ $stats['open'] ?? 0 }}</h3>
                    </div>
                </div>
            </div>
            <div class="col-4">
                <div class="card shadow-sm border-0" style="border-radius:10px;">
                    <div class="card-body p-3">
                        <span class="text-muted small fw-semibold">{{ __('Answered') }}</span>
                        <h3 class="fw-bold mb-0 text-warning mt-1">{{ $stats['answered'] ?? 0 }}</h3>
                    </div>
                </div>
            </div>
            <div class="col-4">
                <div class="card shadow-sm border-0" style="border-radius:10px;">
                    <div class="card-body p-3">
                        <span class="text-muted small fw-semibold">{{ __('Resolved / Closed') }}</span>
                        <h3 class="fw-bold mb-0 text-success mt-1">{{ $stats['closed'] ?? 0 }}</h3>
                    </div>
                </div>
            </div>
        </div>

        <div class="card shadow-sm border-0" style="border-radius:10px;">
            <div class="card-body p-0">
                <div class="table-responsive">
                    <table class="table table-hover align-middle mb-0">
                        <thead class="table-light">
                            <tr>
                                <th>{{ __('Ticket #') }}</th>
                                <th>{{ __('Subject') }}</th>
                                <th>{{ __('Department') }}</th>
                                <th>{{ __('Priority') }}</th>
                                <th>{{ __('Status') }}</th>
                                <th>{{ __('Last Updated') }}</th>
                                <th class="text-end">{{ __('Action') }}</th>
                            </tr>
                        </thead>
                        <tbody>
                            @forelse($tickets as $tk)
                                <tr>
                                    <td class="fw-bold text-primary font-monospace">{{ $tk->ticket_no }}</td>
                                    <td>
                                        <a href="{{ route('users.tickets.show', $tk->id) }}" class="fw-semibold text-dark text-decoration-none">
                                            {{ $tk->subject }}
                                        </a>
                                    </td>
                                    <td><span class="badge bg-light text-dark border">{{ $tk->department }}</span></td>
                                    <td>
                                        @php $pCls = ['urgent'=>'bg-danger','high'=>'bg-warning text-dark','medium'=>'bg-info text-dark','low'=>'bg-secondary'][$tk->priority] ?? 'bg-secondary'; @endphp
                                        <span class="badge {{ $pCls }}">{{ ucfirst($tk->priority) }}</span>
                                    </td>
                                    <td>
                                        @php $sCls = ['open'=>'bg-primary','in_progress'=>'bg-warning text-dark','answered'=>'bg-info text-dark','resolved'=>'bg-success','closed'=>'bg-secondary'][$tk->status] ?? 'bg-primary'; @endphp
                                        <span class="badge {{ $sCls }}">{{ ucfirst(str_replace('_', ' ', $tk->status)) }}</span>
                                    </td>
                                    <td class="text-muted small">{{ \Carbon\Carbon::parse($tk->updated_at)->format('d M Y, h:i A') }}</td>
                                    <td class="text-end">
                                        <a href="{{ route('users.tickets.show', $tk->id) }}" class="btn btn-sm btn-outline-primary">
                                            {{ __('View / Reply') }}
                                        </a>
                                    </td>
                                </tr>
                            @empty
                                <tr>
                                    <td colspan="7" class="text-center text-muted py-5">
                                        {{ __('No support tickets yet. Click "Open New Ticket" to contact support.') }}
                                    </td>
                                </tr>
                            @endforelse
                        </tbody>
                    </table>
                </div>
            </div>
        </div>
        <div class="mt-3">{{ $tickets->links() }}</div>
    </div>
</div>

<!-- New Ticket Modal -->
<div class="modal fade" id="newTicketModal" tabindex="-1" aria-hidden="true">
    <div class="modal-dialog modal-lg">
        <div class="modal-content">
            <form action="{{ route('users.tickets.store') }}" method="POST">
                @csrf
                <div class="modal-header">
                    <h5 class="modal-title fw-bold">{{ __('Open Support Ticket') }}</h5>
                    <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
                </div>
                <div class="modal-body">
                    <div class="mb-3">
                        <label class="form-label fw-semibold">{{ __('Subject') }} *</label>
                        <input type="text" name="subject" class="form-control" required placeholder="e.g. Sender ID approval / Delivery issue / Billing">
                    </div>
                    <div class="row g-3 mb-3">
                        <div class="col-md-6">
                            <label class="form-label fw-semibold">{{ __('Department') }}</label>
                            <select name="department" class="form-select">
                                <option value="Technical Support">{{ __('Technical Support') }}</option>
                                <option value="Billing & Payment">{{ __('Billing & Payment') }}</option>
                                <option value="Sales">{{ __('Sales') }}</option>
                                <option value="General Support">{{ __('General Support') }}</option>
                            </select>
                        </div>
                        <div class="col-md-6">
                            <label class="form-label fw-semibold">{{ __('Priority') }}</label>
                            <select name="priority" class="form-select">
                                <option value="low">{{ __('Low') }}</option>
                                <option value="medium" selected>{{ __('Medium') }}</option>
                                <option value="high">{{ __('High') }}</option>
                                <option value="urgent">{{ __('Urgent') }}</option>
                            </select>
                        </div>
                    </div>
                    <div class="mb-2">
                        <label class="form-label fw-semibold">{{ __('Message') }} *</label>
                        <textarea name="message" rows="5" class="form-control" required placeholder="{{ __('Describe your issue in detail...') }}"></textarea>
                    </div>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-light" data-bs-dismiss="modal">{{ __('Cancel') }}</button>
                    <button type="submit" class="btn btn-primary fw-bold">{{ __('Submit Ticket') }}</button>
                </div>
            </form>
        </div>
    </div>
</div>
@endsection
