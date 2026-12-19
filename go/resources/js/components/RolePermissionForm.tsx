import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { buttonClass, cardClass, inputClass } from './Layout';

export interface RoleInfo {
    name: string;
    role: string;
    label: string;
    custom: boolean;
    locked: boolean;
    customized: boolean;
    users_count: number;
    permissions: string[];
    count: number;
}

export interface PermissionGroup {
    module: string;
    permissions: string[];
}

interface Props {
    role?: RoleInfo;
    groups: PermissionGroup[];
    lockReason?: string;
}

/** Role create/edit form with permission checkboxes (PHP
 * admin/roles/create|edit). Locked admin/superadmin roles render
 * read-only with the reason. */
export default function RolePermissionForm({ role, groups, lockReason }: Props) {
    const page = usePage<{ errors?: Record<string, string> }>();
    const errors = page.props.errors ?? {};
    const editing = Boolean(role);
    const locked = Boolean(role?.locked);
    const [name, setName] = useState(role?.name ?? '');
    const [label, setLabel] = useState(role?.custom ? role.label : '');
    const [selected, setSelected] = useState<string[]>(role?.permissions ?? []);
    const [processing, setProcessing] = useState(false);

    const toggle = (perm: string) =>
        setSelected((prev) => (prev.includes(perm) ? prev.filter((p) => p !== perm) : [...prev, perm]));
    const all = groups.flatMap((g) => g.permissions);

    const submit = () => {
        setProcessing(true);
        const payload = { name, label, permissions: selected };
        const options = { onFinish: () => setProcessing(false) };
        if (editing) {
            router.put(`/admin/roles/${role!.name}`, payload, options);
        } else {
            router.post('/admin/roles', payload, options);
        }
    };

    return (
        <div className={`${cardClass} max-w-4xl`}>
            {locked && lockReason && (
                <p className="mb-4 rounded border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">{lockReason}</p>
            )}
            <div className="mb-4 grid gap-3 sm:grid-cols-2">
                <div>
                    <label className="mb-1 block text-sm">Role Name *</label>
                    <input
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                        disabled={locked || (editing && !role?.custom)}
                        placeholder="e.g. support-staff"
                        className={inputClass}
                    />
                    {errors.name && <span className="block text-sm text-red-600">{errors.name}</span>}
                    {editing && !role?.custom && (
                        <span className="block text-xs text-slate-500">Built-in role names cannot be changed; only permissions can be changed.</span>
                    )}
                </div>
                <div>
                    <label className="mb-1 block text-sm">Display Label</label>
                    <input
                        value={label}
                        onChange={(e) => setLabel(e.target.value)}
                        disabled={locked || (editing && !role?.custom)}
                        placeholder={role?.label ?? 'e.g. Support Staff'}
                        className={inputClass}
                    />
                </div>
            </div>

            <div className="mb-3 flex flex-wrap items-center gap-3">
                <h2 className="font-semibold">Set role permissions ({selected.length} selected)</h2>
                {!locked && (
                    <>
                        <button type="button" onClick={() => setSelected(all)} className="text-sm text-[#4876FF] underline">
                            Select All
                        </button>
                        <button type="button" onClick={() => setSelected([])} className="text-sm text-slate-600 underline">
                            Clear all
                        </button>
                    </>
                )}
            </div>
            {errors.permissions && <span className="mb-3 block text-sm text-red-600">{errors.permissions}</span>}

            <div className="grid gap-4 md:grid-cols-2">
                {groups.map((group) => (
                    <fieldset key={group.module} className="rounded border border-slate-200 p-3">
                        <legend className="px-1 text-sm font-semibold capitalize">{group.module.replaceAll('-', ' ')}</legend>
                        <div className="space-y-1.5">
                            {group.permissions.map((perm) => (
                                <label key={perm} className="flex items-center gap-2 text-sm">
                                    <input
                                        type="checkbox"
                                        checked={selected.includes(perm)}
                                        disabled={locked}
                                        onChange={() => toggle(perm)}
                                    />
                                    <span className="font-mono text-xs">{perm}</span>
                                </label>
                            ))}
                        </div>
                    </fieldset>
                ))}
            </div>

            <div className="mt-5 flex flex-wrap gap-3">
                {!locked && (
                    <button type="button" disabled={processing} onClick={submit} className={buttonClass}>
                        {editing ? 'Update Role' : 'Save Role'}
                    </button>
                )}
                {editing && !locked && role?.customized && (
                    <button
                        type="button"
                        className="inline-flex items-center text-sm text-amber-700 underline"
                        onClick={() => {
                            if (confirm('Remove the DB permission set and restore the code default?')) {
                                router.post(`/admin/roles/${role!.name}/reset`);
                            }
                        }}
                    >
                        Reset to Default Permissions
                    </button>
                )}
                <Link href="/admin/roles" className="inline-flex items-center text-sm text-slate-600 underline">
                    Cancel — Roles
                </Link>
            </div>
        </div>
    );
}
