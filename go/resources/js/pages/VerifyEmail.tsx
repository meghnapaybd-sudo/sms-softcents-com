import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass } from '../components/Layout';

export default function VerifyEmail({ email, verified }: { email: string; verified: boolean }) {
    return (
        <Layout title="Verify Email">
            <div className={`${cardClass} max-w-md`}>
                <h2 className="mb-2 text-lg font-bold">Verify your email</h2>
                {verified ? (
                    <>
                        <p className="mb-4 text-sm text-emerald-700">
                            Your email ({email}) is verified.
                        </p>
                        <Link href="/dashboard" className={buttonClass}>
                            Go to Dashboard
                        </Link>
                    </>
                ) : (
                    <>
                        <p className="mb-4 text-sm text-slate-600">
                            A verification link has been sent to {email}. If you did not receive it, send it again.
                        </p>
                        <Form action="/email/verification-notification" method="post">
                            {({ processing }) => (
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Resend Verification Link
                                </button>
                            )}
                        </Form>
                    </>
                )}
            </div>
        </Layout>
    );
}
