import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';

/*
 * Login page mirrors the old PHP panel login (Sophia reference):
 * light blue-gray background, centered white rounded card, SMS TEXTSMS
 * logo pill, "Email address or username", password with show/hide eye,
 * full-width royal-blue "Log in" button. No sidebar/header.
 */
export default function Login() {
    const [showPassword, setShowPassword] = useState(false);
    return (
        <div className="flex min-h-screen flex-col items-center justify-center bg-[#eef2f7] px-4 py-10 font-[Roboto,Inter,sans-serif]">
            <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-lg sm:p-8">
                <div className="mb-6 flex justify-center">
                    <div className="flex items-center gap-2 rounded-full bg-slate-100 px-4 py-2">
                        <span className="flex h-9 w-10 items-center justify-center rounded-lg rounded-bl-sm bg-[#0095f6] text-xs font-extrabold text-white">
                            SMS
                        </span>
                        <span className="text-xl font-extrabold tracking-wide text-slate-900">TEXTSMS</span>
                    </div>
                </div>
                <Form action="/login" method="post" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <input
                                    name="email"
                                    type="text"
                                    required
                                    autoComplete="username"
                                    placeholder="Email address or username"
                                    className="w-full rounded-lg border border-slate-300 px-4 py-3 text-base focus:border-[#4876FF] focus:outline-none"
                                />
                                {errors.email && <span className="mt-1 block text-sm text-red-600">{errors.email}</span>}
                            </div>
                            <div>
                                <div className="relative">
                                    <input
                                        name="password"
                                        type={showPassword ? 'text' : 'password'}
                                        required
                                        autoComplete="current-password"
                                        placeholder="Password"
                                        className="w-full rounded-lg border border-slate-300 px-4 py-3 pr-12 text-base focus:border-[#4876FF] focus:outline-none"
                                    />
                                    <button
                                        type="button"
                                        aria-label={showPassword ? 'Hide password' : 'Show password'}
                                        onClick={() => setShowPassword((v) => !v)}
                                        className="absolute top-1/2 right-3 -translate-y-1/2 text-slate-500"
                                    >
                                        <svg viewBox="0 0 24 24" className="h-6 w-6" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                                            <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7z" />
                                            <circle cx="12" cy="12" r="3" />
                                            {!showPassword && <line x1="4" y1="4" x2="20" y2="20" />}
                                        </svg>
                                    </button>
                                </div>
                                {errors.password && (
                                    <span className="mt-1 block text-sm text-red-600">{errors.password}</span>
                                )}
                            </div>
                            <div className="flex items-center justify-between text-sm">
                                <label className="flex items-center gap-2 text-slate-600">
                                    <input name="remember" type="checkbox" value="true" /> Remember me
                                </label>
                                <Link href="/forgot-password" className="text-[#4876FF] hover:underline">
                                    Forgot password?
                                </Link>
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-[#4876FF] py-3 text-base font-bold text-white hover:bg-[#3560e0] disabled:opacity-50"
                            >
                                Log in
                            </button>
                            <p className="text-center text-sm text-slate-600">
                                Don't have an account?{' '}
                                <Link href="/register" className="font-medium text-[#4876FF] hover:underline">
                                    Register
                                </Link>
                            </p>
                        </>
                    )}
                </Form>
            </div>
            <p className="mt-6 text-center text-sm text-slate-500">
                <Link href="/" className="font-medium text-[#4876FF] hover:underline">
                    ← Back to Home
                </Link>
                <span className="mx-2 text-slate-300">|</span>
                Developed by <span className="font-semibold text-[#4876FF]">Softcents SMS</span>
            </p>
        </div>
    );
}
