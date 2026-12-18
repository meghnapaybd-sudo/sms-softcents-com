import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SenderId } from '../types';

export default function SenderIds({ senders }: { senders: Paginator<SenderId> }) {
    return (
        <Layout title="Sender ID">
            <div className={`${cardClass} mb-8 max-w-md`}>
                <h2 className="mb-3 font-semibold">নতুন Sender ID অনুরোধ</h2>
                <Form action="/sender-ids" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required maxLength={11} placeholder="যেমন: SoftCents" className={inputClass} />
                            {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                            <label className="flex items-center gap-2 text-sm">
                                <input name="masking" type="checkbox" value="true" /> Masking Sender ID
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>অনুরোধ পাঠান</button>
                        </>
                    )}
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">Sender ID</th>
                            <th className="px-4 py-2">ধরন</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2"></th>
                        </tr>
                    </thead>
                    <tbody>
                        {senders.data.map((s) => (
                            <tr key={s.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{s.name}</td>
                                <td className="px-4 py-2">{s.masking ? 'Masking' : 'Non-masking'}</td>
                                <td className="px-4 py-2">{s.status}</td>
                                <td className="px-4 py-2">
                                    <Form action={`/sender-ids/${s.id}`} method="delete">
                                        <button type="submit" className="text-red-600 underline">মুছুন</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={senders.prev_page_url} next={senders.next_page_url} />
        </Layout>
    );
}
