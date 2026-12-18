import { Form, usePage } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { ApiKey, Paginator } from '../types';

export default function ApiKeys({ keys }: { keys: Paginator<ApiKey> }) {
    const page = usePage();
    const plain = page.flash?.api_key;

    return (
        <Layout title="API Keys">
            {typeof plain === 'string' && (
                <div className="mb-6 rounded border border-amber-300 bg-amber-50 px-4 py-3 text-sm">
                    <p className="mb-1 font-medium">নতুন API key (এখনই কপি করুন — আর দেখানো হবে না):</p>
                    <code className="break-all">{plain}</code>
                </div>
            )}
            <div className={`${cardClass} mb-8 max-w-md`}>
                <h2 className="mb-3 font-semibold">নতুন API Key</h2>
                <Form action="/api-keys" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required placeholder="যেমন: Website" className={inputClass} />
                            {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                            <button type="submit" disabled={processing} className={buttonClass}>Key বানান</button>
                        </>
                    )}
                </Form>
                <p className="mt-4 text-sm text-slate-600">
                    ব্যবহার: <code>POST /api/sms/send</code> — header <code>X-API-Key: &lt;key&gt;</code>, body{' '}
                    <code>{'{"to":"01712345678","message":"..." }'}</code>
                </p>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">নাম</th>
                            <th className="px-4 py-2">Prefix</th>
                            <th className="px-4 py-2">শেষ ব্যবহার</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2"></th>
                        </tr>
                    </thead>
                    <tbody>
                        {keys.data.map((k) => (
                            <tr key={k.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{k.name}</td>
                                <td className="px-4 py-2"><code>{k.prefix}…</code></td>
                                <td className="px-4 py-2">{k.last_used_at ? new Date(k.last_used_at).toLocaleString() : '—'}</td>
                                <td className="px-4 py-2">{k.revoked_at ? 'Revoked' : 'Active'}</td>
                                <td className="px-4 py-2">
                                    {!k.revoked_at && (
                                        <Form action={`/api-keys/${k.id}`} method="delete">
                                            <button type="submit" className="text-red-600 underline">Revoke</button>
                                        </Form>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={keys.prev_page_url} next={keys.next_page_url} />
        </Layout>
    );
}
