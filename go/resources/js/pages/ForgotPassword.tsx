import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';

export default function ForgotPassword() {
    return (
        <Layout title="Forgot Password">
            <div className={`${cardClass} max-w-md`}>
                <h2 className="mb-2 text-lg font-bold">Forgot your password?</h2>
                <p className="mb-4 text-sm text-slate-600">
                    Enter your email address and we will send you a password reset link.
                </p>
                <Form action="/forgot-password" method="post" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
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
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Send Reset Link
                            </button>
                            <p className="text-sm text-slate-600">
                                Remembered it?{' '}
                                <Link href="/login" className="font-medium text-[#4876FF] hover:underline">
                                    Back to Login
                                </Link>
                            </p>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
