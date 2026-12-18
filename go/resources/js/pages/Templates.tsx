import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SmsTemplate } from '../types';

export default function Templates({ templates, search }: { templates: Paginator<SmsTemplate>; search: string }) {
    return (
        <Layout title="SMS Templates">
            <div className={`${cardClass} mb-8 max-w-xl`}>
                <h2 className="mb-3 font-semibold">নতুন Template</h2>
                <Form action="/templates" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required maxLength={250} placeholder="Template-এর নাম" className={inputClass} />
                            {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                            <textarea name="text" required rows={4} placeholder="SMS-এর লেখা" className={inputClass} />
                            {errors.text && <span className="text-sm text-red-600">{errors.text}</span>}
                            <label className="flex items-center gap-2 text-sm">
                                <input name="status" type="checkbox" value="true" defaultChecked /> Active
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>Template তৈরি করুন</button>
                        </>
                    )}
                </Form>
            </div>

            <Form action="/templates" method="get" className="mb-4 flex max-w-xl gap-2">
                <input name="search" defaultValue={search} placeholder="নাম বা লেখা দিয়ে খুঁজুন" className={inputClass} />
                <button type="submit" className={buttonClass}>খুঁজুন</button>
            </Form>

            <Form action="/templates/delete-all" method="post" className="mb-3">
                <button type="submit" className="text-sm text-red-600 underline">সব Template মুছুন</button>
            </Form>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">নাম</th>
                            <th className="px-4 py-2">লেখা</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2"></th>
                        </tr>
                    </thead>
                    <tbody>
                        {templates.data.map((t) => (
                            <tr key={t.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2 font-medium">{t.name}</td>
                                <td className="max-w-md px-4 py-2 whitespace-pre-wrap">{t.text}</td>
                                <td className="px-4 py-2">{t.status ? 'Active' : 'Inactive'}</td>
                                <td className="px-4 py-2">
                                    <div className="flex gap-3">
                                        <Form action={`/templates/${t.id}/toggle-status`} method="post">
                                            <button type="submit" className="text-emerald-700 underline">{t.status ? 'বন্ধ করুন' : 'চালু করুন'}</button>
                                        </Form>
                                        <Form action={`/templates/${t.id}`} method="delete">
                                            <button type="submit" className="text-red-600 underline">মুছুন</button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {templates.data.length === 0 && (
                            <tr>
                                <td colSpan={4} className="px-4 py-6 text-center text-slate-500">
                                    কোনো template নেই।
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={templates.prev_page_url} next={templates.next_page_url} />
        </Layout>
    );
}
