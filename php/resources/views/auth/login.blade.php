@extends('layouts.auth.app')

@section('title')
    {{ __('Log in') }}
@endsection

@php
    $general = get_option('general');
    $brandTitle = $general['title'] ?? env("APP_NAME", "Softcents SMS");
    $brandLogo = $general['front_logo'] ?? $general['logo'] ?? null;
    $words = preg_split('/\s+/', (string) $brandTitle) ?: [];
    $initials = mb_strtoupper(mb_substr($words[0] ?? 'S', 0, 1).mb_substr($words[1] ?? '', 0, 1));
    $initials = $initials !== '' ? $initials : 'SS';
@endphp

@push('css')
<style>
    body {
        background-color: #f6f8fd !important;
        font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif !important;
        margin: 0 !important;
        padding: 0 !important;
        min-height: 100vh;
    }

    .sms-auth {
        display: flex;
        align-items: center;
        justify-content: center;
        min-height: 100vh;
        padding: 40px 20px;
    }

    .sms-auth__card {
        width: 100%;
        max-width: 404px;
        padding: 40px 34px 30px;
        border-radius: 20px;
        background: #ffffff;
        border: 1px solid #e8edf7;
        box-shadow: 0 24px 48px -32px rgba(11, 26, 54, 0.35);
    }

    .sms-auth__head {
        display: flex;
        justify-content: center;
        margin-bottom: 24px;
    }

    .sms-auth__logo {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        min-width: 64px;
        height: 64px;
        padding: 0 14px;
        border-radius: 18px;
        background: #eef3ff;
        border: 1px solid #e0e8fb;
        overflow: hidden;
    }

    .sms-auth__logo img {
        max-width: 220px;
        max-height: 40px;
        object-fit: contain;
    }

    .sms-auth__mark {
        font-size: 18px;
        font-weight: 800;
        letter-spacing: 0.04em;
        color: #3560e8;
    }

    .sms-auth__card .form-control {
        width: 100%;
        height: 46px;
        font-size: 15px;
        padding: 0 14px;
        border: 1px solid #e2e8f4;
        border-radius: 11px;
        background-color: #fbfcff;
        color: #1c1e21;
        line-height: normal;
        transition: border-color .15s ease-in-out, box-shadow .15s ease-in-out;
    }

    .sms-auth__card .form-control:focus {
        border-color: #3560e8;
        box-shadow: 0 0 0 3px rgba(53, 96, 232, 0.14);
        outline: none;
        background: #ffffff;
    }

    .sms-auth__card .fb-input-box {
        position: relative;
        margin-bottom: 14px;
    }

    .sms-auth__card .password-box .form-control {
        padding-right: 46px;
    }

    .sms-auth__card .hide-pass {
        position: absolute;
        right: 14px;
        top: 50%;
        transform: translateY(-50%);
        cursor: pointer;
        user-select: none;
        width: 24px;
        height: 24px;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .sms-auth__card .hide-pass img {
        width: 20px;
        height: 20px;
        opacity: 0.6;
    }

    .sms-auth__card .submit-btn {
        width: 100%;
        height: 46px;
        background-color: #3560e8;
        color: #ffffff !important;
        font-size: 15px;
        font-weight: 600;
        border: none;
        border-radius: 11px;
        cursor: pointer;
        display: flex;
        align-items: center;
        justify-content: center;
        margin-top: 6px;
        transition: background-color 0.15s ease-in-out;
    }

    .sms-auth__card .submit-btn:hover {
        background-color: #2a4fce;
    }

    @media (max-width: 480px) {
        .sms-auth {
            align-items: flex-start;
            padding: 24px 16px 36px;
        }
        .sms-auth__card {
            padding: 30px 22px 24px;
            border-radius: 16px;
        }
    }
</style>
@endpush

@section('main_content')
<div class="sms-auth">
    <div class="sms-auth__card">
        <div class="sms-auth__head">
            <span class="sms-auth__logo">
                @if(!empty($brandLogo))
                    <img src="{{ asset($brandLogo) }}" alt="{{ $brandTitle }}">
                @else
                    <span class="sms-auth__mark">{{ $initials }}</span>
                @endif
            </span>
        </div>

        <form method="POST" action="{{ route('login') }}" class="ajaxform_instant_reload">
            @csrf

            <div class="fb-input-box">
                <input type="text" name="email" class="form-control" placeholder="{{ __('Email address or username') }}" required autofocus>
            </div>

            <div class="fb-input-box password-box">
                <input type="password" name="password" class="form-control password" placeholder="{{ __('Password') }}" required>
                <span class="hide-pass">
                    <img src="{{ asset('assets/images/icons/Hide.svg') }}" alt="Hide">
                    <img src="{{ asset('assets/images/icons/show.svg') }}" alt="Show">
                </span>
            </div>

            <button type="submit" class="submit-btn">{{ __('Log in') }}</button>
        </form>
    </div>
</div>
@endsection

@push('js')
<script src="{{ asset('assets/js/auth.js') }}"></script>
@endpush
