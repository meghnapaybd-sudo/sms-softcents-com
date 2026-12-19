import { Form, Link } from '@inertiajs/react';
import { buttonClass, cardClass, inputClass } from './Layout';
import type { User } from '../types';

export interface CampaignGroup {
    id: number;
    user_id?: number | null;
    name: string;
    numbers: string;
    total_numbers: number;
    description?: string | null;
    status: boolean;
    created_at: string;
    user?: User | null;
}

interface Props {
    group?: CampaignGroup;
    users: User[];
}

/** Create/Edit Campaign form (PHP admin/campaigns/create|edit).
 * Saving a campaign group never sends SMS. */
export default function AdminCampaignGroupForm({ group, users }: Props) {
    const editing = Boolean(group);
    return (
        <div className={`${cardClass} max-w-3xl`}>
            <Form
                action={editing ? `/admin/campaign-groups/${group!.id}` : '/admin/campaign-groups'}
                method={editing ? 'put' : 'post'}
                className="space-y-3"
            >
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label className="mb-1 block text-sm">Campaign Name *</label>
                            <input
                                name="name"
                                required
                                defaultValue={group?.name ?? ''}
                                placeholder="Enter campaign name"
                                className={inputClass}
                            />
                            {errors.name && <span className="block text-sm text-red-600">{errors.name}</span>}
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div>
                                <label className="mb-1 block text-sm">Customer (Optional)</label>
                                <select name="user_id" defaultValue={String(group?.user_id ?? 0)} className={inputClass}>
                                    <option value="0">Platform campaign</option>
                                    {users.map((u) => (
                                        <option key={u.id} value={u.id}>
                                            {u.name} ({u.role}) — {u.email}
                                        </option>
                                    ))}
                                </select>
                                {errors.user_id && <span className="block text-sm text-red-600">{errors.user_id}</span>}
                            </div>
                            <div>
                                <label className="mb-1 block text-sm">Status</label>
                                <select name="status" defaultValue={group && !group.status ? '0' : '1'} className={inputClass}>
                                    <option value="1">Active</option>
                                    <option value="0">Deactive</option>
                                </select>
                            </div>
                        </div>
                        <div>
                            <label className="mb-1 block text-sm">Numbers List *</label>
                            <textarea
                                name="numbers"
                                required
                                rows={6}
                                defaultValue={group?.numbers ?? ''}
                                placeholder="Please start with country code and separated by comma, Ex: 8801712345678, 8801812345678"
                                className={inputClass}
                            />
                            {errors.numbers && <span className="block text-sm text-red-600">{errors.numbers}</span>}
                        </div>
                        <div>
                            <label className="mb-1 block text-sm">Campaign Description</label>
                            <textarea
                                name="description"
                                rows={3}
                                defaultValue={group?.description ?? ''}
                                placeholder="Enter campaign description"
                                className={inputClass}
                            />
                            {errors.description && <span className="block text-sm text-red-600">{errors.description}</span>}
                        </div>
                        <div className="flex flex-wrap gap-3">
                            <button type="submit" disabled={processing} className={buttonClass}>
                                {editing ? 'Update' : 'Save'}
                            </button>
                            <Link href="/admin/campaign-groups" className="inline-flex items-center text-sm text-slate-600 underline">
                                Cancel — Campaign Groups
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </div>
    );
}
