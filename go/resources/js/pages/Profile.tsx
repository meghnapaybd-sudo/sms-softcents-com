import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { buttonClass, cardClass, imageUrl, inputClass } from '../components/Layout';
import type { CurrencyInfo } from '../types';

interface ProfileUser {
    id: number; name: string; email: string; phone?: string | null;
    username?: string | null; created_at?: string;
    company_name?: string | null; role: string; balance_paisa: number;
    email_verified_at?: string | null; currency_code?: string | null;
    image?: string | null;
}

export default function Profile({ profile, plan, unreadNotifications, currencies }: {
    profile: ProfileUser;
    plan?: { will_expire?: string | null; status?: string; plan?: { title: string } | null } | null;
    unreadNotifications: number;
    currencies?: CurrencyInfo[];
}) {
    const [newPassword, setNewPassword] = useState('');
    return (
        <Layout title="Profile">
            <div className="grid max-w-3xl gap-4">
                <div className="overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm">
                    <div className="h-20 bg-gradient-to-r from-slate-900 to-[#4876FF]" />
                    <div className="p-5">
                        <div className="-mt-14 mb-3 flex items-end gap-4">
                            {imageUrl(profile.image) ? (
                                <img src={imageUrl(profile.image) ?? ''} alt="Profile picture" className="h-20 w-20 rounded-full border-4 border-white object-cover" />
                            ) : (
                                <span className="flex h-20 w-20 items-center justify-center rounded-full border-4 border-white bg-slate-200 text-2xl font-bold text-slate-600">
                                    {profile.name.charAt(0).toUpperCase()}
                                </span>
                            )}
                            <div>
                                <p className="text-lg font-bold">{profile.name}</p>
                                <p className="text-sm text-slate-500">
                                    {profile.username ? `@${profile.username}` : profile.email}
                                </p>
                            </div>
                        </div>
                        <dl className="grid gap-2 text-sm sm:grid-cols-2">
                            <div className="flex justify-between gap-4"><dt className="text-slate-500">Email</dt><dd className="break-all">{profile.email} <span className={`rounded-full px-2 py-0.5 text-xs font-medium ${profile.email_verified_at ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'}`}>{profile.email_verified_at ? 'Verified' : 'Not verified'}</span></dd></div>
                            <div className="flex justify-between gap-4"><dt className="text-slate-500">Registration Date</dt><dd>{profile.created_at ? new Date(profile.created_at).toLocaleDateString() : '—'}</dd></div>
                            <div className="flex justify-between gap-4"><dt className="text-slate-500">Plan Name</dt><dd>{plan?.plan?.title ?? '—'}</dd></div>
                            <div className="flex justify-between gap-4"><dt className="text-slate-500">Plan Expire</dt><dd>{plan?.will_expire ? new Date(plan.will_expire).toLocaleDateString() : '—'}</dd></div>
                            <div className="flex justify-between gap-4"><dt className="text-slate-500">Role</dt><dd>{profile.role}</dd></div>
                            <div className="flex justify-between gap-4"><dt className="text-slate-500">Balance</dt><dd><strong>৳{(profile.balance_paisa / 100).toFixed(2)}</strong></dd></div>
                        </dl>
                        <Link href="/notifications" className="mt-3 inline-block text-sm text-emerald-700 underline">
                            Notifications{unreadNotifications > 0 ? ` (${unreadNotifications} unread)` : ''}
                        </Link>
                    </div>
                </div>
                <div className={cardClass}>
                    <h2 className="mb-4 text-lg font-bold">Profile Update</h2>
                    <Form action="/profile" method="put" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                {errors.profile && <p className="text-sm text-red-600">{errors.profile}</p>}
                                <label className="block text-sm">
                                    Name
                                    <input name="name" required defaultValue={profile.name} className={inputClass} />
                                    {errors.name && <span className="text-red-600">{errors.name}</span>}
                                </label>
                                <label className="block text-sm">
                                    Username
                                    <input readOnly value={profile.username ?? ''} placeholder="—" className={`${inputClass} bg-slate-50`} />
                                </label>
                                <label className="block text-sm">
                                    Email
                                    <input name="email" type="email" required defaultValue={profile.email} className={inputClass} />
                                    {errors.email && <span className="text-red-600">{errors.email}</span>}
                                </label>
                                <label className="block text-sm">
                                    Mobile Number
                                    <input name="phone" defaultValue={profile.phone ?? ''} placeholder="01XXXXXXXXX" className={inputClass} />
                                </label>
                                <label className="block text-sm">
                                    Company name
                                    <input name="company_name" defaultValue={profile.company_name ?? ''} className={inputClass} />
                                </label>
                                <div className="flex items-center gap-3 text-sm">
                                    {imageUrl(profile.image) && (
                                        <img src={imageUrl(profile.image) ?? ''} alt="Profile picture" className="h-14 w-14 rounded-full object-cover" />
                                    )}
                                    <label className="block flex-1">
                                        Profile picture (JPG/PNG/GIF/WebP, max 2MB)
                                        <input name="image" type="file" accept="image/jpeg,image/png,image/gif,image/bmp,image/webp" className={inputClass} />
                                        {errors.image && <span className="text-red-600">{errors.image}</span>}
                                    </label>
                                </div>
                                <label className="block text-sm">
                                    Display currency (display only, balance stays in BDT)
                                    <select name="currency_code" defaultValue={profile.currency_code ?? 'default'} className={inputClass}>
                                        <option value="default">Default currency</option>
                                        {(currencies ?? []).map((c) => (
                                            <option key={c.code} value={c.code}>{c.code} — {c.name}{c.is_default ? ' (default)' : ''}</option>
                                        ))}
                                    </select>
                                </label>
                                <fieldset className="space-y-3 rounded border border-slate-200 p-3">
                                    <legend className="px-1 text-sm font-medium">Change password (optional)</legend>
                                    <label className="block text-sm">
                                        Current password
                                        <input name="current_password" type="password" autoComplete="current-password" className={inputClass} />
                                    </label>
                                    <label className="block text-sm">
                                        New password
                                        <input name="password" type="password" autoComplete="new-password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} className={inputClass} />
                                    </label>
                                    <label className="block text-sm">
                                        Confirm password
                                        <input name="password_confirmation" type="password" autoComplete="new-password" required={newPassword !== ''} className={inputClass} />
                                    </label>
                                </fieldset>
                                <button type="submit" disabled={processing} className={buttonClass}>Save Changes</button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </Layout>
    );
}
