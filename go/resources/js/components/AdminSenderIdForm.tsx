import { Form, Link } from '@inertiajs/react';
import { buttonClass, cardClass, inputClass } from './Layout';
import type { SenderId, SmsGateway, User } from '../types';

interface Props {
    sender?: SenderId;
    users: User[];
    gateways: SmsGateway[];
}

/** Create/Edit Senderid form (PHP admin/senderids/create|edit). */
export default function AdminSenderIdForm({ sender, users, gateways }: Props) {
    const editing = Boolean(sender);
    return (
        <div className={`${cardClass} max-w-3xl`}>
            <Form
                action={editing ? `/admin/sender-ids/${sender!.id}` : '/admin/sender-ids'}
                method={editing ? 'put' : 'post'}
                className="space-y-3"
            >
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label className="mb-1 block text-sm">Select Customer (required)</label>
                            <select name="user_id" required defaultValue={String(sender?.user_id ?? '')} className={inputClass}>
                                <option value="">Select a customer</option>
                                {users.map((u) => (
                                    <option key={u.id} value={u.id}>
                                        {u.name} ({u.role}) — {u.email}
                                    </option>
                                ))}
                            </select>
                            {errors.user_id && <span className="block text-sm text-red-600">{errors.user_id}</span>}
                        </div>
                        <div>
                            <label className="mb-1 block text-sm">Sender Id</label>
                            <input
                                name="name"
                                required
                                maxLength={20}
                                defaultValue={sender?.name ?? ''}
                                placeholder="Enter sender id"
                                className={inputClass}
                            />
                            {errors.name && <span className="block text-sm text-red-600">{errors.name}</span>}
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div>
                                <label className="mb-1 block text-sm">Type</label>
                                <select name="type" defaultValue={sender && !sender.masking ? 'non-masking' : 'masking'} className={inputClass}>
                                    <option value="masking">Masking</option>
                                    <option value="non-masking">Non-Masking</option>
                                </select>
                                {errors.type && <span className="block text-sm text-red-600">{errors.type}</span>}
                            </div>
                            <div>
                                <label className="mb-1 block text-sm">SMS Gateway</label>
                                <select name="gateway_id" defaultValue={String(sender?.gateway_id ?? 0)} className={inputClass}>
                                    <option value="0">Select a Sms Gateway (default)</option>
                                    {gateways.map((g) => (
                                        <option key={g.id} value={g.id}>
                                            {g.name} ({g.driver}){g.status ? '' : ' — inactive'}
                                        </option>
                                    ))}
                                </select>
                                {errors.gateway_id && <span className="block text-sm text-red-600">{errors.gateway_id}</span>}
                            </div>
                            <div>
                                <label className="mb-1 block text-sm">Status</label>
                                <select name="status" defaultValue={sender?.status ?? 'approved'} className={inputClass}>
                                    <option value="approved">Active (Approved)</option>
                                    <option value="pending">Pending</option>
                                    <option value="rejected">Deactive (Rejected)</option>
                                </select>
                                {errors.status && <span className="block text-sm text-red-600">{errors.status}</span>}
                            </div>
                            <label className="flex items-center gap-2 self-end pb-2 text-sm">
                                <input type="checkbox" name="is_default" value="true" defaultChecked={Boolean(sender?.is_default)} />
                                Customer's default Sender ID
                            </label>
                        </div>
                        <div className="flex flex-wrap gap-3">
                            <button type="submit" disabled={processing} className={buttonClass}>
                                {editing ? 'Update' : 'Save'}
                            </button>
                            <Link href="/admin/sender-ids" className="inline-flex items-center text-sm text-slate-600 underline">
                                Cancel — Manage Senderids
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </div>
    );
}
