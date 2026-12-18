import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';

export default function Login() {
    return (
        <Layout title="Login">
            <div className={`${cardClass} max-w-md`}>
                <Form action="/login" method="post" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                Email
                                <input name="email" type="email" required className={inputClass} />
                                {errors.email && <span className="text-red-600">{errors.email}</span>}
                            </label>
                            <label className="block text-sm">
                                Password
                                <input name="password" type="password" required className={inputClass} />
                                {errors.password && <span className="text-red-600">{errors.password}</span>}
                            </label>
                            <label className="flex items-center gap-2 text-sm">
                                <input name="remember" type="checkbox" value="true" /> Remember me
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Login করুন
                            </button>
                            <p className="text-sm text-slate-600">
                                অ্যাকাউন্ট নেই? <Link href="/register" className="text-emerald-700 underline">Register করুন</Link>
                            </p>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
