import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, Plan } from '../types';

interface Props {
    plans: Paginator<Plan>;
    subscribers: number;
}

function PlanFields({ plan }: { plan?: Plan }) {
    return (
        <>
            <label className="block text-sm">Plan Title *<input name="title" required defaultValue={plan?.title ?? ''} placeholder="Plan name" className={inputClass} /></label>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <label className="text-sm">Price (paisa)
                    <input name="price_paisa" type="number" min="0" defaultValue={plan?.price_paisa ?? 0} className={inputClass} />
                </label>
                <label className="text-sm">Total SMS
                    <input name="total_sms" type="number" min="0" defaultValue={plan?.total_sms ?? 0} className={inputClass} />
                </label>
            </div>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <label className="text-sm">Masking rate (paisa)
                    <input name="masking_rate_paisa" type="number" min="0" defaultValue={plan?.masking_rate_paisa ?? 0} className={inputClass} />
                </label>
                <label className="text-sm">Non-masking rate (paisa)
                    <input name="non_masking_rate_paisa" type="number" min="0" defaultValue={plan?.non_masking_rate_paisa ?? 0} className={inputClass} />
                </label>
            </div>
            <label className="block text-sm">Duration<select name="duration" defaultValue={plan?.duration ?? 'monthly'} className={inputClass}>
                <option value="weekly">Weekly</option>
                <option value="15_days">15 Days</option>
                <option value="monthly">Monthly</option>
                <option value="3_monthly">3 Monthly</option>
                <option value="6_monthly">6 Monthly</option>
                <option value="yearly">Yearly</option>
            </select></label>
            <label className="block text-sm">Features<textarea name="features" rows={3} defaultValue={plan?.features ?? ''} placeholder="Features (one per line)" className={inputClass} /></label>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" name="allow_api" value="true" defaultChecked={plan?.allow_api ?? true} /> Allow Api? (Yes)
            </label>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" name="status" value="true" defaultChecked={plan?.status ?? true} /> Status: Active
            </label>
        </>
    );
}

export default function AdminPlans({ plans, subscribers }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="Plans">
            <p className="mb-4 text-sm text-slate-600">Total plan subscribers: <strong>{subscribers}</strong></p>
            <div className="mb-4"><a href="#add-plan" className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">+ Add New Plan</a></div>
            <div className="mb-3">
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => router.post('/admin/plans/delete-all', { ids: selected })}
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
                            <th className="px-4 py-2">Plan</th>
                            <th className="px-4 py-2">Price</th>
                            <th className="px-4 py-2">Rate (M/NM)</th>
                            <th className="px-4 py-2">SMS / Duration</th>
                            <th className="px-4 py-2">Allow Api?</th>
                            <th className="px-4 py-2">Features</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                            <th className="px-4 py-2"></th>
                        </tr>
                    </thead>
                    <tbody>
                        {plans.data.map((p) => (
                            <tr key={p.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(p.id)} onChange={() => toggle(p.id)} />
                                </td>
                                <td className="px-4 py-2">
                                    <strong>{p.title}</strong>
                                    <details className="mt-1">
                                        <summary className="cursor-pointer text-[#4876FF] underline">Edit</summary>
                                        <Form action={`/admin/plans/${p.id}`} method="put" className="mt-2 w-full max-w-80 space-y-2">
                                            {({ errors, processing }) => (
                                                <>
                                                    <PlanFields plan={p} />
                                                    {Object.values(errors).map((e) => (
                                                        <span key={e} className="block text-sm text-red-600">{e}</span>
                                                    ))}
                                                    <button type="submit" disabled={processing} className={buttonClass}>Save</button>
                                                </>
                                            )}
                                        </Form>
                                    </details>
                                </td>
                                <td className="px-4 py-2">৳{(p.price_paisa / 100).toFixed(2)}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{p.masking_rate_paisa} / {p.non_masking_rate_paisa} paisa</td>
                                <td className="px-4 py-2 whitespace-nowrap">{p.total_sms} / {p.duration}</td>
                                <td className="px-4 py-2">{p.allow_api ? 'Yes' : 'No'}</td>
                                <td className="max-w-56 px-4 py-2 whitespace-pre-wrap">{p.features ?? '—'}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${p.status ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{p.status ? 'Active' : 'Deactive'}</span></td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-col items-start gap-1">
                                        <button type="button" onClick={() => router.post(`/admin/plans/${p.id}/status`)} className="text-[#4876FF] underline">
                                            {p.status ? 'Make Inactive' : 'Make Active'}
                                        </button>
                                        <button type="button" onClick={() => router.delete(`/admin/plans/${p.id}`)} className="text-red-600 underline">Delete</button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {plans.data.length === 0 && (
                            <tr><td colSpan={9} className="px-4 py-6 text-center text-slate-500">No plans found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={plans.prev_page_url} next={plans.next_page_url} />
            <div id="add-plan" className={`${cardClass} mt-6 max-w-3xl`}>
                <h2 className="mb-3 font-semibold">Add New Plan</h2>
                <Form action="/admin/plans" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <PlanFields />
                            {Object.values(errors).map((e) => (
                                <span key={e} className="block text-sm text-red-600">{e}</span>
                            ))}
                            <button type="submit" disabled={processing} className={buttonClass}>Save</button>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
