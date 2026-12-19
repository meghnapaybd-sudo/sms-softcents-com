import { Form } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import { PageHead } from '../components/ResellerChild';

interface Settings {
    host: string; port: number; username: string; encryption: string;
    from_address: string; from_name: string; has_password: boolean; configured: boolean;
}

export default function MailSettings({ settings, live, own_email }: { settings: Settings; live: boolean; own_email?: string }) {
    return (
        <Layout title="Mail / SMTP Settings">
            <PageHead icon="cog" title="Mail / SMTP Settings" />
            <div className="grid max-w-2xl gap-4">
                <div className={cardClass}>
                    <h2 className="mb-2 text-lg font-bold">SMTP Mail Settings</h2>
                    <p className="mb-4 text-sm text-slate-600">
                        SMTP configuration for sending mail from your reseller account.
                        {live ? ' Live mail sending is enabled.' : ' Test mail currently goes to the log (MAIL_LIVE is off).'}
                    </p>
                    <Form action="/reseller/mail-settings" method="post" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <label className="block text-sm">SMTP Host *
                                    <input name="host" required defaultValue={settings.host} placeholder="mail.example.com" className={inputClass} />
                                    {errors.host && <span className="text-red-600">{errors.host}</span>}
                                </label>
                                <label className="block text-sm">Port *
                                    <input name="port" type="number" required defaultValue={settings.port || 587} className={inputClass} />
                                </label>
                                <label className="block text-sm">Username / Email *
                                    <input name="username" required defaultValue={settings.username} className={inputClass} />
                                </label>
                                <label className="block text-sm">
                                    Password *{settings.has_password ? ' (saved — enter a new one to change it)' : ''}
                                    <input name="password" type="password" autoComplete="new-password" className={inputClass} />
                                    {errors.password && <span className="text-red-600">{errors.password}</span>}
                                </label>
                                <label className="block text-sm">Encryption
                                    <select name="encryption" defaultValue={settings.encryption || 'tls'} className={inputClass}>
                                        <option value="tls">TLS (STARTTLS)</option>
                                        <option value="ssl">SSL</option>
                                        <option value="none">None</option>
                                    </select>
                                    {errors.encryption && <span className="text-red-600">{errors.encryption}</span>}
                                </label>
                                <label className="block text-sm">From Email *
                                    <input name="from_address" type="email" required defaultValue={settings.from_address} className={inputClass} />
                                </label>
                                <label className="block text-sm">From Name / Brand *
                                    <input name="from_name" required defaultValue={settings.from_name} className={inputClass} />
                                </label>
                                <button type="submit" disabled={processing} className={buttonClass}>Save Mail Settings</button>
                            </>
                        )}
                    </Form>
                </div>
                <div className={cardClass}>
                    <h2 className="mb-4 font-bold">Test SMTP Mail</h2>
                    <Form action="/reseller/mail-settings/test" method="post" className="flex flex-wrap gap-2">
                        {({ errors, processing }) => (
                            <>
                                <div className="min-w-[200px] flex-1">
                                    <input name="test_email" type="email" required defaultValue={own_email ?? ''} placeholder="Recipient Email" className={inputClass} />
                                    {errors.test_email && <span className="text-sm text-red-600">{errors.test_email}</span>}
                                </div>
                                <button type="submit" disabled={processing || !settings.configured} className={buttonClass}>Send Test Mail Now</button>
                            </>
                        )}
                    </Form>
                    {!settings.configured && (
                        <p className="mt-2 text-sm text-amber-700">Save the SMTP host first, then you can send a test mail.</p>
                    )}
                    <p className="mt-2 text-xs text-slate-500">
                        For Gmail, use an App Password created in your Google Account, not your regular password
                        (host smtp.gmail.com, port 587, TLS).
                    </p>
                </div>
            </div>
        </Layout>
    );
}
