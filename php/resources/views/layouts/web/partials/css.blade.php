<link rel="shortcut icon" type="image/x-icon" href="{{ asset(get_option('general')['favicon'] ?? 'assets/images/logo/favicon.png')}}">
<link rel="stylesheet" href="{{ asset('web/css/bootstrap.min.css') }}" />
<link rel="stylesheet" href="{{ asset('web/css/swiper-bundle.min.css') }}" />
<link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.5.1/css/all.min.css" integrity="sha512-DTOQO9RWCH3ppGqcWaEA1BIZOC6xxalwEsw9c2QQeAIftl+Vegovlnee1c9QX4TctnWMn13TZye+giMm8e2LwA==" crossorigin="anonymous" referrerpolicy="no-referrer" />
<link rel="stylesheet" href="{{ asset('web/fonts/fontawesome/css/fontawesome-all.min.css') }}?v=6.5.1" />
<link rel="stylesheet" href="{{ asset('assets/css/toastr.min.css') }}">
<link rel="stylesheet" href="{{ asset('web/css/lity.min.css') }}" />
<link rel="stylesheet" href="{{ asset('web/css/style.css') }}" />

@if (app()->getLocale() == 'ar')
<link rel="stylesheet" href="{{ asset('web/css/arabic.css') }}" />
<link rel="stylesheet" href="{{ asset('assets/css/bootstrap.rtl.min.css') }}">
@endif

@stack('css')
