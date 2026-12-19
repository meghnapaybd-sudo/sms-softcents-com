import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import { BalanceLine, Icon, PageHead, StatusBadge, outlineBtn } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';
import type { User } from '../types';

/* Edit one direct child (PHP sp/ssp ssps|customers edit): all create
 * fields prefilled, blank password keeps the current one, status
 * Active/Pending/Suspend, Login As, Cancel/Back to List. */
export default function ResellerChildEdit(props: ResellerPageProps & {
    child: User;
    manage_href: string;
}) {
    const c = props.child;
    const isSSP = c.role === 'ssp';
    const title = isSSP ? 'Edit Sub Reseller' : 'Edit Customer';
    return (
        <Layout title={title}>
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <div className={`${cardClass} max-w-xl`}>
                <PageHead icon="edit" title={`${title} — ${c.name}`}>
                    <StatusBadge status={c.status} />
                </PageHead>
                <Form action={`/reseller/children/${c.id}`} method="put" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">Full Name *
                                <input name="name" required defaultValue={c.name} className={inputClass} />
                            </label>
                            {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                            <label className="block text-sm">Username
                                <input name="username" defaultValue={c.username ?? ''} className={inputClass} />
                            </label>
                            {errors.username && <span className="text-sm text-red-600">{errors.username}</span>}
                            <label className="block text-sm">Email *
                                <input name="email" type="email" required defaultValue={c.email} className={inputClass} />
                            </label>
                            {errors.email && <span className="text-sm text-red-600">{errors.email}</span>}
                            <label className="block text-sm">Phone
                                <input name="phone" defaultValue={c.phone ?? ''} placeholder="e.g. 017XXXXXXXX" className={inputClass} />
                            </label>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <label className="block text-sm">Password (leave blank to keep current)
                                    <input name="password" type="password" minLength={6} placeholder="Enter a new password to change it" className={inputClass} />
                                </label>
                                <label className="block text-sm">Confirm Password
                                    <input name="password_confirmation" type="password" minLength={6} placeholder="Repeat password" className={inputClass} />
                                </label>
                            </div>
                            {errors.password && <span className="text-sm text-red-600">{errors.password}</span>}
                            {errors.password_confirmation && <span className="text-sm text-red-600">{errors.password_confirmation}</span>}
                            {isSSP && (
                                <label className="block text-sm">Company / Brand Name
                                    <input name="company_name" defaultValue={c.company_name ?? ''} placeholder="Optional Company Name" className={inputClass} />
                                </label>
                            )}
                            <label className="block text-sm">Status
                                <select name="status" defaultValue={c.status ?? 'active'} className={inputClass}>
                                    <option value="active">Active</option>
                                    <option value="pending">Pending</option>
                                    <option value="suspend">Suspend</option>
                                </select>
                            </label>
                            {errors.status && <span className="text-sm text-red-600">{errors.status}</span>}
                            <div className="grid gap-3 sm:grid-cols-2">
                                <label className="block text-sm">Masking Rate (paisa)
                                    <input name="masking_rate_paisa" type="number" min="0" required defaultValue={c.masking_rate_paisa ?? 0} className={inputClass} />
                                </label>
                                <label className="block text-sm">Non-Masking Rate (paisa)
                                    <input name="non_masking_rate_paisa" type="number" min="0" required defaultValue={c.non_masking_rate_paisa ?? 0} className={inputClass} />
                                </label>
                            </div>
                            <div className="flex flex-wrap items-center gap-3">
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    {isSSP ? 'Update SSP' : 'Update Customer'}
                                </button>
                                <Link href={props.manage_href} className={`${outlineBtn} border-slate-300 text-slate-700`}>
                                    Cancel
                                </Link>
                                <Link href={props.manage_href} className="inline-flex min-h-11 items-center text-sm text-[#4876FF] underline sm:min-h-0">
                                    ← Back to List
                                </Link>
                            </div>
                        </>
                    )}
                </Form>
                <div className="mt-4 border-t border-slate-100 pt-4">
                    <Form action={`/reseller/children/${c.id}/login-as`} method="post">
                        <button type="submit" className={`${outlineBtn} border-[#4876FF] bg-[#4876FF] text-white`}>
                            <Icon name="login" className="h-3.5 w-3.5" /> Login As {isSSP ? 'SSP' : 'Customer'}
                        </button>
                    </Form>
                </div>
            </div>
        </Layout>
    );
}
