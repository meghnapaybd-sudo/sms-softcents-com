import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';

export default function ResetPassword({ token, email, valid }: { token: string; email: string; valid: boolean }) {
    const [showPassword, setShowPassword] = useState(false);
    return (
        <Layout title="Reset Password">
            <div className={`${cardClass} max-w-md`}>
                <h2 className="mb-4 text-lg font-bold">Set a new password</h2>
                {!valid ? (
                    <p className="text-sm text-red-600">
                        This reset link is invalid or has expired.{' '}
                        <Link href="/forgot-password" className="font-medium text-[#4876FF] underline">
                            Request a new link
                        </Link>
                    </p>
                ) : (
                    <Form action="/reset-password" method="post" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <input type="hidden" name="token" value={token} />
                                <label className="block text-sm">
                                    Email
                                    <input
                                        name="email"
                                        type="email"
                                        required
                                        readOnly
                                        defaultValue={email}
                                        autoComplete="username"
                                        className={`${inputClass} bg-slate-50`}
                                    />
                                    {errors.email && <span className="text-red-600">{errors.email}</span>}
                                </label>
                                <div className="text-sm">
                                    <label htmlFor="reset-password" className="block">
                                        New Password
                                    </label>
                                    <div className="relative">
                                        <input
                                            id="reset-password"
                                            name="password"
                                            type={showPassword ? 'text' : 'password'}
                                            required
                                            autoComplete="new-password"
                                            placeholder="New password"
                                            className={`${inputClass} pr-12`}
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
                                    {errors.password && <span className="text-red-600">{errors.password}</span>}
                                </div>
                                <label className="block text-sm">
                                    Confirm Password
                                    <input
                                        name="password_confirmation"
                                        type={showPassword ? 'text' : 'password'}
                                        required
                                        autoComplete="new-password"
                                        placeholder="Confirm password"
                                        className={inputClass}
                                    />
                                </label>
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Reset Password
                                </button>
                                <p className="text-sm text-slate-600">
                                    <Link href="/login" className="font-medium text-[#4876FF] hover:underline">
                                        Back to Login
                                    </Link>
                                </p>
                            </>
                        )}
                    </Form>
                )}
            </div>
        </Layout>
    );
}
