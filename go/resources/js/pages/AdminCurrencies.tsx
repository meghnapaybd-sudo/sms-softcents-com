import { Form, router } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Currency, Paginator } from '../types';

interface Props {
    currencies: Paginator<Currency>;
    search: string;
}

function CurrencyFields({ currency }: { currency?: Currency }) {
    return (
        <>
            <label className="block text-sm">Name *<input name="name" required defaultValue={currency?.name ?? ''} placeholder="Name (e.g. Bangladeshi Taka)" className={inputClass} /></label>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <label className="block text-sm">Code *<input name="code" required defaultValue={currency?.code ?? ''} placeholder="Code (BDT)" className={inputClass} /></label>
                <label className="block text-sm">Rate<input name="rate" type="number" step="any" min="0" defaultValue={currency?.rate ?? 1} placeholder="Rate" className={inputClass} /></label>
            </div>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <label className="block text-sm">Symbol<input name="symbol" defaultValue={currency?.symbol ?? ''} placeholder="Symbol (৳)" className={inputClass} /></label>
                <label className="block text-sm">Position<select name="position" defaultValue={currency?.position ?? 'left'} className={inputClass}>
                    <option value="left">Symbol on left</option>
                    <option value="right">Symbol on right</option>
                </select></label>
            </div>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" name="status" value="true" defaultChecked={currency?.status ?? true} /> Active
            </label>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" name="is_default" value="true" defaultChecked={currency?.is_default ?? false} /> Default currency
            </label>
        </>
    );
}

export default function AdminCurrencies({ currencies, search }: Props) {
    return (
        <Layout title="Currency List">
            <Form action="/admin/currencies" method="get" className="mb-4 flex gap-2">
                <input name="search" defaultValue={search} placeholder="Search by name, code or symbol" className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                <button type="submit" className={buttonClass}>Search</button>
            </Form>
            <div className="mb-4"><a href="#add-currency" className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">+ Add Currency</a></div>

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[900px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Name</th>
                            <th className="px-4 py-2">Code</th>
                            <th className="px-4 py-2">Rate</th>
                            <th className="px-4 py-2">Symbol</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Default</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {currencies.data.map((c, i) => (
                            <tr key={c.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    <strong>{c.name}</strong>
                                    {c.is_default && <span className="ml-2 rounded bg-emerald-100 px-2 py-0.5 text-xs text-emerald-800">Default</span>}
                                    <details className="mt-1">
                                        <summary className="cursor-pointer text-[#4876FF] underline">Edit</summary>
                                        <Form action={`/admin/currencies/${c.id}`} method="put" className="mt-2 w-full max-w-80 space-y-2">
                                            {({ errors, processing }) => (
                                                <>
                                                    <CurrencyFields currency={c} />
                                                    {Object.values(errors).map((e) => (
                                                        <span key={e} className="block text-sm text-red-600">{e}</span>
                                                    ))}
                                                    <button type="submit" disabled={processing} className={buttonClass}>Update</button>
                                                </>
                                            )}
                                        </Form>
                                    </details>
                                </td>
                                <td className="px-4 py-2">{c.code}</td>
                                <td className="px-4 py-2">{c.rate}</td>
                                <td className="px-4 py-2">{c.symbol ?? '—'} ({c.position ?? 'left'})</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${c.status ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{c.status ? 'Active' : 'Inactive'}</span></td>
                                <td className="px-4 py-2">{c.is_default ? 'Yes' : 'No'}</td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-col items-start gap-1">
                                        {!c.is_default && (
                                            <button type="button" onClick={() => router.post(`/admin/currencies/${c.id}/default`)} className="text-[#4876FF] underline">
                                                Make Default
                                            </button>
                                        )}
                                        <button type="button" onClick={() => router.delete(`/admin/currencies/${c.id}`)} className="text-red-600 underline">Delete</button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {currencies.data.length === 0 && (
                            <tr><td colSpan={8} className="px-4 py-6 text-center text-slate-500">No currencies found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={currencies.prev_page_url} next={currencies.next_page_url} />
            <div id="add-currency" className={`${cardClass} mt-6 max-w-3xl`}>
                <h2 className="mb-3 font-semibold">Add Currency</h2>
                <Form action="/admin/currencies" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <CurrencyFields />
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
