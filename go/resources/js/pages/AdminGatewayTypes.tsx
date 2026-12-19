import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { GatewayType, Paginator } from '../types';

function TypeFields({ type }: { type?: GatewayType }) {
    return (
        <>
            <label className="block text-sm">Name *<input name="name" required defaultValue={type?.name ?? ''} placeholder="Gateway type name" className={inputClass} /></label>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <label className="block text-sm">Driver<input name="driver" defaultValue={type?.driver ?? ''} placeholder="Driver (anbernet, panel…)" className={inputClass} /></label>
                <label className="block text-sm">Namespace (Optional)<input name="namespace" defaultValue={type?.namespace ?? ''} placeholder="Namespace (Optional)" className={inputClass} /></label>
            </div>
            <textarea
                name="inputs"
                rows={4}
                defaultValue={type?.inputs ?? ''}
                placeholder={'Input definitions JSON — field names/labels only, no credential values'}
                className={inputClass}
            />
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" name="status" value="true" defaultChecked={type?.status ?? true} /> Active
            </label>
        </>
    );
}

export default function AdminGatewayTypes({ types, search }: { types: Paginator<GatewayType>; search?: string }) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="Gateway Types">
            <Form action="/admin/gateway-types" method="get" className="mb-4 flex gap-2">
                <input name="search" defaultValue={search ?? ''} placeholder="Search" className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                <button type="submit" className={buttonClass}>Search</button>
            </Form>
            <div className="mb-4"><a href="#add-gateway-type" className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">+ Add New Gateway Type</a></div>
            <div className="mb-3">
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => router.post('/admin/gateway-types/delete-all', { ids: selected })}
                    className="text-sm text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[900px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Name</th>
                            <th className="px-4 py-2">Driver</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Created At</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {types.data.map((t, i) => (
                            <tr key={t.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(t.id)} onChange={() => toggle(t.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    <strong>{t.name}</strong>
                                    {t.namespace && <span className="block text-slate-500">{t.namespace}</span>}
                                    <details className="mt-1">
                                        <summary className="cursor-pointer text-[#4876FF] underline">Edit</summary>
                                        <Form action={`/admin/gateway-types/${t.id}`} method="put" className="mt-2 w-full max-w-80 space-y-2">
                                            {({ errors, processing }) => (
                                                <>
                                                    <TypeFields type={t} />
                                                    {Object.values(errors).map((e) => (
                                                        <span key={e} className="block text-sm text-red-600">{e}</span>
                                                    ))}
                                                    <button type="submit" disabled={processing} className={buttonClass}>Update</button>
                                                </>
                                            )}
                                        </Form>
                                    </details>
                                </td>
                                <td className="px-4 py-2">{t.driver ?? '—'}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${t.status ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{t.status ? 'Active' : 'Inactive'}</span></td>
                                <td className="px-4 py-2 whitespace-nowrap">{String(t.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                <td className="px-4 py-2">
                                    <button type="button" onClick={() => router.delete(`/admin/gateway-types/${t.id}`)} className="text-red-600 underline">Delete</button>
                                </td>
                            </tr>
                        ))}
                        {types.data.length === 0 && (
                            <tr><td colSpan={7} className="px-4 py-6 text-center text-slate-500">No gateway types found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={types.prev_page_url} next={types.next_page_url} />
            <div id="add-gateway-type" className={`${cardClass} mt-6 max-w-3xl`}>
                <h2 className="mb-3 font-semibold">Add New Gateway Type</h2>
                <Form action="/admin/gateway-types" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <TypeFields />
                            {Object.values(errors).map((e) => (
                                <span key={e} className="block text-sm text-red-600">{e}</span>
                            ))}
                            <button type="submit" disabled={processing} className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">+ Create</button>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
