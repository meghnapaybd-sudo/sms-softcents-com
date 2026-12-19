import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';

// 2-step register (PHP parity): step 1 shows the Terms & Conditions and
// requires accepting them, step 2 is the account form. The server also
// requires `terms` (rule.Accepted), so skipping the UI cannot bypass it.
export default function Register() {
    const [step, setStep] = useState<1 | 2>(1);
    const [agreed, setAgreed] = useState(false);
    const [showPassword, setShowPassword] = useState(false);

    return (
        <Layout title="Register">
            <div className={`${cardClass} max-w-md`}>
                <div className="mb-5 flex flex-wrap gap-2 text-sm">
                    <span
                        className={`rounded px-3 py-1.5 ${step === 1 ? 'bg-[#4876FF] font-medium text-white' : 'bg-slate-100 text-slate-600'}`}
                    >
                        Step 1: Terms &amp; Conditions
                    </span>
                    <span
                        className={`rounded px-3 py-1.5 ${step === 2 ? 'bg-[#4876FF] font-medium text-white' : 'bg-slate-100 text-slate-600'}`}
                    >
                        Step 2: Create Account
                    </span>
                </div>

                {step === 1 ? (
                    <div className="space-y-4">
                        <div className="max-h-64 overflow-y-auto rounded border border-slate-200 bg-slate-50 p-4 text-sm text-slate-700">
                            <p className="mb-2 font-semibold">SoftCents SMS — Terms &amp; Conditions</p>
                            <p className="mb-2">
                                By using this service you agree to send only lawful, permitted SMS. You must not
                                send spam or fraudulent messages, and you are responsible for keeping your
                                account secure.
                            </p>
                            <p className="mb-2">
                                SMS charges are deducted from your balance. SMS sent to a wrong number is not
                                refundable. Accounts that break these rules may be suspended.
                            </p>
                            <p>
                                For details, please read our{' '}
                                <Link href="/term/services" className="font-medium text-[#4876FF] underline">
                                    Terms of Service
                                </Link>{' '}
                                and{' '}
                                <Link href="/privacy" className="font-medium text-[#4876FF] underline">
                                    Privacy Policy
                                </Link>
                                .
                            </p>
                        </div>
                        <label className="flex items-start gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={agreed}
                                onChange={(e) => setAgreed(e.target.checked)}
                                className="mt-1 h-4 w-4 shrink-0"
                            />
                            I have read and agree to the Terms &amp; Conditions.
                        </label>
                        <button
                            type="button"
                            disabled={!agreed}
                            onClick={() => setStep(2)}
                            className={`${buttonClass} w-full sm:w-auto`}
                        >
                            Continue
                        </button>
                        <p className="text-sm text-slate-600">
                            Already have an account?{' '}
                            <Link href="/login" className="font-medium text-[#4876FF] hover:underline">
                                Login
                            </Link>
                        </p>
                    </div>
                ) : (
                    <Form action="/register" method="post" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <input type="hidden" name="terms" value="true" />
                                <label className="block text-sm">
                                    Name
                                    <input name="name" required autoComplete="name" placeholder="Your name" className={inputClass} />
                                    {errors.name && <span className="text-red-600">{errors.name}</span>}
                                </label>
                                <label className="block text-sm">
                                    Email
                                    <input
                                        name="email"
                                        type="email"
                                        required
                                        autoComplete="email"
                                        placeholder="Email address"
                                        className={inputClass}
                                    />
                                    {errors.email && <span className="text-red-600">{errors.email}</span>}
                                </label>
                                <label className="block text-sm">
                                    Mobile Number (01XXXXXXXXX)
                                    <input
                                        name="phone"
                                        type="tel"
                                        autoComplete="tel"
                                        placeholder="01XXXXXXXXX"
                                        className={inputClass}
                                    />
                                    {errors.phone && <span className="text-red-600">{errors.phone}</span>}
                                </label>
                                <div className="text-sm">
                                    <label htmlFor="register-password" className="block">
                                        Password
                                    </label>
                                    <div className="relative">
                                        <input
                                            id="register-password"
                                            name="password"
                                            type={showPassword ? 'text' : 'password'}
                                            required
                                            autoComplete="new-password"
                                            placeholder="Password"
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
                                {errors.terms && <span className="block text-sm text-red-600">{errors.terms}</span>}
                                <div className="flex flex-wrap items-center gap-3">
                                    <button type="submit" disabled={processing} className={buttonClass}>
                                        Create Account
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => setStep(1)}
                                        className="text-sm text-slate-600 underline"
                                    >
                                        ← Back to Terms
                                    </button>
                                </div>
                                <p className="text-sm text-slate-600">
                                    Already have an account?{' '}
                                    <Link href="/login" className="font-medium text-[#4876FF] hover:underline">
                                        Login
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
