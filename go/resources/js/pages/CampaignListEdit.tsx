import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { CampaignList } from '../types';

export default function CampaignListEdit({ list }: { list: CampaignList }) {
    return (
        <Layout title="Edit Campaign">
            <div className={`${cardClass} w-full max-w-3xl`}>
                <p className="mb-4 text-sm text-slate-600">
                    Recipient list: <strong>{list.name}</strong> · {list.total_numbers}numbers · Created{' '}
                    {new Date(list.created_at).toLocaleString()}
                </p>
                <Form action={`/campaign-lists/${list.id}`} method="put" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                Campaign Name
                                <input name="name" required defaultValue={list.name} className={inputClass} />
                                {errors.name && <span className="text-red-600">{errors.name}</span>}
                            </label>
                            <label className="block text-sm">
                                Numbers (separate by comma or new line)
                                <textarea name="numbers" required rows={8} defaultValue={list.numbers} className={inputClass} />
                                {errors.numbers && <span className="text-red-600">{errors.numbers}</span>}
                            </label>
                            <label className="block text-sm">
                                Description
                                <input name="description" defaultValue={list.description ?? ''} className={inputClass} />
                            </label>
                            <label className="block text-sm">
                                Status
                                <select name="status" defaultValue={list.status ? 'active' : 'deactive'} className={inputClass}>
                                    <option value="active">Active</option>
                                    <option value="deactive">Deactive</option>
                                </select>
                            </label>
                            <div className="flex flex-wrap gap-3">
                                <Link href="/campaigns" className="rounded-md border border-slate-300 px-4 py-2 text-sm">
                                    Cancel
                                </Link>
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Update Campaign
                                </button>
                                <Link href={`/campaigns/create?list=${list.id}`} className="px-2 py-2 text-sm text-[#4876FF] underline">
                                    Send Sms
                                </Link>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
