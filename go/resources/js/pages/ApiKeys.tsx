import { Form, usePage } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import ClientSecretCard from '../components/ClientSecretCard';
import type { ApiKey, Paginator } from '../types';

export default function ApiKeys({ keys, client_id, has_secret }: { keys: Paginator<ApiKey>; client_id: string; has_secret: boolean }) {
    const page = usePage();
    const plain = page.flash?.api_key;

    return (
        <Layout title="API Key">
            <ClientSecretCard client_id={client_id} has_secret={has_secret} />
            {typeof plain === 'string' && (
                <div className="mb-6 rounded border border-amber-300 bg-amber-50 px-4 py-3 text-sm">
                    <p className="mb-1 font-medium">New API key (copy it now — it will not be shown again):</p>
                    <code className="break-all">{plain}</code>
                </div>
            )}
            <details className="mb-4">
                <summary className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ New API Key</summary>
                <div className="mt-3 max-w-md rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-4 shadow-sm sm:p-5">
                <Form action="/api-keys" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required placeholder="e.g. Website" className={inputClass} />
                            {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                            <button type="submit" disabled={processing} className={buttonClass}>Create Key</button>
                        </>
                    )}
                </Form>
                <p className="mt-4 text-sm text-slate-600">
                    Usage: <code>POST /api/sms/send</code> — header <code>X-API-Key: &lt;key&gt;</code>, body{' '}
                    <code>{'{"to":"01712345678","message":"..." }'}</code>
                </p>
                </div>
            </details>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">Name</th>
                            <th className="px-4 py-2">Prefix</th>
                            <th className="px-4 py-2">Last Used</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {keys.data.map((k) => (
                            <tr key={k.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{k.name}</td>
                                <td className="px-4 py-2"><code>{k.prefix}…</code></td>
                                <td className="px-4 py-2">{k.last_used_at ? new Date(k.last_used_at).toLocaleString() : '—'}</td>
                                <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${k.revoked_at ? 'bg-red-100 text-red-800' : 'bg-emerald-100 text-emerald-800'}`}>{k.revoked_at ? 'Revoked' : 'Active'}</span></td>
                                <td className="px-4 py-2">
                                    {!k.revoked_at && (
                                        <Form action={`/api-keys/${k.id}`} method="delete">
                                            <button type="submit" title="Revoke" aria-label="Revoke API key" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">✕ Revoke</button>
                                        </Form>
                                    )}
                                </td>
                            </tr>
                        ))}
                        {keys.data.length === 0 && (
                            <tr><td colSpan={5} className="px-4 py-6 text-center text-slate-500">No API key yet.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={keys.prev_page_url} next={keys.next_page_url} />
        </Layout>
    );
}
