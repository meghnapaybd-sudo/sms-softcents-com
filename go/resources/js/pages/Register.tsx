import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';

export default function Register() {
    return (
        <Layout title="Register — নতুন অ্যাকাউন্ট">
            <div className={`${cardClass} max-w-md`}>
                <Form action="/register" method="post" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                নাম
                                <input name="name" required className={inputClass} />
                                {errors.name && <span className="text-red-600">{errors.name}</span>}
                            </label>
                            <label className="block text-sm">
                                Email
                                <input name="email" type="email" required className={inputClass} />
                                {errors.email && <span className="text-red-600">{errors.email}</span>}
                            </label>
                            <label className="block text-sm">
                                মোবাইল নম্বর (01XXXXXXXXX)
                                <input name="phone" className={inputClass} />
                                {errors.phone && <span className="text-red-600">{errors.phone}</span>}
                            </label>
                            <label className="block text-sm">
                                Password
                                <input name="password" type="password" required className={inputClass} />
                                {errors.password && <span className="text-red-600">{errors.password}</span>}
                            </label>
                            <label className="block text-sm">
                                Password আবার
                                <input name="password_confirmation" type="password" required className={inputClass} />
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>
                                অ্যাকাউন্ট খুলুন
                            </button>
                            <p className="text-sm text-slate-600">
                                অ্যাকাউন্ট আছে? <Link href="/login" className="text-emerald-700 underline">Login করুন</Link>
                            </p>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
